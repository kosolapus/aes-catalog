# Приоритизация требований (Ф / НФ / формальный артефакт процесса)

Запусти роль **Requirements Prioritizer**: прочитай `.cursor/skills/requirements-prioritize/SKILL.md` и `.cursor/skills/requirements-prioritize/criteria-catalog.md`.

**Вход:** список требований (таблица/Markdown/текст) **или** описание процесса приоритизации для аудита; опционально — цель релиза, вместимость команды, ограничения регуляторики.

**Профиль `req_prioritize_profile`:** `prio-process-audit` | `prio-backlog-session` (дефолт при наличии списка) | `prio-governance-nfr` | `prio-tooling-quality` — см. каталог, раздел 4.

**Выход:** таблица ранжирования (если есть список) и/или матрица зрелости процесса по ID критериев; rationale; открытые вопросы; по запросу — JSON из скилла.

**Связка:** содержание ТЗ — `/requirements-review`; приоритеты в `TC-*.md` — `/tc-normalize-prioritize`. Полная цепочка для проектов с REQ на входе (в т.ч. RTM после ревью TC) — `docs/qa/HOW-TO-harness-sdlc.md`. Harness: `docs/qa/HOW-TO-harness-requirements-prioritize.md`.

- Скилл: `.cursor/skills/requirements-prioritize/SKILL.md`
- Агент: `.cursor/agents/requirements-prioritizer.md`
