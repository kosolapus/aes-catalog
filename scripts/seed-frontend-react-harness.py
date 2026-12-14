#!/usr/bin/env python3
"""Seed the `frontend-react-harness` preset into the AES catalog.

Source of truth is the Cursor plugin directory `presets/frontend-react-harness/`
(AGENTS.md, rules/, skills/, agents/, tools/). The script zips it, imports
it through `POST /api/v1/import` (atoms get the `fe-react-` prefix, the
original file names are kept as pin aliases), approves every created or
updated artifact so the package resolves, and verifies the cursor-plugin
export round-trips.

    python3 scripts/seed-frontend-react-harness.py            # import + approve + verify
    python3 scripts/seed-frontend-react-harness.py --check    # dry run: what would change
    AES_REPOSITORY_URL=http://localhost:8182 ...

Run `make seed-catalog-refs` afterwards so the new role/package tags land in
the ontology taxonomy.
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

REPO_URL = os.environ.get("AES_REPOSITORY_URL", "http://localhost:8182").rstrip("/")
ROOT = Path(__file__).resolve().parent.parent
PRESET = ROOT / "presets" / "frontend-react-harness"

PACKAGE = "frontend-react-harness"
PREFIX = "fe-react-"
ACTOR = "seed-frontend-react-harness"
REFS = [
    "domain.frontend",
    "role.frontend-react",
    "package.frontend-react-harness",
    "source.frontend-react-harness",
]
EXPORT_TARGET = "cursor-plugin"


def req(method: str, url: str, payload: dict | bytes | None = None, content_type: str = "application/json") -> dict:
    data = None
    headers = {}
    if payload is not None:
        data = payload if isinstance(payload, bytes) else json.dumps(payload).encode()
        headers["Content-Type"] = content_type
    r = urllib.request.Request(url, data=data, method=method, headers=headers)
    try:
        with urllib.request.urlopen(r, timeout=120) as resp:
            body = resp.read()
    except urllib.error.HTTPError as e:
        body = e.read().decode(errors="replace")
        raise RuntimeError(f"{method} {url} -> {e.code}: {body}") from None
    return json.loads(body) if body else {}


def zip_preset() -> bytes:
    if not (PRESET / ".cursor-plugin" / "plugin.json").is_file():
        raise SystemExit(f"preset not found: {PRESET}")
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w", zipfile.ZIP_DEFLATED) as zf:
        for p in sorted(PRESET.rglob("*")):
            # A filled-in tools/.env must never leave the machine, even by accident.
            if p.is_file() and ".DS_Store" not in p.name and not p.name.startswith(".env"):
                zf.write(p, p.relative_to(PRESET).as_posix())
    return buf.getvalue()


def import_preset(dry_run: bool) -> dict:
    q = urllib.parse.urlencode(
        {
            "prefix": PREFIX,
            "package": PACKAGE,
            "refs": ",".join(REFS),
            "actor": ACTOR,
            "dry_run": "1" if dry_run else "0",
        }
    )
    return req("POST", f"{REPO_URL}/api/v1/import?{q}", zip_preset(), content_type="application/zip")


def print_report(report: dict) -> None:
    for pkg in report.get("packages", []):
        print(f"package {pkg['name']} {pkg.get('version') or ''} [{pkg['action']}]")
        for it in pkg.get("items", []):
            print(f"  {it['action']:<9} {it['kind']:<7} {it['name']}@{it.get('version') or ''}  <- {it.get('source_path', '')}")
    for w in report.get("warnings", []):
        print(f"  warning: {w}")


def approve(artifact_id: str, status: str) -> None:
    steps = {
        "draft": ["in_review", "approved"],
        "in_review": ["approved"],
    }.get(status.removeprefix("ARTIFACT_STATUS_").lower(), [])
    for to in steps:
        req(
            "POST",
            f"{REPO_URL}/api/v1/artifacts/{artifact_id}/status",
            {"targetStatus": to, "actor": ACTOR, "reason": "frontend-react-harness preset"},
        )


def get(artifact_id: str) -> dict:
    data = req("GET", f"{REPO_URL}/api/v1/artifacts/{artifact_id}")
    return data.get("artifact") or data


def approve_report(report: dict) -> int:
    n = 0
    for pkg in report.get("packages", []):
        ids = [it["id"] for it in pkg.get("items", []) if it.get("id")]
        if pkg.get("id"):
            ids.append(pkg["id"])
        for aid in ids:
            art = get(aid)
            if art.get("status") != "ARTIFACT_STATUS_APPROVED":
                approve(aid, art.get("status", "draft"))
                n += 1
    return n


def verify_export(package_id: str) -> int:
    q = urllib.parse.urlencode({"target": EXPORT_TARGET, "format": "json"})
    try:
        bundle = req("GET", f"{REPO_URL}/api/v1/artifacts/{package_id}/export?{q}")
    except RuntimeError as e:
        print(f"export FAILED: {e}")
        return 1
    files = sorted(bundle.get("files", {}))
    print(f"export {EXPORT_TARGET}: {len(files)} files")
    for f in files:
        print(f"  {f}")
    required = [".cursor-plugin/plugin.json", "AGENTS.md", "harness.lock", "tools/env.example"]
    required += [f"tools/{t}.mjs" for t in TOOLS]
    missing = [f for f in required if f not in files]
    if missing:
        print(f"export MISSING: {missing}")
        return 1
    leaked = [f for f in files if f.startswith("tools/.env")]
    if leaked:
        print(f"export LEAKED env files: {leaked}")
        return 1
    return 0


# Script tools shipped in tools/; each must survive the export round-trip.
TOOLS = [
    "git-branch", "git-push",
    "gitlab-mr-create", "gitlab-mr-comment", "gitlab-mr-close",
    "jira-my-issues", "jira-issue", "jira-comment", "jira-transition",
    "stand-health",
]


def main() -> int:
    dry = "--check" in sys.argv[1:]
    report = import_preset(dry_run=dry)
    print_report(report)
    if dry:
        return 0
    approved = approve_report(report)
    print(f"approved {approved} artifact(s)")
    pkg_id = next((p["id"] for p in report.get("packages", []) if p.get("id")), "")
    if not pkg_id:
        print("package id missing in report", file=sys.stderr)
        return 1
    return verify_export(pkg_id)


if __name__ == "__main__":
    sys.exit(main())
