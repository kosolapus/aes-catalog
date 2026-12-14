# How to: harness «task-run» (прогон задачи)

Classic-пайплайн: **plan → manuals → run AT → heatmap-TASK-N → classic bug-drafts**.

## Команда

`/task-run` → `.cursor/commands/task-run.md` → скилл `.cursor/skills/task-run/SKILL.md`.

## Вход

- `TASK-<N>`;
- URL стенда (из проекта / спросить).

## Обязательные правила

1. TC без AT / «нет» в ревью AT → **ожидается ручное прохождение** (жирным), не гонять в Playwright.
2. Heatmap: `heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html`.
3. Баги AT → classic template + `bug-draft-from-failures` (без доказательной базы).
4. RU-check после плана и bug-drafts; heatmap/`results.json` — вне gate.

## Не смешивать

- с `/task-design` (генерация TC/AT);
- с RAG smoke/nightly (это другой репозиторий / другой контур).
