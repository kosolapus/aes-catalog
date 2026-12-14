# Ревью требований (Ф / НФ / формальный артефакт, слои, профиль)

Запусти роль **Requirements Reviewer**: прочитай `.cursor/skills/requirements-review/SKILL.md` и каталог критериев `.cursor/skills/requirements-review/criteria-catalog.md`.

**Вход:** текст или путь к файлу требований; опционально OpenAPI, ссылки на макеты, связанные документы. Укажи **`req_review_profile`**: `requirements-full` | `requirements-pre-test-design` (дефолт, если не сказано) | `requirements-api-contract` | `requirements-ui-ux` | `requirements-nfr-regulatory` — см. каталог.

**Выход:** лаконичный Markdown-отчёт по `template_requirements_review_report.md` (резюме и вердикт, сильные стороны без колонки «Слой», единая таблица «Замечания и доработки» с полными названиями слоя и приоритета, вопросы, задачи). **Без JSON.**

**Связка:** перед генерацией `TC-*.md` — см. `docs/qa/HOW-TO-harness-requirements-review.md` и `docs/qa/HOW-TO-harness-test-case.md`.

**Сценарии проекта 2 и 3 (REQ на входе):** после генерации и/или ревью качества тест-кейсов обязательны **`/traceability-matrix`** и **`/traceability-matrix-review`** — порядок этапов в `docs/qa/HOW-TO-harness-sdlc.md`.

- Скилл: `.cursor/skills/requirements-review/SKILL.md`
- Агент: `.cursor/agents/requirements-reviewer.md`
- Harness: `docs/qa/HOW-TO-harness-requirements-review.md`
