---
name: testops-markdown-sync
description: >-
  Syncs Markdown test cases (YAML frontmatter + sections) to QA Tools TestOps via REST:
  CSV generation, JWT auth, import pipeline, optional CI. Use when integrating with
  TestOps, qatools.cloud, Allure TestOps-style API, Markdown TMS export, or automating
  testcase import from Git.
---

# TestOps: синхронизация Markdown-кейсов

## Этот репозиторий (compliance)

| Что | Путь от корня репозитория |
|-----|---------------------------|
| Кейсы | `cases_doc_search/cases_playwright/**/*.md` |
| Скрипты | `cases_doc_search/cases_playwright/scripts/testops-csv-lib.mjs`, `export-testops-csv.mjs`, `sync-testops.mjs` |
| Документация | `cases_doc_search/cases_playwright/INTEGRATION-TESTOPS.md` |
| CI | `.github/workflows/testops-sync-weekly.yml` |
| Команда Cursor | `.cursor/commands/sync-testops-cases.md` |

Персональная копия skill (другие проекты): `~/.cursor/skills/testops-markdown-sync/`.

## Когда применять

Пользователь или репозиторий упоминают: **ТестОпс**, **qatools**, **reksoft.qatools.cloud**, **импорт кейсов**, **Markdown → TMS**, **недельная синхронизация кейсов**, **API token TestOps**.

## Архитектура (перенос на другой проект)

1. **Источник**: дерево `TC-*.md` с frontmatter (`id`, `tags`, `priority`, `automation`, …) и секциями `## Цель`, `## Предусловия`, `## Шаги`, `## Ожидаемый результат`, опционально `## Постусловия`, `## Заметки для Playwright`. В **`tags`** для планов и TMS рекомендуется один тег **`prio-low` / `prio-medium` / `prio-high`** (см. `.cursor/skills/tc-normalize-prioritize/SKILL.md`); при маппинге импорта **сохраняйте** теги в колонке тегов или в отдельном поле приоритета по правилам целевой TMS.
2. **Библиотека CSV** (`testops-csv-lib.mjs`): обход дерева, парсинг frontmatter (**строки разбивать по `\r?\n`**, иначе на Windows ломается поле `id`), сбор колонок импорта.
3. **Экспорт в файл** (`export-testops-csv.mjs`): опционально `TESTOPS_CSV_OUT`.
4. **Синхронизация по API** (`sync-testops.mjs`): JWT → при необходимости merge `allure_id` → upload → `info` → `preview` → `submit`.

## Критические правила API (иначе 4xx/0 импортов)

| Тема | Правило |
|------|---------|
| **OAuth** | `POST {ENDPOINT}/api/uaa/oauth/token` с телом **`application/x-www-form-urlencoded`**: `grant_type=apitoken&scope=openid&token=...`. Не `multipart/form-data`. В Node `fetch` **не** передавать заголовок `Expect`. |
| **Колонка folder** | В CSV для API импорта значение — **JSON-массив сегментов пути**, например `["api","delete"]`, а не строка `api/delete`. Иначе ошибка вида `folder must be a JSON array of strings`. |
| **Слияние allure_id** | Не полагаться на экспорт CSV из ТестОпс для пары (id, name) — на части инстансов падает с NPE. Собирать карту **`GET /api/testcase?projectId=&page=&size=`** (пагинация): `id` → строка для колонки `allure_id`, ключ — поле **`name`** (должно совпадать с колонкой `name` в вашем CSV). |
| **Маппинг импорта** | Массив `mapping` в `preview`/`submit` должен **по порядку столбцов** совпадать с CSV. Если в файле **нет** колонки `allure_id`, первая запись маппинга — `name`, не `allure_id`. Поле тегов: `{ "field": "tag", "itemsSeparator": ", " }` при перечислении через запятую в ячейке. |
| **Первый залив** | Если в проекте ещё нет кейсов для сопоставления, один прогон с **`TESTOPS_SKIP_MERGE=1`** (без колонки `allure_id`), затем обычный режим с merge. |
| **Точечное обновление** | При **`TESTOPS_ONLY_IDS`** скрипт **всегда** делает merge по `allure_id` и **игнорирует** `TESTOPS_SKIP_MERGE`, иначе при непустом проекте импорт без `allure_id` создаёт **дубликат** кейса с тем же именем. |
| **Теги слоя** | В колонку `tags` попадает строка из frontmatter; для фильтров в TMS держите **`layer-*`** (и **`prio-*`**) в массиве `tags` в Markdown — см. `tc-normalize-prioritize` и `normalize-tc-playwright.mjs`. |

## Переменные окружения

- Обязательные для `sync-testops.mjs`: `TESTOPS_ENDPOINT`, `TESTOPS_API_TOKEN`.
- `TESTOPS_PROJECT_ID` — число проекта (часто из URL `/project/N/`).
- Опции: `TESTOPS_SKIP_MERGE`, `TESTOPS_ONLY_IDS` (список `id` из frontmatter через запятую; при задании — merge принудительно), `TESTOPS_DRY_RUN`, `TESTOPS_CASES_ROOT` (корень с `TC-*.md`), `TESTOPS_LAYER_ID` / `TESTOPS_WORKFLOW_ID` / `TESTOPS_STATUS_ID` если `submit` требует.

Токен **никогда** не коммитить; в CI — только secrets.

## Документация

- Пользовательская: [docs.qatools.ru — импорт CSV](https://docs.qatools.ru/test-cases/import/), [API ТестОпс](https://qatools.ru/docs/api).
- Контракты: `{ENDPOINT}/swagger-ui.html` → Report Service (`/api/testcase`, импорт CSV), UAA.

## Что делает агент при запросе «подключи TestOps»

1. Проверить/создать скрипты по образцу (lib + export + sync), выровнять корень кейсов и имена колонок.
2. Включить **`folderPathToTestOpsCell`** (JSON-массив) в генерации CSV.
3. Исправить OAuth на **urlencoded**; убрать `Expect` из `fetch`.
4. Реализовать merge через **`GET /api/testcase`**, не через export CSV.
5. Добавить workflow (cron + `workflow_dispatch`) и `.env.example` без секретов.
6. Напомнить отозвать токен, если он светился в чате или в логах.

Подробный чеклист переноса и пример GitHub Actions — [reference.md](reference.md).
