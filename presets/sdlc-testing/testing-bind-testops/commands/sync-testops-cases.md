# Синхронизация кейсов Markdown → ТестОпс

Автоматический импорт/обновление тест-кейсов из `cases_doc_search/cases_playwright/**/*.md` в проект **TestOps** ([reksoft.qatools.cloud, project 2](https://reksoft.qatools.cloud/project/2/test-cases)).

## Перед запуском

1. **API token** ТестОпс (не `REKSOFT_TOKEN`): [документация API](https://qatools.ru/docs/api). Хранить в `.env` или только в переменных сессии — **не коммитить**.
2. В корне `compliance` при необходимости `.env`:

```env
TESTOPS_ENDPOINT=https://reksoft.qatools.cloud
TESTOPS_API_TOKEN=<токен>
TESTOPS_PROJECT_ID=2
```

Первый импорт в **пустой** проект: один раз `TESTOPS_SKIP_MERGE=1`.

Точечное обновление: `TESTOPS_ONLY_IDS=TC-…` — скрипт **всегда** подтягивает `allure_id` (игнорирует `TESTOPS_SKIP_MERGE`), чтобы не создавать дубликаты в TMS.

## Запуск (PowerShell)

Из корня `compliance`:

```powershell
node --env-file=.env cases_doc_search/cases_playwright/scripts/sync-testops.mjs
```

Без записи в ТестОпс (проверка CSV):

```powershell
$env:TESTOPS_DRY_RUN='1'
$env:TESTOPS_ENDPOINT='https://reksoft.qatools.cloud'
$env:TESTOPS_PROJECT_ID='2'
node cases_doc_search/cases_playwright/scripts/sync-testops.mjs
```

Только сгенерировать CSV-файл:

```powershell
node cases_doc_search/cases_playwright/scripts/export-testops-csv.mjs
```

Выход по умолчанию: `cases_doc_search/cases_playwright/testops-import.csv`.

## CI

Workflow: `.github/workflows/testops-sync-weekly.yml` (понедельник 06:00 UTC, ручной запуск). Secret: `TESTOPS_API_TOKEN`.

## Детали и перенос на другие проекты

См. `cases_doc_search/cases_playwright/INTEGRATION-TESTOPS.md` и персональный skill **testops-markdown-sync** (`~/.cursor/skills/testops-markdown-sync/`).
