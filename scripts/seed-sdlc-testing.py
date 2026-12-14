#!/usr/bin/env python3
"""Import presets/sdlc-testing layer plugins and wire the testing domain.

Each plugin is imported on its own so ontology refs differ: every layer is
tagged domain.testing, role.testing covers the practice layers, and the
layers listed in domain.json binds also carry role.ai-sdlc and
role.frontend-react. Relations are composed_of from role.testing and
requires from domain.json (QA orchestrator chain and the dev-role binds).

    python3 scripts/seed-sdlc-testing.py
    python3 scripts/seed-sdlc-testing.py --check

Run `make seed-catalog-refs` afterwards so the tags land in taxonomy.
"""

from __future__ import annotations

import io
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PRESET = ROOT / "presets" / "sdlc-testing"

REPO_URL = os.environ.get("AES_REPOSITORY_URL", "http://localhost:8182").rstrip("/")
ONT_URL = os.environ.get("AES_ONTOLOGY_URL", "http://localhost:8181").rstrip("/")
ACTOR = "seed-sdlc-testing"


def req(method: str, url: str, payload: dict | bytes | None = None, content_type: str = "application/json") -> dict:
    data = None
    headers = {}
    if payload is not None:
        data = payload if isinstance(payload, bytes) else json.dumps(payload).encode()
        headers["Content-Type"] = content_type
    request = urllib.request.Request(url, data=data, method=method, headers=headers)
    try:
        with urllib.request.urlopen(request, timeout=180) as resp:
            body = resp.read()
    except urllib.error.HTTPError as e:
        detail = e.read().decode(errors="replace")
        raise RuntimeError(f"{method} {url} -> {e.code}: {detail}") from None
    return json.loads(body) if body else {}


def zip_plugin(plugin_dir: Path) -> bytes:
    manifest = plugin_dir / ".cursor-plugin" / "plugin.json"
    if not manifest.is_file():
        raise SystemExit(f"plugin not found: {plugin_dir}")
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w", zipfile.ZIP_DEFLATED) as zf:
        for path in sorted(plugin_dir.rglob("*")):
            if path.is_file() and path.name != ".DS_Store" and not path.name.startswith(".env"):
                zf.write(path, path.relative_to(plugin_dir).as_posix())
    return buf.getvalue()


def layer_refs(domain: dict, layer: dict) -> list[str]:
    refs = [domain["domain"], domain["source"], layer["package"]]
    if layer["in_role"]:
        refs.append(domain["role"])
    refs.extend(layer.get("binds") or [])
    return refs


def import_layer(domain: dict, layer: dict, dry_run: bool) -> dict:
    plugin = PRESET / layer["id"]
    query = urllib.parse.urlencode(
        {
            "prefix": domain["prefix"],
            "package": layer["id"],
            "refs": ",".join(layer_refs(domain, layer)),
            "actor": ACTOR,
            "dry_run": "1" if dry_run else "0",
        }
    )
    return req("POST", f"{REPO_URL}/api/v1/import?{query}", zip_plugin(plugin), content_type="application/zip")


def print_report(report: dict) -> None:
    for pkg in report.get("packages", []):
        print(f"package {pkg['name']} {pkg.get('version') or ''} [{pkg['action']}]")
        for item in pkg.get("items", []):
            print(
                f"  {item['action']:<9} {item['kind']:<7} {item['name']}@{item.get('version') or ''}"
                f"  <- {item.get('source_path', '')}"
            )
    for warning in report.get("warnings", []):
        print(f"  warning: {warning}")


def get(artifact_id: str) -> dict:
    data = req("GET", f"{REPO_URL}/api/v1/artifacts/{artifact_id}")
    return data.get("artifact") or data


def approve(artifact_id: str, status: str) -> None:
    steps = {
        "draft": ["in_review", "approved"],
        "in_review": ["approved"],
    }.get(status.removeprefix("ARTIFACT_STATUS_").lower(), [])
    for target in steps:
        req(
            "POST",
            f"{REPO_URL}/api/v1/artifacts/{artifact_id}/status",
            {"targetStatus": target, "actor": ACTOR, "reason": "testing domain layer"},
        )


def approve_report(report: dict) -> int:
    n = 0
    for pkg in report.get("packages", []):
        ids = [item["id"] for item in pkg.get("items", []) if item.get("id")]
        if pkg.get("id"):
            ids.append(pkg["id"])
        for artifact_id in ids:
            art = get(artifact_id)
            if art.get("status") != "ARTIFACT_STATUS_APPROVED":
                approve(artifact_id, art.get("status", "draft"))
                n += 1
    return n


def verify_export(package_id: str, name: str) -> int:
    query = urllib.parse.urlencode({"target": "cursor-plugin", "format": "json"})
    try:
        bundle = req("GET", f"{REPO_URL}/api/v1/artifacts/{package_id}/export?{query}")
    except RuntimeError as e:
        print(f"export FAILED {name}: {e}")
        return 1
    files = bundle.get("files", {})
    if ".cursor-plugin/plugin.json" not in files or "AGENTS.md" not in files:
        print(f"export MISSING manifest {name}: {sorted(files)}")
        return 1
    print(f"export {name}: {len(files)} files")
    return 0


def list_entity_types() -> dict[str, dict]:
    out: dict[str, dict] = {}
    token = ""
    while True:
        query = urllib.parse.urlencode({"pageSize": 200, "pageToken": token})
        data = req("GET", f"{ONT_URL}/api/v1/ontology/entity-types?{query}")
        for et in data.get("entityTypes") or []:
            out[et["name"]] = et
        token = data.get("nextPageToken") or ""
        if not token:
            break
    return out


def entity_names(domain: dict) -> list[str]:
    names = [domain["role"]]
    names.extend(layer["package"] for layer in domain["layers"])
    for rel in domain["requires"]:
        names.extend([rel["from"], rel["to"]])
    seen: list[str] = []
    for name in names:
        if name not in seen:
            seen.append(name)
    return seen


def ensure_entities(domain: dict) -> dict[str, dict]:
    existing = list_entity_types()
    for name in entity_names(domain):
        if name in existing:
            continue
        created = req(
            "POST",
            f"{ONT_URL}/api/v1/ontology/entity-types",
            {"name": name, "kind": "ENTITY_KIND_SKILL", "schema": {"type": "object", "title": name}},
        )
        existing[name] = created.get("entityType") or created
        print(f"entity {name}")
    return existing


def ensure_relations(domain: dict, entities: dict[str, dict]) -> int:
    created = 0
    seen: set[tuple[str, str, str]] = set()
    for et in entities.values():
        eid = et.get("id")
        if not eid:
            continue
        data = req("GET", f"{ONT_URL}/api/v1/ontology/entity-types/{eid}/relations")
        for rel in data.get("relations") or []:
            seen.add((rel.get("fromEntityId"), rel.get("type"), rel.get("toEntityId")))
    edges: list[tuple[str, str, str]] = []
    for layer in domain["layers"]:
        if layer["in_role"]:
            edges.append((domain["role"], "RELATION_TYPE_COMPOSED_OF", layer["package"]))
    for rel in domain["requires"]:
        edges.append((rel["from"], "RELATION_TYPE_REQUIRES", rel["to"]))
    for frm, rel, to in edges:
        if frm not in entities or to not in entities:
            raise RuntimeError(f"relation endpoint missing: {frm} -> {to}")
        key = (entities[frm]["id"], rel, entities[to]["id"])
        if key in seen:
            continue
        req(
            "POST",
            f"{ONT_URL}/api/v1/ontology/relations",
            {"fromEntityId": key[0], "toEntityId": key[2], "type": rel},
        )
        seen.add(key)
        created += 1
        print(f"relation {frm} {rel} {to}")
    return created


def main() -> int:
    dry = "--check" in sys.argv
    path = PRESET / "domain.json"
    if not path.is_file():
        raise SystemExit("presets/sdlc-testing/domain.json missing; run scripts/slice-sdlc-testing.py")
    domain = json.loads(path.read_text(encoding="utf-8"))
    code = 0
    for layer in domain["layers"]:
        report = import_layer(domain, layer, dry)
        print_report(report)
        if dry:
            continue
        approve_report(report)
        for pkg in report.get("packages", []):
            if pkg.get("id"):
                code |= verify_export(pkg["id"], pkg["name"])
    if dry:
        print("dry run: ontology relations not written")
        return 0
    try:
        entities = ensure_entities(domain)
        n = ensure_relations(domain, entities)
        print(f"relations created: {n}")
    except (RuntimeError, urllib.error.URLError) as e:
        print(f"ontology wiring FAILED: {e}", file=sys.stderr)
        return 1
    return code


if __name__ == "__main__":
    raise SystemExit(main())
