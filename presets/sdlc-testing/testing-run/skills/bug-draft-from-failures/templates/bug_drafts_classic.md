# Шаблон: классический баг-черновик (после анализа прогона)

Использовать для падений **AT-TASK** / UI-API regress после `/run-failure-analysis` или `/task-run`.  
Скилл текста: `.cursor/skills/bug-draft-from-failures/SKILL.md`.  
Классификация: `.cursor/skills/run-failure-analysis/SKILL.md`.

**Без** раздела «Доказательная база» (RAG/library).  
Файл: `reports/bug_drafts/bug-drafts-<label>_dd-mm-yyyy.md`.

```markdown
# Баг-черновики: <label> — прогон dd-mm-yyyy

| Параметр | Значение |
| -------- | -------- |
| Задача / метка | TASK-<N> / regress |
| Heatmap / results | пути |
| Стенд | URL |
| Обнаружено | авто (Playwright) |
| Отчёт анализа | `reports/анализ_прогонов/…` |

---

## BUG-01: <краткий title>

| Поле | Значение |
| ---- | -------- |
| Паттерн | **P00N — <name>** |
| Причина | <cause> |
| Следствие | <effect> |
| kind / theme | … / … |
| Приоритет | High / Medium / Low |
| Окружение | <стенд> |
| Время | … |
| Тип | авто (AT-TASK) / ручное |

### Шаги воспроизведения

1. …
2. …

### Ожидаемый результат

…

### Фактический результат

…

### Рекомендации / повторная проверка

…

### Связь

- Паттерн: `P00N`
- TC: `TC-TASK-<N>-NNN-…` (список, если группа)
- AT: `AT-TASK-<N>-NNN-….spec.ts`
```
