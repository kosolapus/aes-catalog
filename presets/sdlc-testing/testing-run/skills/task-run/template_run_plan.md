# Шаблон: план прогона TASK

Сохрани как `reports/прогоны/план_прогона_TASK-<N>_dd-mm-yyyy.md`.

```markdown
# План прогона: TASK-<N> — <название фичи>

| Параметр | Значение |
| -------- | -------- |
| Задача | TASK-<N> |
| Дата | dd.mm.yyyy |
| Стенд | <URL стенда проекта> |
| TC | `TC-TASK/TC-TASK-<N>/` |
| AT | `AT-TASK/AT-TASK-<N>/` |
| Ревью AT | `reports/ревью/ревью_автотестов/ревью_автотестов_TASK-<N>_…` |

## Сводка

| Метрика | Значение |
| ------- | -------- |
| TC всего | Y |
| К запуску AT | X |
| Ручное прохождение | Z |

## Автоматизированные (к запуску)

| TC | AT | Слой |
| -- | -- | ---- |
| TC-TASK-<N>-001 | AT-TASK-<N>-001-… | ui |

## Ручные

| TC | Причина | Статус |
| -- | ------- | ------ |
| TC-TASK-<N>-009 | quarantine; нет в ревью AT | **ожидается ручное прохождение** |

## Артефакты после прогона

- Heatmap: `heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html`
- Bug drafts (если fail): `reports/bug_drafts/bug-drafts-TASK-<N>_dd-mm-yyyy.md` ← classic template
```
