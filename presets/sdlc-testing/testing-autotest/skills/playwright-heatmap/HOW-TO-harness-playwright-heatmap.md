# How to: Harness Playwright heatmap

Документ описывает **построение HTML heatmap** матрицы `TC-*.md` после прогона Playwright. Контракт слоёв и UI — в скилле `.cursor/skills/playwright-heatmap/SKILL.md`.

## Состав в `rag-testing-core`

| Артефакт | Путь |
|----------|------|
| Генератор | `playwright/scripts/generate-heatmap.mjs` |
| Baseline | `playwright/scripts/save-results-baseline.mjs` |
| Перехват API | `playwright/tests/apiRequestCapture.ts` |
| Шаблон раннера | `playwright/tests/tc-matrix.spec.ts` |
| npm-скрипты | `playwright/package.json` (`heatmap`, `heatmap:baseline`, `test:heat`) |
| CLI vs MCP | `playwright/docs/MCP-VS-CLI-PLAYWRIGHT.md` |

В целевом проекте каталог `playwright/` должен лежать рядом с деревом кейсов (по умолчанию генератор ищет `../cases_doc_search/cases_playwright`). Иначе задайте `CASES_ROOT`.

## Действия

1. **Прогон матрицы** (из `playwright/`): `npm test` или `npx playwright test`.
2. **Heatmap:** `npm run heatmap` (или сразу `npm run test:heat`).
3. **После полного прогона** — сохранить baseline: `npm run heatmap:baseline` (чтобы частичные прогоны не «стирали» статусы остальных id).
4. **Отчёт о прогоне:** `/test-run-report`.
5. **Черновики багов по падениям:** `/bug-draft-from-failures`.

## Выход

- `playwright/test-results/heatmaps/tc-heatmap-run-dd-mm-yyyy-hh-mm-ss-mmm.html`
- копия в корне репозитория: `tc-playwright-heatmap-run-…`

## Связка с другими harness

| Этап | Документ / команда |
|------|-------------------|
| Автоматизация TC | [HOW-TO-harness-test-case](./HOW-TO-harness-test-case.md) §2.8 |
| Отчёт прогона | `/test-run-report`, скилл `test-run-report` |
| Баг-драфты | `/bug-draft-from-failures` |
| Правило агента | `.cursor/rules/playwright-heatmap.mdc` |
