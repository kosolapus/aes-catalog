#!/usr/bin/env python3
"""Cut sdlc-testing-framework into catalog layers under presets/sdlc-testing.

Source is a checkout of the classic QA harness (skills, commands, agents,
rules, HOW-TO, pattern library, bug template). Each layer becomes a Cursor
plugin. domain.json records which layers form role.testing and which of
them install with the development roles.

    python3 scripts/slice-sdlc-testing.py
    SDLC_TESTING_SRC=/path/to/sdlc-testing-framework python3 scripts/slice-sdlc-testing.py

A project sample spreadsheet (DomLenta) is listed in domain.json as excluded:
it is one engagement's file, not a practice atom.
"""

from __future__ import annotations

import json
import os
import shutil
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DEST = ROOT / "presets" / "sdlc-testing"
SRC = Path(
    os.environ.get(
        "SDLC_TESTING_SRC",
        str(Path.home() / "Downloads" / "sdlc-testing-framework-main-2"),
    )
)

DEV_ROLES = ["role.ai-sdlc", "role.frontend-react"]

# id, package, title, description, in_role, install_on_dev, skills, commands, agents, rules, extras
# extras: (skill, source relative to SRC, dest relative to the skill dir)
LAYERS: list[dict] = [
    {
        "id": "testing-guard",
        "package": "package.testing.guard",
        "title": "Предохранители",
        "description": "Безопасное удаление и работа с секретами. Срабатывает в любом репозитории, где агент пишет и удаляет файлы.",
        "in_role": True,
        "install": True,
        "skills": ["safe-delete"],
        "commands": ["safe-delete"],
        "agents": ["safe-delete-guard"],
        "rules": ["safe-delete.mdc", "data-security.mdc"],
        "extras": [("safe-delete", "docs/qa/HOW-TO-harness-safe-delete.md", "HOW-TO-harness-safe-delete.md")],
    },
    {
        "id": "testing-language",
        "package": "package.testing.language",
        "title": "Русский язык артефактов",
        "description": "Проверка русского языка в Markdown-артефактах QA (ревью, TC, матрицы, планы, черновики багов).",
        "in_role": True,
        "install": False,
        "skills": ["ru-artifact-check"],
        "commands": [],
        "agents": [],
        "rules": ["ru-artifact-check.mdc"],
        "extras": [],
    },
    {
        "id": "testing-ingest",
        "package": "package.testing.ingest",
        "title": "Вход из Office",
        "description": "Перевод docx и xlsx в Markdown, чтобы требования можно было разобрать и задиффить.",
        "in_role": True,
        "install": True,
        "skills": ["office-to-markdown"],
        "commands": ["office-to-markdown"],
        "agents": [],
        "rules": ["office-to-markdown.mdc"],
        "extras": [],
    },
    {
        "id": "testing-requirements",
        "package": "package.testing.requirements",
        "title": "Требования",
        "description": "Приоритет, нормализация и ревью REQ, затем зазор между требованиями и кодом без опоры на тест-кейсы.",
        "in_role": True,
        "install": True,
        "skills": [
            "requirements-normalize",
            "requirements-prioritize",
            "requirements-review",
            "req-code-gap",
            "req-code-gap-review",
        ],
        "commands": [
            "requirements-normalize",
            "requirements-prioritize",
            "requirements-review",
            "req-code-gap",
            "req-code-gap-review",
        ],
        "agents": [
            "requirements-normalizer",
            "requirements-prioritizer",
            "requirements-reviewer",
            "req-code-gap-analyst",
            "req-code-gap-reviewer",
        ],
        "rules": [],
        "extras": [
            ("requirements-normalize", "docs/qa/HOW-TO-harness-requirements-normalize.md", "HOW-TO-harness-requirements-normalize.md"),
            ("requirements-prioritize", "docs/qa/HOW-TO-harness-requirements-prioritize.md", "HOW-TO-harness-requirements-prioritize.md"),
            ("requirements-review", "docs/qa/HOW-TO-harness-requirements-review.md", "HOW-TO-harness-requirements-review.md"),
            ("requirements-review", "docs/qa/HOW-TO-harness-requirements.md", "HOW-TO-harness-requirements.md"),
            ("req-code-gap", "docs/qa/HOW-TO-harness-req-code-gap.md", "HOW-TO-harness-req-code-gap.md"),
        ],
    },
    {
        "id": "testing-cases",
        "package": "package.testing.cases",
        "title": "Чек-листы и тест-кейсы",
        "description": "Чек-листы, генерация и нормализация TC-*.md, качество кейсов, нумерация, выгрузка в Postman, смысловые дубли.",
        "in_role": True,
        "install": False,
        "skills": [
            "checklist-author",
            "checklist-quality-review",
            "checklist-to-testcase",
            "testcase-generation",
            "tc-normalize-prioritize",
            "tc-quality-review",
            "tc-section-numbering-guard",
            "tc-postman-export",
            "artifact-semantic-dedup",
        ],
        "commands": [
            "checklist-author",
            "checklist-quality-review",
            "checklist-to-testcase",
            "tc-normalize-prioritize",
            "tc-quality-review",
            "tc-section-numbering-guard",
            "tc-postman-export",
            "tc-case-fix-from-review",
            "artifact-semantic-dedup",
        ],
        "agents": [
            "checklist-author",
            "checklist-to-testcase-converter",
            "tc-normalize-prioritize",
            "tc-quality-review",
            "tc-section-numbering-guard",
            "tc-postman-export",
            "tc-case-fix-from-review",
            "artifact-semantic-dedup",
        ],
        "rules": [
            "checklist-harness.mdc",
            "enumerated-coverage.mdc",
            "tc-api-http-status-steps.mdc",
            "tc-section-numbering.mdc",
            "tc-task-folder-naming.mdc",
        ],
        "extras": [
            ("tc-quality-review", "docs/qa/HOW-TO-harness-tc-suite-alignment.md", "HOW-TO-harness-tc-suite-alignment.md"),
            ("testcase-generation", "docs/qa/HOW-TO-harness-test-case.md", "HOW-TO-harness-test-case.md"),
        ],
    },
    {
        "id": "testing-trace",
        "package": "package.testing.trace",
        "title": "Трассировка",
        "description": "Матрица REQ↔TC или REQ↔CL и ревью матрицы. В разработке соответствует правилу «каждый критерий приёмки закрыт тестом». Шаблоны xlsx лежат рядом со скиллом в пресете; в атом каталога попадает markdown-слепок, бинарные xlsx импорт не забирает.",
        "in_role": True,
        "install": True,
        "skills": ["traceability-matrix", "traceability-matrix-review"],
        "commands": ["traceability-matrix", "traceability-matrix-review"],
        "agents": ["traceability-matrix-author", "traceability-matrix-reviewer"],
        "rules": [],
        "extras": [
            ("traceability-matrix", "docs/qa/qa-sdlc-matrix-template.from-xlsx.md", "qa-sdlc-matrix-template.from-xlsx.md"),
            ("traceability-matrix", "docs/qa/qa-sdlc-matrix-template.xlsx", "qa-sdlc-matrix-template.xlsx"),
            ("traceability-matrix", "docs/qa/qa-sdlc-matrix-template_ver7.xlsx", "qa-sdlc-matrix-template_ver7.xlsx"),
            ("traceability-matrix", "docs/qa/qa-sdlc-matrix-template_ver8.xlsx", "qa-sdlc-matrix-template_ver8.xlsx"),
        ],
    },
    {
        "id": "testing-plan",
        "package": "package.testing.plan",
        "title": "Стратегия, план и сьюты",
        "description": "Тестовая стратегия, план прогона и группировка стабильных кейсов в сьюты. Это контур тест-менеджера, не шаг задачи разработки.",
        "in_role": True,
        "install": False,
        "skills": [
            "test-strategy",
            "test-plan-composer",
            "test-plan-quality-review",
            "test-suite-composer",
            "test-suite-quality-review",
        ],
        "commands": [
            "test-strategy",
            "test-strategy-review",
            "test-strategy-browser-explorer",
            "test-plan-composer",
            "test-plan-quality-review",
            "test-suite-composer",
            "test-suite-quality-review",
        ],
        "agents": [
            "test-strategy-author",
            "test-strategy-reviewer",
            "test-strategy-browser-explorer",
            "test-plan-composer",
            "test-plan-quality-reviewer",
            "test-suite-composer",
            "test-suite-quality-reviewer",
        ],
        "rules": [
            "test-strategy.mdc",
            "test-plan-security-rc.mdc",
            "test-suite-composer.mdc",
            "ts-task-folder-naming.mdc",
        ],
        "extras": [
            ("test-strategy", "docs/qa/HOW-TO-harness-test-strategy-review.md", "HOW-TO-harness-test-strategy-review.md"),
            ("test-plan-composer", "docs/qa/HOW-TO-harness-test-plan.md", "HOW-TO-harness-test-plan.md"),
            ("test-plan-composer", "docs/qa/gen-plan-tables.mjs", "gen-plan-tables.mjs"),
            ("test-suite-composer", "docs/qa/HOW-TO-harness-test-suite.md", "HOW-TO-harness-test-suite.md"),
        ],
    },
    {
        "id": "testing-automation",
        "package": "package.testing.automation",
        "title": "Стратегия автоматизации",
        "description": "Стратегия автоматизации, переход от тест-кейса к автотесту и раскладка AT-TASK. Папки AT-TASK не совпадают с e2e репозитория разработки.",
        "in_role": True,
        "install": False,
        "skills": ["automation-strategy"],
        "commands": ["automation-strategy-review", "tc-create-to-automation"],
        "agents": ["automation-strategy-reviewer"],
        "rules": ["automation-strategy.mdc", "at-task-folder-naming.mdc"],
        "extras": [
            ("automation-strategy", "docs/qa/HOW-TO-harness-automation-strategy-review.md", "HOW-TO-harness-automation-strategy-review.md"),
        ],
    },
    {
        "id": "testing-autotest",
        "package": "package.testing.autotest",
        "title": "Качество автотестов",
        "description": "Ревью качества автотестов и хитмап Playwright. Правило ревью включается на запрос про качество тестов, а не на каждый коммит.",
        "in_role": True,
        "install": True,
        "skills": ["autotest-quality-review", "playwright-heatmap"],
        "commands": ["autotest-quality-review"],
        "agents": ["autotest-quality-reviewer"],
        "rules": ["autotest-quality-review.mdc", "playwright-heatmap.mdc"],
        "extras": [
            ("playwright-heatmap", "docs/qa/HOW-TO-harness-playwright-heatmap.md", "HOW-TO-harness-playwright-heatmap.md"),
        ],
    },
    {
        "id": "testing-run",
        "package": "package.testing.run",
        "title": "Прогон и отчёт",
        "description": "План прогона с ручным прохождением, отчёт и черновики багов по классическому шаблону.",
        "in_role": True,
        "install": False,
        "skills": ["task-run", "test-run-report", "bug-draft-from-failures"],
        "commands": ["task-run", "test-run-report", "bug-draft-from-failures"],
        "agents": ["task-run-worker", "test-run-reporter", "bug-draft-from-failures"],
        "rules": ["task-run.mdc"],
        "extras": [
            ("task-run", "docs/qa/HOW-TO-harness-task-run.md", "HOW-TO-harness-task-run.md"),
            ("bug-draft-from-failures", "templates/bug_drafts_classic.md", "templates/bug_drafts_classic.md"),
        ],
    },
    {
        "id": "testing-failures",
        "package": "package.testing.failures",
        "title": "Разбор падений",
        "description": "Классификация причина→следствие по библиотеке паттернов после падения автотестов или хитмапа.",
        "in_role": True,
        "install": True,
        "skills": ["run-failure-analysis"],
        "commands": ["run-failure-analysis"],
        "agents": ["run-failure-analyst"],
        "rules": ["run-failure-analysis.mdc"],
        "extras": [
            ("run-failure-analysis", "docs/qa/HOW-TO-harness-run-failure-analysis.md", "HOW-TO-harness-run-failure-analysis.md"),
            ("run-failure-analysis", "pattern_library", "pattern_library"),
        ],
    },
    {
        "id": "testing-orchestrator",
        "package": "package.testing.orchestrator",
        "title": "Оркестратор QA",
        "description": "Цепочка task-design: ревью REQ → тест-кейсы → матрица → вопрос про автотесты. Это не оркестратор задачи разработки.",
        "in_role": True,
        "install": False,
        "skills": ["task-design"],
        "commands": ["task-design"],
        "agents": ["task-design-worker"],
        "rules": ["task-design.mdc"],
        "extras": [
            ("task-design", "docs/qa/HOW-TO-harness-task-design.md", "HOW-TO-harness-task-design.md"),
            ("task-design", "docs/qa/HOW-TO-harness-sdlc.md", "HOW-TO-harness-sdlc.md"),
            ("task-design", "docs/qa/HOW-TO-harness-project.md", "HOW-TO-harness-project.md"),
        ],
    },
    {
        "id": "testing-bind-testops",
        "package": "package.testing.bind.testops",
        "title": "Привязка TestOps",
        "description": "Синхронизация Markdown-кейсов с TestOps. Ставится на проект, где TMS подключён, и не входит в роль по умолчанию.",
        "in_role": False,
        "install": False,
        "skills": ["testops-markdown-sync"],
        "commands": ["sync-testops-cases"],
        "agents": [],
        "rules": [],
        "extras": [],
    },
]

# Orchestrator drives the mandatory QA chain. Run needs failure analysis.
# TestOps needs cases. Development roles require only the layers that install
# with them (same list as install=True).
REQUIRES: list[tuple[str, str]] = [
    ("package.testing.orchestrator", "package.testing.language"),
    ("package.testing.orchestrator", "package.testing.requirements"),
    ("package.testing.orchestrator", "package.testing.cases"),
    ("package.testing.orchestrator", "package.testing.trace"),
    ("package.testing.orchestrator", "package.testing.automation"),
    ("package.testing.orchestrator", "package.testing.autotest"),
    ("package.testing.run", "package.testing.failures"),
    ("package.testing.bind.testops", "package.testing.cases"),
]

EXCLUDED = [
    {
        "path": "docs/qa/AI SDLC DomLenta ver1.xlsx",
        "reason": "Образец одного проекта (DomLenta), не атом практики.",
    }
]


def domain_document() -> dict:
    layers = []
    for layer in LAYERS:
        item = {
            "id": layer["id"],
            "package": layer["package"],
            "title": layer["title"],
            "description": layer["description"],
            "in_role": layer["in_role"],
            "binds": list(DEV_ROLES) if layer["install"] else [],
            "skills": layer["skills"],
            "commands": layer["commands"],
            "agents": layer["agents"],
            "rules": layer["rules"],
        }
        layers.append(item)
    requires = [{"from": a, "to": b} for a, b in REQUIRES]
    for layer in LAYERS:
        if layer["install"]:
            for role in DEV_ROLES:
                requires.append({"from": role, "to": layer["package"]})
    return {
        "domain": "domain.testing",
        "role": "role.testing",
        "source": "source.sdlc-testing-framework",
        "prefix": "qa-",
        "layers": layers,
        "requires": requires,
        "excluded": EXCLUDED,
    }


def agents_md(layer: dict) -> str:
    if layer["install"]:
        bind = (
            "Привязка к разработке: пакет входит в выгрузку `role.ai-sdlc` и "
            "`role.frontend-react`. Роли разработки вызывают его точечно и не "
            "запускают оркестратор QA `task-design`."
        )
    else:
        bind = (
            "К ролям разработки не привязан: в выгрузку `role.ai-sdlc` и "
            "`role.frontend-react` не входит."
        )
    if layer["in_role"]:
        role = "Входит в роль `role.testing`."
    else:
        role = "Пакет привязки: в роль `role.testing` по умолчанию не входит, в домен `domain.testing` входит."
    return (
        f"# {layer['title']}\n\n"
        f"{layer['description']}\n\n"
        f"Пакет каталога `{layer['package']}`. {role} {bind}\n"
    )


def plugin_json(layer: dict) -> str:
    body = {
        "name": layer["id"],
        "version": "0.1.0",
        "description": layer["description"],
        "author": {"name": "AES catalog"},
    }
    return json.dumps(body, ensure_ascii=False, indent=2) + "\n"


def copy_extra(skill_dir: Path, src_rel: str, dest_rel: str) -> None:
    src = SRC / src_rel
    dest = skill_dir / dest_rel
    if not src.exists():
        raise SystemExit(f"missing extra: {src}")
    dest.parent.mkdir(parents=True, exist_ok=True)
    if src.is_dir():
        if dest.exists():
            shutil.rmtree(dest)
        shutil.copytree(src, dest)
    else:
        shutil.copy2(src, dest)


def consumed_paths() -> set[str]:
    found: set[str] = set()
    for layer in LAYERS:
        for name in layer["skills"]:
            base = SRC / ".cursor" / "skills" / name
            if not (base / "SKILL.md").is_file():
                raise SystemExit(f"missing skill: {name}")
            for path in base.rglob("*"):
                if path.is_file():
                    found.add(path.relative_to(SRC).as_posix())
        for name in layer["commands"]:
            path = SRC / ".cursor" / "commands" / f"{name}.md"
            if not path.is_file():
                raise SystemExit(f"missing command: {name}")
            found.add(path.relative_to(SRC).as_posix())
        for name in layer["agents"]:
            path = SRC / ".cursor" / "agents" / f"{name}.md"
            if not path.is_file():
                raise SystemExit(f"missing agent: {name}")
            found.add(path.relative_to(SRC).as_posix())
        for name in layer["rules"]:
            path = SRC / ".cursor" / "rules" / name
            if not path.is_file():
                raise SystemExit(f"missing rule: {name}")
            found.add(path.relative_to(SRC).as_posix())
        for _skill, src_rel, _dest in layer["extras"]:
            src = SRC / src_rel
            if not src.exists():
                raise SystemExit(f"missing extra: {src_rel}")
            if src.is_dir():
                for path in src.rglob("*"):
                    if path.is_file():
                        found.add(path.relative_to(SRC).as_posix())
            else:
                found.add(src_rel)
    return found


def expected_paths() -> set[str]:
    roots = [
        SRC / ".cursor" / "skills",
        SRC / ".cursor" / "commands",
        SRC / ".cursor" / "agents",
        SRC / ".cursor" / "rules",
        SRC / "docs" / "qa",
        SRC / "templates",
        SRC / "pattern_library",
    ]
    found: set[str] = set()
    for root in roots:
        if not root.exists():
            raise SystemExit(f"missing source tree: {root}")
        for path in root.rglob("*"):
            if path.is_file() and path.name != ".DS_Store":
                found.add(path.relative_to(SRC).as_posix())
    return found


def wipe_plugins() -> None:
    DEST.mkdir(parents=True, exist_ok=True)
    for child in DEST.iterdir():
        if child.name == "domain.json":
            continue
        if child.is_dir():
            shutil.rmtree(child)
        else:
            child.unlink()


def write_layer(layer: dict) -> None:
    plugin = DEST / layer["id"]
    (plugin / ".cursor-plugin").mkdir(parents=True)
    (plugin / ".cursor-plugin" / "plugin.json").write_text(plugin_json(layer), encoding="utf-8")
    (plugin / "AGENTS.md").write_text(agents_md(layer), encoding="utf-8")
    for name in layer["skills"]:
        shutil.copytree(SRC / ".cursor" / "skills" / name, plugin / "skills" / name)
    if layer["commands"]:
        (plugin / "commands").mkdir()
        for name in layer["commands"]:
            shutil.copy2(SRC / ".cursor" / "commands" / f"{name}.md", plugin / "commands" / f"{name}.md")
    if layer["agents"]:
        (plugin / "agents").mkdir()
        for name in layer["agents"]:
            shutil.copy2(SRC / ".cursor" / "agents" / f"{name}.md", plugin / "agents" / f"{name}.md")
    if layer["rules"]:
        (plugin / "rules").mkdir()
        for name in layer["rules"]:
            shutil.copy2(SRC / ".cursor" / "rules" / name, plugin / "rules" / name)
    for skill, src_rel, dest_rel in layer["extras"]:
        copy_extra(plugin / "skills" / skill, src_rel, dest_rel)


def write_marketplace(doc: dict) -> None:
    plugins = []
    for layer in doc["layers"]:
        plugins.append(
            {
                "name": layer["id"],
                "source": layer["id"],
                "description": layer["description"],
                "version": "0.1.0",
            }
        )
    raw = {
        "name": "domain-testing",
        "owner": {"name": "AES catalog"},
        "metadata": {
            "pluginRoot": "",
            "description": "Домен тестирования: слои классического QA SDLC",
        },
        "plugins": plugins,
    }
    path = DEST / ".cursor-plugin"
    path.mkdir(parents=True, exist_ok=True)
    (path / "marketplace.json").write_text(json.dumps(raw, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def main() -> int:
    if not (SRC / ".cursor" / "skills").is_dir():
        raise SystemExit(f"framework not found: {SRC}")
    covered = consumed_paths()
    expected = expected_paths()
    excluded = {item["path"] for item in EXCLUDED}
    missing = sorted(expected - covered - excluded)
    extra = sorted(covered - expected)
    unknown_excluded = sorted(excluded - expected)
    if missing or extra or unknown_excluded:
        if missing:
            print("unassigned:", file=sys.stderr)
            for path in missing:
                print(f"  {path}", file=sys.stderr)
        if extra:
            print("not in source:", file=sys.stderr)
            for path in extra:
                print(f"  {path}", file=sys.stderr)
        if unknown_excluded:
            print("excluded path missing:", file=sys.stderr)
            for path in unknown_excluded:
                print(f"  {path}", file=sys.stderr)
        return 1
    wipe_plugins()
    for layer in LAYERS:
        write_layer(layer)
    doc = domain_document()
    (DEST / "domain.json").write_text(json.dumps(doc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    write_marketplace(doc)
    installed = [layer["id"] for layer in LAYERS if layer["install"]]
    print(f"layers: {len(LAYERS)}")
    print(f"atoms: {len(covered)}")
    print(f"install with dev roles: {', '.join(installed)}")
    print(f"excluded: {', '.join(sorted(excluded))}")
    print(f"wrote {DEST}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
