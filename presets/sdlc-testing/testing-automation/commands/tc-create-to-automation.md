# Команда: сквозная цепочка TC -> Automation

Запусти оркестрацию пайплайна для артефакта тест-кейсов:

1. Создание/генерация `TC-*.md` (если кейсов нет или запросили обновление).
2. Нормализация и приоритизация.
3. Ревью качества TC.
4. Правки по замечаниям ревью.
5. Синхронизация в TMS (TestOps).
6. Автоматизация: реализация/обновление автотестов и запуск.

## Правила ветвления по входам

- Если есть требования -> **обязательно начать с анализа требований** (`/requirements-review` или скилл `requirements-review`, профиль `requirements-pre-test-design`; harness: `docs/qa/HOW-TO-harness-requirements-review.md`). При неоднозначном беклоге — `/requirements-prioritize` (`docs/qa/HOW-TO-harness-requirements-prioritize.md`). При **внешних разнородных** REQ — `/requirements-normalize` (`docs/qa/HOW-TO-harness-requirements-normalize.md`) до генерации TC. Далее пайплайн TC; **после** `/tc-quality-review` (и правок) — обязательно **`/traceability-matrix`** → **`/traceability-matrix-review`** (`docs/qa/HOW-TO-harness-sdlc.md`).
- Если есть **и** требования, **и** код (**сценарий 3**) — см. `docs/qa/HOW-TO-harness-project.md`, `docs/qa/HOW-TO-harness-requirements.md` § «Сценарий 3»: TC **генерировать только по REQ** (приложение — максимум ресерч, не источник ОР); **`/traceability-matrix`** и **`/traceability-matrix-review`** — **после** ревью качества TC, не сразу после нормализации (`docs/qa/HOW-TO-harness-sdlc.md`).
- Если есть только код и нет кейсов -> старт с генерации, дальше шаги 2-6.
- Если проект существующий и кейсы уже есть -> **пропустить генерацию**, старт с нормализации, дальше шаги 2-6.

## Вход (обязательно указать в сообщении)

- `mode`: `requirements` | `requirements-plus-code` (сценарий 3) | `code-only-no-tc` | `existing-code-with-tc`
- `scope_path`: путь к папке кейсов (`cases_doc_search/cases_playwright` или подслой)
- `layer_scope` (опционально): `api` | `ui` | `e2e` | `all`
- источники:
  - требования (док/ссылки/текст), если `mode=requirements`
  - кодовые артефакты, если кейсов нет
  - существующие `TC-*.md`, если проект уже с кейсами

## Выход

1. Обновленные файлы `TC-*.md` и отчеты нормализации/ревью.
2. Отчет по синхронизации в TMS (или dry-run CSV).
3. Список автоматизированных кейсов / пропусков.
4. Команды повторного локального запуска по слоям (api/ui) для воспроизводимости.

## Исполняемые команды (терминал)

Из корня `compliance`:

```powershell
node cases_doc_search/cases_playwright/scripts/normalize-tc-playwright.mjs
node --env-file=.env cases_doc_search/cases_playwright/scripts/sync-testops.mjs
```

Из `playwright`:

```powershell
npm test
```

## Слоевая изоляция

- Для `api`: `scope_path=cases_doc_search/cases_playwright/api`
- Для `ui`: `scope_path=cases_doc_search/cases_playwright/ui`
- При синхронизации использовать `TESTOPS_CASES_ROOT` на подслой.

## Безопасность

После импорта в TMS через `TESTOPS_API_TOKEN` удалить токен из окружения и отозвать его в TMS.
