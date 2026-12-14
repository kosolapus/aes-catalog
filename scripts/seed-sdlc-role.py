#!/usr/bin/env python3
"""Assemble the AI SDLC role as four sibling AES packages + ontology links.

Does not nest packages (ResolvePackage rejects kind=package pins). The role is
composed via taxonomy refs and entity-type composed_of / requires edges.

Usage:
  python3 scripts/seed-sdlc-role.py            # seed / re-seed
  python3 scripts/seed-sdlc-role.py --check    # completeness: live DSC vs role packages
  AES_REPOSITORY_URL=http://localhost:8182 AES_ONTOLOGY_URL=http://localhost:8181 \\
    DSC_CURSOR_ROOT=/path/to/shift/dsc/.cursor python3 scripts/seed-sdlc-role.py
"""

from __future__ import annotations

import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

REPO_URL = os.environ.get("AES_REPOSITORY_URL", "http://localhost:8182").rstrip("/")
ONT_URL = os.environ.get("AES_ONTOLOGY_URL", "http://localhost:8181").rstrip("/")
DSC_CURSOR = Path(
    os.environ.get(
        "DSC_CURSOR_ROOT",
        str(Path.home() / "PhpstormProjects/shift/dsc/.cursor"),
    )
)
ACTOR = "seed-sdlc-role"

# Sibling packages that together are role.ai-sdlc. No parent package pins.
PACKAGES = {
    "pkg.sdlc.runtime": {
        "description": "Always-on AI SDLC runtime: orchestrator rule + skill",
        "tag": "package.sdlc.runtime",
        "pins": [
            ("rule", "shift-dsc-orchestrator-default"),
            ("skill", "shift-dsc-orchestrator"),
        ],
    },
    "pkg.sdlc.roles": {
        "description": "SDLC role skills plus Task-callable role agents",
        "tag": "package.sdlc.roles",
        "pins": [
            ("skill", "shift-dsc-sdlc-analyst"),
            ("skill", "shift-dsc-sdlc-architect"),
            ("skill", "shift-dsc-sdlc-developer"),
            ("skill", "shift-dsc-sdlc-tester"),
            ("skill", "shift-dsc-sdlc-devops"),
            ("skill", "shift-dsc-sdlc-reviewer"),
            ("skill", "shift-dsc-sdlc-stand-tester"),
            ("skill", "shift-dsc-test-stand-runner"),
            ("prompt", "shift-dsc-agent-sdlc-devops"),
            ("prompt", "shift-dsc-agent-sdlc-reviewer"),
            ("prompt", "shift-dsc-agent-sdlc-stand-tester"),
        ],
    },
    "pkg.dsc.pair": {
        "description": "Project context for the dsc-api + dashboard pair",
        "tag": "package.dsc.pair",
        "pins": [
            ("skill", "shift-dsc-project-dsc-api"),
            ("skill", "shift-dsc-project-dashboard"),
        ],
    },
    "pkg.dashboard.specialists": {
        "description": "Dashboard specialist agents delegated by the orchestrator",
        "tag": "package.dashboard.specialists",
        "pins": [
            ("prompt", "shift-dsc-agent-dashboard-ui"),
            ("prompt", "shift-dsc-agent-dashboard-forms-a11y"),
            ("prompt", "shift-dsc-agent-dashboard-navigation-ux"),
            ("prompt", "shift-dsc-agent-dashboard-components"),
            ("prompt", "shift-dsc-agent-dashboard-qa-visual"),
            ("prompt", "shift-dsc-agent-dashboard-console-errors"),
            ("prompt", "shift-dsc-agent-tech-writer"),
        ],
    },
}

AGENTS = [
    ("sdlc-devops", "shift-dsc-agent-sdlc-devops", "package.sdlc.roles", "domain.devops"),
    ("sdlc-reviewer", "shift-dsc-agent-sdlc-reviewer", "package.sdlc.roles", "domain.security"),
    ("sdlc-stand-tester", "shift-dsc-agent-sdlc-stand-tester", "package.sdlc.roles", "domain.testing"),
    ("dashboard-ui", "shift-dsc-agent-dashboard-ui", "package.dashboard.specialists", "domain.frontend"),
    ("dashboard-forms-a11y", "shift-dsc-agent-dashboard-forms-a11y", "package.dashboard.specialists", "domain.frontend"),
    ("dashboard-navigation-ux", "shift-dsc-agent-dashboard-navigation-ux", "package.dashboard.specialists", "domain.frontend"),
    ("dashboard-components", "shift-dsc-agent-dashboard-components", "package.dashboard.specialists", "domain.frontend"),
    ("dashboard-qa-visual", "shift-dsc-agent-dashboard-qa-visual", "package.dashboard.specialists", "domain.testing"),
    ("dashboard-console-errors", "shift-dsc-agent-dashboard-console-errors", "package.dashboard.specialists", "domain.frontend"),
    ("tech-writer", "shift-dsc-agent-tech-writer", "package.dashboard.specialists", "domain.docs"),
]

TAXONOMY = [
    ("role", "", "Agent roles"),
    ("role.ai-sdlc", "role", "AI SDLC orchestrator role for dsc-api + dashboard"),
    ("package.sdlc", "package", "SDLC catalog packages"),
    ("package.sdlc.runtime", "package.sdlc", "SDLC runtime package"),
    ("package.sdlc.roles", "package.sdlc", "SDLC role package"),
    ("package.dsc", "package", "DSC surface packages"),
    ("package.dsc.pair", "package.dsc", "dsc-api + dashboard pair"),
    ("package.dashboard", "package", "Dashboard packages"),
    ("package.dashboard.specialists", "package.dashboard", "Dashboard specialist agents"),
    ("kind.prompt", "kind", "Prompt catalog kind"),
    ("source.sdlc-role-pack", "source", "AI SDLC role packaging"),
]

ENTITY_TYPES = [
    "role.ai-sdlc",
    "package.sdlc.runtime",
    "package.sdlc.roles",
    "package.dsc.pair",
    "package.dashboard.specialists",
    "kind.prompt",
]

# from -> (rel, to)
RELATIONS = [
    ("role.ai-sdlc", "RELATION_TYPE_COMPOSED_OF", "package.sdlc.runtime"),
    ("role.ai-sdlc", "RELATION_TYPE_COMPOSED_OF", "package.sdlc.roles"),
    ("role.ai-sdlc", "RELATION_TYPE_COMPOSED_OF", "package.dsc.pair"),
    ("role.ai-sdlc", "RELATION_TYPE_COMPOSED_OF", "package.dashboard.specialists"),
    ("package.sdlc.roles", "RELATION_TYPE_REQUIRES", "package.sdlc.runtime"),
    ("package.dsc.pair", "RELATION_TYPE_REQUIRES", "package.sdlc.roles"),
    ("package.dashboard.specialists", "RELATION_TYPE_REQUIRES", "package.dsc.pair"),
]


def req(method: str, url: str, payload: dict | None = None) -> dict | list:
    data = None
    headers = {"Accept": "application/json"}
    if payload is not None:
        data = json.dumps(payload).encode()
        headers["Content-Type"] = "application/json"
    r = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(r, timeout=20) as resp:
            raw = resp.read()
            return json.loads(raw) if raw else {}
    except urllib.error.HTTPError as e:
        body = e.read().decode("utf-8", "replace")
        raise RuntimeError(f"{method} {url} -> {e.code}: {body}") from e


def get_by_name(name: str) -> dict | None:
    q = urllib.parse.urlencode({"name": name, "pageSize": 5})
    data = req("GET", f"{REPO_URL}/api/v1/artifacts?{q}")
    for a in data.get("artifacts") or []:
        if a.get("name") == name:
            return a
    return None


def parse_front_matter(text: str) -> tuple[dict[str, str], str]:
    """Split a `---` front matter block. Handles quoted scalars and YAML
    block scalars (`>-`, `|`, ...) so a folded description is stored as one
    line instead of the literal `>-` marker."""
    if not text.startswith("---"):
        return {}, text
    lines = text.splitlines()
    end = next((i for i in range(1, len(lines)) if lines[i].strip() == "---"), None)
    if end is None:
        return {}, text
    meta: dict[str, str] = {}
    i = 1
    while i < end:
        line = lines[i]
        if not line.strip() or line.lstrip().startswith("#") or line[:1] in (" ", "\t"):
            i += 1
            continue
        key, sep, value = line.partition(":")
        if not sep:
            i += 1
            continue
        key, value = key.strip(), value.strip()
        if value in (">", ">-", ">+", "|", "|-", "|+"):
            block: list[str] = []
            i += 1
            while i < end and (not lines[i].strip() or lines[i][:1] in (" ", "\t")):
                block.append(lines[i].strip())
                i += 1
            if value.startswith(">"):
                meta[key] = " ".join(x for x in block if x)
            else:
                meta[key] = "\n".join(block).strip()
            continue
        if len(value) >= 2 and value[0] == value[-1] and value[0] in "\"'":
            value = value[1:-1]
        meta[key] = value
        i += 1
    return meta, "\n".join(lines[end + 1:]).lstrip("\n")


def ensure_taxonomy() -> None:
    # HTTP CreateTaxonomyDomain prefixes every name with domain.*
    # (normalizeDomainName). Package/role/source tags are upserted without
    # that prefix by seed-catalog-refs. Entity types below are enough for
    # ValidateOntologyRefs; run `make seed-catalog-refs` after this script.
    _ = TAXONOMY


def list_entity_types() -> dict[str, dict]:
    out: dict[str, dict] = {}
    token = ""
    while True:
        q = urllib.parse.urlencode({"pageSize": 200, "pageToken": token})
        data = req("GET", f"{ONT_URL}/api/v1/ontology/entity-types?{q}")
        for et in data.get("entityTypes") or []:
            out[et["name"]] = et
        token = data.get("nextPageToken") or ""
        if not token:
            break
    return out


def ensure_entities() -> dict[str, dict]:
    existing = list_entity_types()
    for name in ENTITY_TYPES:
        if name in existing:
            continue
        created = req(
            "POST",
            f"{ONT_URL}/api/v1/ontology/entity-types",
            {
                "name": name,
                "kind": "ENTITY_KIND_SKILL",
                "schema": {"type": "object", "title": name},
            },
        )
        et = created.get("entityType") or created
        existing[name] = et
    return existing


def ensure_relations(entities: dict[str, dict]) -> int:
    created = 0
    seen: set[tuple[str, str, str]] = set()
    for et in entities.values():
        eid = et.get("id")
        if not eid:
            continue
        data = req("GET", f"{ONT_URL}/api/v1/ontology/entity-types/{eid}/relations")
        for rel in data.get("relations") or []:
            seen.add((rel.get("fromEntityId"), rel.get("type"), rel.get("toEntityId")))
    for frm, rel, to in RELATIONS:
        a, b = entities[frm]["id"], entities[to]["id"]
        key = (a, rel, b)
        if key in seen:
            continue
        req(
            "POST",
            f"{ONT_URL}/api/v1/ontology/relations",
            {"fromEntityId": a, "toEntityId": b, "type": rel},
        )
        seen.add(key)
        created += 1
    return created


def upsert_artifact(art: dict) -> dict:
    data = req("POST", f"{REPO_URL}/api/v1/artifacts", {"artifact": art, "refreshMetadata": True})
    return data.get("artifact") or data


def approve(art: dict) -> dict:
    if art.get("status") == "ARTIFACT_STATUS_APPROVED":
        return art
    aid = art["id"]
    status = art.get("status")
    steps = []
    if status == "ARTIFACT_STATUS_DRAFT":
        steps = ["ARTIFACT_STATUS_IN_REVIEW", "ARTIFACT_STATUS_APPROVED"]
    elif status == "ARTIFACT_STATUS_IN_REVIEW":
        steps = ["ARTIFACT_STATUS_APPROVED"]
    for to in steps:
        req(
            "POST",
            f"{REPO_URL}/api/v1/artifacts/{aid}/status",
            {"targetStatus": to, "actor": ACTOR, "reason": "AI SDLC role pack"},
        )
    fresh = get_by_name(art["name"])
    return fresh or art


def merge_refs(art: dict, extra: list[str]) -> None:
    refs = list(art.get("ontologyRefs") or [])
    changed = False
    for r in extra:
        if r not in refs:
            refs.append(r)
            changed = True
    if not changed:
        return
    req(
        "PUT",
        f"{REPO_URL}/api/v1/artifacts/{art['id']}/ontology-refs",
        {"ontologyRefs": refs, "actor": ACTOR, "reason": "tag AI SDLC role set"},
    )


def import_agents() -> list[str]:
    missing: list[str] = []
    for file_stem, name, pkg_tag, domain in AGENTS:
        path = DSC_CURSOR / "agents" / f"{file_stem}.md"
        if not path.is_file():
            missing.append(str(path))
            continue
        raw = path.read_text(encoding="utf-8")
        meta, body = parse_front_matter(raw)
        desc = meta.get("description") or f"DSC subagent {file_stem}"
        # Identity (name/description) lives on the artifact; the rest of the
        # front matter (model, readonly, ...) is kept as harness fields.
        extra = {k: v for k, v in meta.items() if k not in ("name", "description")}
        art = upsert_artifact(
            {
                "name": name,
                "type": "ARTIFACT_TYPE_PROMPT",
                "status": "ARTIFACT_STATUS_APPROVED",
                "riskLevel": "RISK_LEVEL_LOW",
                "version": "0.1.0",
                "description": desc[:400],
                "ontologyRefs": [
                    "kind.prompt",
                    domain,
                    pkg_tag,
                    "role.ai-sdlc",
                    "source.sdlc-role-pack",
                    "risk.low",
                ],
                "content": {
                    "catalog_kind": "prompt",
                    "delivery": "agent",
                    "role": file_stem,
                    "body": body,
                    "front_matter": extra,
                    "variables": [],
                },
                "provenance": {"createdBy": ACTOR},
            }
        )
        approve(art)
        print(f"  prompt {name} {art.get('version')}")
    return missing


def import_components() -> list[str]:
    """Skills and rules pinned by the role packages, read from the live DSC
    tree with a real front matter parser (identity on the artifact, the rest
    as harness fields). Existing tags, risk and status are preserved."""
    missing: list[str] = []
    seen: set[tuple[str, str]] = set()
    for spec in PACKAGES.values():
        for kind, name in spec["pins"]:
            if kind not in ("skill", "rule") or (kind, name) in seen:
                continue
            seen.add((kind, name))
            src = _dsc_source(kind, name)
            if src is None or not src.is_file():
                missing.append(str(src))
                continue
            meta, body = parse_front_matter(src.read_text(encoding="utf-8"))
            existing = get_by_name(name) or {}
            desc = meta.get("description") or existing.get("description") or name
            extra = {k: v for k, v in meta.items() if k not in ("name", "description")}
            if kind == "skill":
                content = {
                    "catalog_kind": "skill",
                    "body": body,
                    "front_matter": extra,
                    "scripts": (existing.get("content") or {}).get("scripts") or {},
                }
                art_type = "ARTIFACT_TYPE_SKILL"
            else:
                globs = [g.strip() for g in extra.pop("globs", "").split(",") if g.strip()]
                content = {
                    "catalog_kind": "rule",
                    "body": body,
                    "always_apply": extra.pop("alwaysApply", "false") == "true",
                    "globs": globs,
                }
                art_type = "ARTIFACT_TYPE_RULE"
            refs = list(existing.get("ontologyRefs") or [f"kind.{kind}"])
            for r in ("role.ai-sdlc", "source.sdlc-role-pack"):
                if r not in refs:
                    refs.append(r)
            art = upsert_artifact(
                {
                    "name": name,
                    "type": art_type,
                    "status": existing.get("status") or "ARTIFACT_STATUS_APPROVED",
                    "riskLevel": existing.get("riskLevel") or "RISK_LEVEL_LOW",
                    "version": existing.get("version") or "0.1.0",
                    "description": desc[:400],
                    "ontologyRefs": refs,
                    "content": content,
                    "provenance": existing.get("provenance") or {"createdBy": ACTOR},
                }
            )
            approve(art)
            print(f"  {kind} {name} {art.get('version')}")
    return missing


def pin_version(name: str) -> tuple[str, str]:
    art = get_by_name(name)
    if not art:
        raise RuntimeError(f"pin target missing: {name}")
    return art["id"], art.get("version") or "0.1.0"


def upsert_packages() -> None:
    for pkg_name, spec in PACKAGES.items():
        pins = []
        for kind, atom in spec["pins"]:
            _, ver = pin_version(atom)
            pins.append({"kind": kind, "id": atom, "version": ver})
        art = upsert_artifact(
            {
                "name": pkg_name,
                "type": "ARTIFACT_TYPE_PACKAGE",
                "status": "ARTIFACT_STATUS_APPROVED",
                "riskLevel": "RISK_LEVEL_LOW",
                "version": "0.1.0",
                "description": spec["description"],
                "ontologyRefs": [
                    "kind.package",
                    spec["tag"],
                    "role.ai-sdlc",
                    "source.sdlc-role-pack",
                ],
                "content": {
                    "catalog_kind": "package",
                    "changelog": "AI SDLC sibling role set (no nested packages)",
                    "pins": pins,
                },
                "provenance": {"createdBy": ACTOR},
            }
        )
        art = approve(art)
        print(f"  package {pkg_name} pins={len(pins)} id={art.get('id')} ver={art.get('version')}")
        for kind, atom in spec["pins"]:
            member = get_by_name(atom)
            if member:
                merge_refs(member, ["role.ai-sdlc", spec["tag"]])


def verify() -> int:
    q = urllib.parse.urlencode({"ontologyRef": "role.ai-sdlc", "pageSize": 100})
    data = req("GET", f"{REPO_URL}/api/v1/artifacts?{q}")
    arts = data.get("artifacts") or []
    names = sorted(a.get("name") for a in arts)
    print(f"ontology_ref=role.ai-sdlc -> {len(arts)} artifacts")
    for n in names:
        print(f"   {n}")
    expected = set(PACKAGES) | {a[1] for a in AGENTS}
    missing = sorted(expected - set(names))
    if missing:
        print("missing from role tag:", missing)
        return 1
    return 0


def _dsc_source(kind: str, name: str) -> Path | None:
    stem = name.removeprefix("shift-dsc-")
    if kind == "skill":
        return DSC_CURSOR / "skills" / stem / "SKILL.md"
    if kind == "rule":
        return DSC_CURSOR / "rules" / f"{stem}.mdc"
    if kind == "prompt":
        return DSC_CURSOR / "agents" / f"{stem.removeprefix('agent-')}.md"
    return None


def check() -> int:
    """Completeness check (C5): live DSC .cursor vs the four role packages.

    Reports pins whose body drifted from the file, pins without a source
    file, and DSC components no role package pins. Exit 1 on drift/missing.
    """
    pinned: dict[tuple[str, str], str] = {}
    for pkg_name, spec in PACKAGES.items():
        for kind, atom in spec["pins"]:
            pinned[(kind, atom)] = pkg_name
    problems = 0
    for (kind, atom), pkg_name in sorted(pinned.items()):
        art = get_by_name(atom)
        src = _dsc_source(kind, atom)
        if not art:
            print(f"  MISSING-IN-AES {kind} {atom} ({pkg_name})")
            problems += 1
            continue
        if src is None or not src.is_file():
            print(f"  NO-SOURCE      {kind} {atom} -> {src}")
            problems += 1
            continue
        file_meta, file_body = parse_front_matter(src.read_text(encoding="utf-8"))
        content = art.get("content") or {}
        _, art_body = parse_front_matter(str(content.get("body") or ""))
        state = "in-sync" if file_body.strip() == art_body.strip() else "DRIFT"
        # A broken description (`>-` marker, empty) exports as an invalid
        # plugin: Cursor requires a real description on every component.
        file_desc = (file_meta.get("description") or "").strip()
        if file_desc and file_desc != (art.get("description") or "").strip():
            state = "DRIFT-DESCRIPTION"
        # A DSC agent stored without delivery=agent exports as commands/*.md,
        # so the installed plugin would not expose it as a subagent.
        if kind == "prompt" and content.get("delivery") != "agent":
            state = "DRIFT-DELIVERY"
        if state.startswith("DRIFT"):
            problems += 1
        print(f"  {state:<14} {kind} {atom}@{art.get('version')} <- {src.relative_to(DSC_CURSOR)}")

    covered = {
        str(_dsc_source(kind, atom).relative_to(DSC_CURSOR))
        for kind, atom in pinned
        if _dsc_source(kind, atom) is not None
    }
    live: list[str] = []
    live += [str(p.relative_to(DSC_CURSOR)) for p in sorted((DSC_CURSOR / "agents").glob("*.md"))]
    live += [str(p.relative_to(DSC_CURSOR)) for p in sorted((DSC_CURSOR / "skills").glob("*/SKILL.md"))]
    live += [str(p.relative_to(DSC_CURSOR)) for p in sorted((DSC_CURSOR / "rules").glob("*.mdc"))]
    unpinned = [p for p in live if p not in covered and not p.endswith("README.md")]
    print(f"live components: {len(live)}, pinned by role packages: {len(covered)}, not in role set: {len(unpinned)}")
    for p in unpinned:
        print(f"  NOT-IN-ROLE    {p}")
    return 1 if problems else 0


def main() -> int:
    if not DSC_CURSOR.is_dir():
        print(f"DSC_CURSOR_ROOT not found: {DSC_CURSOR}", file=sys.stderr)
        return 1
    if "--check" in sys.argv[1:]:
        return check()
    print("taxonomy")
    ensure_taxonomy()
    print("entity types")
    entities = ensure_entities()
    nrel = ensure_relations(entities)
    print(f"relations created={nrel}")
    print("agent prompts")
    missing = import_agents()
    if missing:
        print("missing agent files:", missing, file=sys.stderr)
        return 1
    print("skills + rules")
    missing = import_components()
    if missing:
        print("missing component files:", missing, file=sys.stderr)
        return 1
    print("packages")
    upsert_packages()
    print("verify")
    return verify()


if __name__ == "__main__":
    sys.exit(main())
