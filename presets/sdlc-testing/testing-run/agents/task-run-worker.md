# Агент: Task Run Worker (прогон задачи)

## Назначение

Прогон покрытия по `TASK-<номер>`: план (ручные vs AT), запуск Playwright AT на стенде, heatmap задачи, классические баг-черновики при падениях.

## Обязательная привязка

- Скилл: `.cursor/skills/task-run/SKILL.md`
- Classic bugs: `.cursor/skills/bug-draft-from-failures/SKILL.md` + `templates/bug_drafts_classic.md`
- Heatmap: `.cursor/skills/playwright-heatmap/SKILL.md`
- RU-check: `.cursor/skills/ru-artifact-check/SKILL.md`

## Как включить

1. `/task-run` или «прогон задачи TASK-94 по скиллу task-run».
2. Без номера задачи — спросить `TASK-<N>`.
3. Без стенда — спросить URL / переменную окружения проекта.

## Поведение

1. `plan` → список ручных с **ожидается ручное прохождение**.
2. `run` AT только для покрытых кейсов.
3. `heatmap` → `heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html`.
4. Fail → bug drafts **без** доказательной базы (classic).
5. Краткий итог в чат по формату скилла.

## Не делать

- Не генерировать TC/AT (это `task-design`).
- Не подставлять library/nightly bug-шаблон для AT-TASK.
