# Reference: перенос автоматизации TestOps

## Реализация в этом репозитории (compliance)

- Скрипты: `cases_doc_search/cases_playwright/scripts/` (`testops-csv-lib.mjs`, `export-testops-csv.mjs`, `sync-testops.mjs`).
- Кейсы: `cases_doc_search/cases_playwright/`.
- Подробности запуска и CI: `cases_doc_search/cases_playwright/INTEGRATION-TESTOPS.md`.
- Skill в проекте: `.cursor/skills/testops-markdown-sync/` (эта папка).

## Чеклист нового репозитория

- [ ] Скопировать три модуля (или один пакет): `testops-csv-lib.mjs`, `export-testops-csv.mjs`, `sync-testops.mjs`.
- [ ] В lib: `DEFAULT_CASES_ROOT` → путь к дереву с `TC-*.md`.
- [ ] Согласовать **заголовки CSV** с маппингом в `buildImportMapping` / `csvImportOptionsBase` в `sync-testops.mjs`.
- [ ] Проверить парсинг frontmatter: `raw.split(/\r?\n/)` для ключей `id:` и т.д.
- [ ] Прогнать `TESTOPS_DRY_RUN=1`, затем импорт с `TESTOPS_SKIP_MERGE=1` при пустом проекте.
- [ ] Включить merge и убедиться, что `GET /api/testcase` возвращает те же `name`, что первая колонка после `allure_id` в CSV (обычно `id` из frontmatter).
- [ ] Точечный импорт (`TESTOPS_ONLY_IDS`): не полагаться на `TESTOPS_SKIP_MERGE` — в compliance `sync-testops.mjs` при `ONLY_IDS` merge принудительный, чтобы не плодить дубли.

## Пример GitHub Actions (еженедельно)

См. готовый файл `.github/workflows/testops-sync-weekly.yml` в этом репозитории. Шаблон:

```yaml
on:
  schedule:
    - cron: '0 6 * * 1'
  workflow_dispatch:

jobs:
  sync:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '20'
      - run: node path/to/scripts/sync-testops.mjs
        env:
          TESTOPS_ENDPOINT: https://your-instance.qatools.cloud
          TESTOPS_API_TOKEN: ${{ secrets.TESTOPS_API_TOKEN }}
          TESTOPS_PROJECT_ID: ${{ vars.TESTOPS_PROJECT_ID }}
```

Если `vars.TESTOPS_PROJECT_ID` пусто, в скрипте можно задать дефолт (как в `sync-testops.mjs` здесь: `2`).

## Копия skill для других машин

Дублировать каталог `.cursor/skills/testops-markdown-sync/` в новый репозиторий или использовать персональный skill `~/.cursor/skills/testops-markdown-sync/`.
