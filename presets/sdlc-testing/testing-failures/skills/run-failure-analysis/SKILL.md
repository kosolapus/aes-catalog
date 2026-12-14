---
name: run-failure-analysis
description: >-
  Analyzes classic Playwright heatmap/run failures: cause→effect classification,
  pattern library P00N, then classic bug drafts (no RAG evidence base). Use for
  анализ прогона, хитмап, классификатор ошибок, библиотека паттернов, cause-effect,
  bug drafts after AT run / task-run.
---

# Анализ прогона (heatmap) → паттерны причина→следствие → classic bug-drafts

## Назначение

Для **классических** проектов (API/UI/e2e Playwright):

1. разобрать прогон по heatmap / `results.json` / логам;
2. классифицировать падения как **причина → следствие**;
3. сопоставить / обновить **библиотеку паттернов** `P00N`;
4. собрать **черновики багов** по **классическому** шаблону (`templates/bug_drafts_classic.md`) через `bug-draft-from-failures`.

**Не** использовать RAG/library-шаблон с «доказательной базой» (`bug_drafts_library_report`) и не тянуть ЖС / RAGAS / `test_suites_harness`.

Связка с прогоном задачи: после `/task-run` (heatmap готов) → этот скилл → bug-drafts.

---

## Вход

| Параметр | Обязательность | Пример |
|----------|----------------|--------|
| Heatmap и/или results | да | `heatmaps/heatmap-TASK-94-12-08-2026.html`, `AT-TASK/…/test-results/results.json` |
| Задача / метка прогона | желательно | `TASK-94`, `regress-2026-08-12` |
| Стенд | да | URL из плана прогона / `.env` |
| TC/AT корни | желательно | `TC-TASK/…`, `AT-TASK/…` |

Если нет ни heatmap, ни `results.json` — **спросить** пути; не выдумывать падения.

---

## Чеклист

```
run-failure-analysis:
- [ ] 0. Контекст: пути heatmap/results, стенд, TASK-<N> (если есть)
- [ ] 1. Извлечь fail/skip/broken из прогона
- [ ] 2. Для каждого падения: cause → effect (+ kind/theme)
- [ ] 3. Сопоставить с pattern_library/classic/library.json → P00N
- [ ] 4. Новые паттерны — зарегистрировать в библиотеке (без дублей)
- [ ] 5. Отчёт анализа → reports/анализ_прогонов/…
- [ ] 6. RU-check отчёта
- [ ] 7. Черновики багов по classic-шаблону (один корень → один баг)
- [ ] 8. RU-check bug-drafts
- [ ] 9. Итог в чат
```

---

## Шаг 0. Контекст harness

| Элемент | Путь |
|---------|------|
| Этот скилл | `.cursor/skills/run-failure-analysis/SKILL.md` |
| Таксономия | [`pattern-kinds.md`](pattern-kinds.md) |
| Библиотека | `pattern_library/classic/library.json` + README |
| Шаблон анализа | [`template_analysis_report.md`](template_analysis_report.md) |
| Heatmap | `.cursor/skills/playwright-heatmap/SKILL.md` |
| Баг-черновики | `.cursor/skills/bug-draft-from-failures/SKILL.md` |
| Classic template | `templates/bug_drafts_classic.md` |
| RU-check | `.cursor/skills/ru-artifact-check/SKILL.md` |
| HOW-TO | `docs/qa/HOW-TO-harness-run-failure-analysis.md` |

---

## Шаг 1. Извлечение падений

1. Предпочтительно: Playwright `results.json` (status `unexpected` / failed).
2. Дополнительно: ячейки heatmap fail / error; api-capture; стек в отчёте.
3. Таблица-инвентарь:

| id / title | слой | статус | краткий error | путь TC | путь AT |
|------------|------|--------|---------------|---------|---------|

Skip / `ожидается ручное прохождение` **не** классифицировать как баг продукта, пока пользователь не попросил.

---

## Шаг 2. Классификация причина → следствие

Для **каждого** падения (или группы с одним корнем) заполни:

| Поле | Смысл |
|------|--------|
| **cause** | Что сломалось / где корень (инфра, селектор, контракт API, данные, права, гонка…) |
| **effect** | Что видит прогон (assert fail, timeout, 500, пустой UI…) |
| **kind** | Из [`pattern-kinds.md`](pattern-kinds.md) |
| **theme_id** | Тема из того же справочника |
| **fingerprint** | Стабильный ключ: `kind|theme_id|нормализованный_сигнал` (без уникальных id прогона) |

Правила:

- Один симптом на разных кейсах с **одной** cause → **один** паттерн / один баг.
- Разные корни (селектор vs 500 API) → разные паттерны.
- Не путать flaky/infra с дефектом продукта без основания (помечай `env_infra` / `flaky_race`).

---

## Шаг 3–4. Библиотека паттернов

Файл: `pattern_library/classic/library.json`.

1. Сопоставь падение с записями по `fingerprint` или `match` (`kinds`, `theme_ids`, опционально `layers`, `signal_substrings`).
2. Если совпало — бери стабильный **`P00N`** и `name` / `cause` / `effect` из библиотеки (можно уточнить effect под прогон).
3. Если нет — добавь новую запись со следующим свободным `P00N` (не дублировать тот же fingerprint).
4. Сохрани библиотеку обратно в JSON (аккуратный diff; не перенумеровывай уже известные `P00N`).

Имя паттерна в отчётах: `P00N — <name>` (cause → effect кратко в name допустимо).

---

## Шаг 5. Отчёт анализа

Сохрани по шаблону:

`reports/анализ_прогонов/анализ_прогона_<label>_dd-mm-yyyy.md`

где `<label>` = `TASK-<N>` или `regress` / дата.

В отчёте: сводка fail, таблица паттернов P00N, затронутые кейсы, рекомендации (баги vs infra vs flaky).

**RU-check** отчёта.

---

## Шаг 7. Черновики багов (только classic)

1. Следуй `.cursor/skills/bug-draft-from-failures/SKILL.md`.
2. Оформляй по `templates/bug_drafts_classic.md`.
3. Выход: `reports/bug_drafts/bug-drafts-<label>_dd-mm-yyyy.md`.
4. **Один паттерн / один корень** → один BUG-блок; перечисли затронутые TC/AT.
5. В черновик обязательно перенеси:
   - **Паттерн:** `P00N — name`
   - **Причина → следствие:** cause / effect
6. **Без** раздела «Доказательная база» (это RAG/library-контур).
7. **RU-check** bug-drafts.

Не создавать баг на чистый `env_infra` / известный maintenance стенда, если пользователь не просил — вынеси в секцию «Инфра / не заводить» отчёта анализа.

---

## Шаг 9. Итог в чат

1. Fail: N; уникальных паттернов: M; новых P00N: K.
2. Топ паттернов (id + name).
3. Путь отчёта анализа; путь bug-drafts (или «багов нет / только infra»).
4. Что обновлено в `pattern_library/classic/library.json`.

---

## Чего не делать

- Писать баги в `bug_drafts_library_report` / с доказательной базой RAG.
- Классифицировать по ЖС / RAGAS / suite_guardrail без classic-эквивалента.
- Плодить баг на каждый кейс при одном корне.
- Менять id уже существующих `P00N` в библиотеке.
- Сдавать Markdown без RU-check.

---

## Связанные артефакты

| Тип | Путь |
|-----|------|
| Команда | `/run-failure-analysis` |
| Агент | `.cursor/agents/run-failure-analyst.md` |
| Правило | `.cursor/rules/run-failure-analysis.mdc` |
| Прогон задачи | `.cursor/skills/task-run/SKILL.md` |
