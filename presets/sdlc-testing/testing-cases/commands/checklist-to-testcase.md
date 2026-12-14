# Чек-лист → тест-кейсы (CL → TC)

Запусти роль **Checklist to Testcase Converter**: прочитай `.cursor/skills/checklist-to-testcase/SKILL.md` и для шаблона кейса — `.cursor/skills/testcase-generation/SKILL.md`.

**Вход:** согласованные **`CL-*.md`** (желательно после `/checklist-quality-review`).

**Выход:** `TC-*.md` по правилам репозитория; таблица **CL-пункт → TC-id**; развилки (POST/PUT/DELETE, роли, коды) — **отдельные** TC.

**Сразу после конвертации (обязательно):** пост-проход **`artifact-semantic-dedup`** — дубли, границы, коды по REQ.

**Дальше:** `/tc-normalize-prioritize` → `/tc-quality-review` → при необходимости `/tc-case-fix-from-review` → затем **`/traceability-matrix`** (REQ↔TC) и **`/traceability-matrix-review`**.

- Скилл: `.cursor/skills/checklist-to-testcase/SKILL.md`
- Агент: `.cursor/agents/checklist-to-testcase-converter.md`
