---
name: playwright-heatmap
description: >-
  Строит HTML heatmap матрицы Playwright-кейсов из Markdown и JSON-отчётов: слои
  данных, имена файлов, шапка, модалка, baseline, api-capture, для /api/chat/message
  отдельное поле текста ответа чата в отчёте и heatmap. Use when the user mentions
  heatmap, хитмап, generate-heatmap, tc-heatmap, tc-playwright-heatmap, матрица
  кейсов Playwright, api-capture, or chat reply in test reports.
---

# Playwright: heatmap матрицы TC

## Эталон в `rag-testing-core` (эти пути)

| Что | Путь от корня репозитория |
|-----|---------------------------|
| Генератор | `playwright/scripts/generate-heatmap.mjs` |
| Запуск | `cd playwright` → `npm run heatmap` или `node scripts/generate-heatmap.mjs` |
| Baseline | `npm run heatmap:baseline` после полного прогона |
| Перехват API | `playwright/tests/apiRequestCapture.ts` |
| Шаблон раннера | `playwright/tests/tc-matrix.spec.ts` |
| HOW-TO | `docs/qa/HOW-TO-harness-playwright-heatmap.md` |
| Кейсы (в целевом проекте) | `cases_doc_search/cases_playwright/**/*.md` (или `CASES_ROOT`) |
| Выход | `playwright/test-results/heatmaps/tc-heatmap-run-*.html` и `tc-playwright-heatmap-run-*.html` в корне репо |

**Персональная копия** (другие машины/проекты по умолчанию): `~/.cursor/skills/playwright-heatmap/`.

## Другие проекты

Скопируйте `playwright/` из core или сохраняйте **контракт** ниже (слои, именование, историчность, UI модалки). Адаптируйте `CASES_ROOT`, `root`, пути к `results.json` / `playwright-report`.

## Слои результата по `id` кейса (строго по порядку)

1. `test-results/results.json` (от последнего прогона)
2. `test-results/results-baseline.json` (снимок после полного прогона)
3. Встроенный ZIP в `playwright-report/index.html`
4. Иначе статус «нет в отчёте» (`no_run`)

Частичный прогон не должен «стирать» статусы остальных id при наличии baseline/HTML.

## Имена файлов heatmap

- Формат: `tc-heatmap-run-dd-mm-yyyy-hh-mm-ss-mmm.html` (локальное время **начала** прогона + **миллисекунды** в имени, чтобы два прогона в одну секунду не перезаписывали друг друга).
- **Тот же прогон** (тот же min `startTime` в JSON, до мс) → **тот же файл, перезапись**.
- **Другой прогон** → всегда **новый** файл; **никогда не удалять** существующие heatmap (в т.ч. легаси `run-<ms>-<ms>`: если целевой файл уже есть — легаси не трогать, не `unlink`).

Копия в корне репозитория: префикс `tc-playwright-heatmap-run-…`.

Без метаданных прогона в JSON: фиксированные имена `tc-heatmap-no-run-metadata.html` (перезапись).

## Шапка heatmap

Только одна строка: **Начало прогона** и **конец прогона** (`ДД.ММ.ГГГГ ЧЧ:ММ`, локально), **кейсов: N**. Не добавлять mtime файлов, счётчики слоёв, пояснения про baseline/HTML в эту строку.

Окно прогона: min `startTime`, max `startTime + duration` по всем результатам в выбранном JSON (сначала `results.json`, иначе baseline).

## Модалка по клику на ячейку

- **Ожидаемое**: из Markdown — строка запроса (`method` + `path` из frontmatter); текст «Ожидаемый результат» разнести на «код ответа» и «тело/структура» эвристикой; при том же `path`+`method` показать ориентир позитивного кейса (id без neg/invalid в имени).
- **Фактическое**: сначала перехват HTTP из `api-capture.json` (метод, URL, статус, тело); при сбое теста — полный лог в `<details>`; сообщения об ошибках — **без ANSI** (`stripAnsi`).
- Не выводить: подсказки «из секции Markdown», «по слою results/baseline», псевдо-URL `playwright://…`.
- Кнопка закрытия модалки: символ **×**, `aria-label`/`title` «Закрыть».

## POST `/api/chat/message`: текст ответа чата (обязательный контракт)

Сохранять **и** сырое превью тела (`bodyPreview`), **и** выделенный текст ответа ассистента для последующих heatmap и отчётов.

1. **Перехват** (`playwright/tests/apiRequestCapture.ts`): для URL с путём `/api/chat/message` в каждой записи `ApiCaptureEntry` заполнять опциональное поле **`chatReplyPreview`** — из JSON (поля вроде `message`, `content`, `answer`, `messages[]` с ролью assistant, `choices[0].message.content`, `delta.content`, вложенные `data` и т.д.) или, если не JSON / не распознано, начало тела ответа; лимиты превью задать константами в том же файле.
2. **Heatmap** (`playwright/scripts/generate-heatmap.mjs`): если у записи перехвата есть `chatReplyPreview`, в модалке показывать блок **«Текст ответа чата»** (отдельно от превью полного тела **«Тело ответа (превью)»**).
3. Новые эндпоинты чата с другим путём — по запросу расширять условие URL и парсер, не убирая `bodyPreview`.

## Сбор api-capture при падении теста

В `tc-matrix.spec.ts` прикрепление `api-capture.json` выполнять в **`finally`** после обёртки запросов, чтобы при падении на `expect` перехват всё равно попал в отчёт и heatmap.

## Где править

- Логика heatmap: `playwright/scripts/generate-heatmap.mjs`.
- Перехват HTTP и `chatReplyPreview`: `playwright/tests/apiRequestCapture.ts`.
- Сбор вложений: `playwright/tests/tc-matrix.spec.ts`.
- Документация: `playwright/docs/MCP-VS-CLI-PLAYWRIGHT.md`, при необходимости `cases_doc_search/cases_playwright/RISK-MATRIX.md`.

## Команды агента

По запросу «пересобери хитмап» выполняй генератор из каталога `playwright` самостоятельно, не ограничивайся инструкциями пользователю.
