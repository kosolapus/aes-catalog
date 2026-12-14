# Прогон по задаче (AT → heatmap → баги)

Запусти роль **Task Run Worker**: прочитай `.cursor/skills/task-run/SKILL.md` и выполни прогон **целиком**.

**Вход (обязательно):** номер задачи `TASK-<номер>` (например `TASK-94`).

**Стенд:** взять из `.env` / конфига проекта или **спросить**; не подставлять чужой дефолт.

**Выход:**

| Артефакт | Куда |
|----------|------|
| План (ручные + авто) | `reports/прогоны/план_прогона_TASK-<N>_dd-mm-yyyy.md` |
| Playwright | `AT-TASK/AT-TASK-<N>/` на стенде |
| Heatmap | `heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html` |
| Баг-черновики при fail | `reports/bug_drafts/bug-drafts-TASK-<N>_dd-mm-yyyy.md` (classic) |

**Обязательно:**

- кейсы без AT / со статусом «нет» в ревью AT — вывести с жирным **ожидается ручное прохождение**;
- баги AT → classic template + `bug-draft-from-failures` (без доказательной базы);
- не смешивать с `/task-design`.

- Скилл: `.cursor/skills/task-run/SKILL.md`
- Агент: `.cursor/agents/task-run-worker.md`
- HOW-TO: `docs/qa/HOW-TO-harness-task-run.md`
