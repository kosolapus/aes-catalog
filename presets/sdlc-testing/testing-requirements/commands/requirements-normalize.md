# Нормализация требований (Ф / НФ / формальный артефакт)

Запусти роль **Requirements Normalizer**: прочитай `.cursor/skills/requirements-normalize/SKILL.md` и `.cursor/skills/requirements-normalize/criteria-catalog.md`.

**Вход:** сырые требования с проекта (таблица, экспорт Jira/Confluence, Markdown, текст); опционально — действующий шаблон команды или ссылка на регламент.

**Профиль `req_normalize_profile`:** `norm-process-audit` | `norm-batch-ingest` (дефолт при списке REQ) | `norm-governance` | `norm-automation-ready` — см. каталог, раздел 4.

**Выход:** нормализованные записи или дельта полей; чеклист по ID критериев; дедуп/эпики; glossary-замечания; по запросу — JSON из скилла.

**Связка:** содержание — `/requirements-review`; порядок беклога — `/requirements-prioritize`; **не путать** с `/tc-normalize-prioritize` (тест-кейсы). Полная SDLC-цепочка REQ → TC → RTM — `docs/qa/HOW-TO-harness-sdlc.md`. Harness: `docs/qa/HOW-TO-harness-requirements-normalize.md`.

- Скилл: `.cursor/skills/requirements-normalize/SKILL.md`
- Агент: `.cursor/agents/requirements-normalizer.md`
