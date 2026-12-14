# Анализ прогона: heatmap → паттерны → classic bugs

Запусти роль **Run Failure Analyst**: прочитай `.cursor/skills/run-failure-analysis/SKILL.md` и выполни анализ **целиком**.

**Вход (обязательно):** путь к heatmap и/или `results.json` (+ стенд; желательно `TASK-<N>`).

**Выход:**

| Артефакт | Куда |
|----------|------|
| Отчёт анализа | `reports/анализ_прогонов/анализ_прогона_<label>_dd-mm-yyyy.md` |
| Библиотека | обновление `pattern_library/classic/library.json` при новых P00N |
| Bug-drafts | `reports/bug_drafts/bug-drafts-<label>_dd-mm-yyyy.md` по **classic** шаблону |

**Обязательно:**

- классификация **причина → следствие**;
- стабильные id `P00N`;
- баги только через `bug-draft-from-failures` + `templates/bug_drafts_classic.md` (**без** доказательной базы RAG);
- RU-check Markdown-артефактов.

- Скилл: `.cursor/skills/run-failure-analysis/SKILL.md`
- Агент: `.cursor/agents/run-failure-analyst.md`
- HOW-TO: `docs/qa/HOW-TO-harness-run-failure-analysis.md`
