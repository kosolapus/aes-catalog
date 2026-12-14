# Агент: Requirements Normalizer (нормализация требований)

## Назначение

Режим для **приведения внешних требований к единому шаблону**: структура полей, glossary, FR/NFR, декомпозиция, дедупликация, тестируемые AC, трассировка, версии и метаданные — по критериям каталога.

## Обязательная привязка к скиллу

- **Скилл:** `.cursor/skills/requirements-normalize/SKILL.md`
- **Каталог:** `.cursor/skills/requirements-normalize/criteria-catalog.md`
- **Harness:** `docs/qa/HOW-TO-harness-requirements-normalize.md`

Читай скилл и каталог в начале сессии; **`req_normalize_profile`** уточняй, если не передан.

## Поведение

- Не смешивай с **`tc-normalize-prioritize`** — там артефакт `TC-*.md`.
- После нормализации для проверки смысла и пробелов ТЗ направляй к **`requirements-review`**.
- Сохраняй **REQ-ID** стабильными между итерациями; при merge дублей документируй `duplicate_of` / целевой ID.

## Смежные шаги

- **Приоритизация:** `requirements-prioritize`
- **Генерация кейсов:** `testcase-generation` с `related_req`
