# Библиотека паттернов ошибок (classic): причина → следствие

Файл: [`library.json`](library.json)

Стабильные идентификаторы `P001`, `P002`, … **переиспользуются** между анализами Playwright heatmap.
В отчётах: `P001 — <name>`.

## Как устроено

1. Скилл `run-failure-analysis` извлекает fail из heatmap / `results.json`.
2. Каждое падение классифицируется: **cause → effect**, `kind`, `theme_id`, `fingerprint` (см. `.cursor/skills/run-failure-analysis/pattern-kinds.md`).
3. Сопоставление с библиотекой по `fingerprint` или `match`.
4. Совпадение → стабильный `P00N`; иначе — новая запись со следующим свободным id.
5. Черновики багов — **только** `templates/bug_drafts_classic.md` (без доказательной базы RAG).

## Не путать с RAG

| Classic (этот каталог) | RAG / minust |
|------------------------|--------------|
| `pattern_library/classic/` | `pattern_library/library.json` + ЖС/сьюты |
| `bug_drafts_classic.md` | `bug_drafts_library_report.md` |
| Playwright AT fail | RAGAS / evaluation.md |

## Курируемые стартеры

| ID | Name |
|----|------|
| P001 | Стенд: HTTP 502/503/504 → массовый fail |
| P002 | Сессия/логин: 401/403 |
| P003 | Хрупкий UI-селектор → Timeout |
| P004 | Assert / ОР ↔ факт |
| P005 | Контракт API |

## Правка вручную

Можно править `name` / `cause` / `effect` / `match`.  
`id` уже заведённых в трекер записей **не** менять.
