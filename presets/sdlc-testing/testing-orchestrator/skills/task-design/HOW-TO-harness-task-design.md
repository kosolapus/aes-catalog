# How to: harness «task-design» (проектирование задачи)

Classic-пайплайн: **ревью требований → TC → ревью/правки → матрица → [согласие] → AT → ревью/правки AT**.

## Команда

`/task-design` → `.cursor/commands/task-design.md` → скилл `.cursor/skills/task-design/SKILL.md`.

## Вход

- путь к требованиям;
- `TASK-<N>`;
- опционально slug фичи.

## Gates

| Gate | Правило |
|------|---------|
| RU-check | После каждого Markdown-артефакта (`ru-artifact-check`) |
| Fail ревью REQ | Спросить, продолжать ли TC на допущениях |
| Согласие на AT | Стоп после шага 7; AT только после явного «да» |
| После согласия | Шаги 8→11 подряд |

## Пути

См. таблицу в скилле: `reports/…`, `TC-TASK/TC-TASK-<N>/`, `AT-TASK/AT-TASK-<N>/`.

## Связь с прогоном

После готовности AT — отдельно `/task-run` (не продолжать design как прогон).

## Опционально: тест-сьюты

После стабильных TC (и обычно после матрицы) — отдельно **`/test-suite-composer`**: план группировки по цели проверки; папки `TS-TASK/` только после подтверждения. Ревью: **`/test-suite-quality-review`**. См. [HOW-TO-harness-test-suite.md](./HOW-TO-harness-test-suite.md). Не входит в обязательный чеклист `/task-design`.
