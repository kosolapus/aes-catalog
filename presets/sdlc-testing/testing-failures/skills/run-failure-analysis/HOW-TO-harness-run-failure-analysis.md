# How to: harness «run-failure-analysis»

Classic-контур после прогона AT / heatmap:

**heatmap / results → классификатор причина→следствие → pattern library (P00N) → classic bug-drafts**.

## Команда

`/run-failure-analysis` → `.cursor/skills/run-failure-analysis/SKILL.md`.

Типичный порядок с задачей:

1. `/task-run` (plan → run AT → heatmap)
2. `/run-failure-analysis`
3. перенос BUG из `reports/bug_drafts/…` в трекер

## Входы

- `heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html` и/или `**/test-results/results.json`
- стенд, метка прогона

## Артефакты

| Что | Куда |
|-----|------|
| Отчёт | `reports/анализ_прогонов/анализ_прогона_<label>_dd-mm-yyyy.md` |
| Библиотека | `pattern_library/classic/library.json` |
| Баги | `reports/bug_drafts/bug-drafts-<label>_dd-mm-yyyy.md` |

## Важно

- Шаблон багов: **classic** (`templates/bug_drafts_classic.md`), не RAG library.
- Таксономия kinds: `.cursor/skills/run-failure-analysis/pattern-kinds.md`.
- Один корень ошибки → один паттерн / один баг (список кейсов внутри).
