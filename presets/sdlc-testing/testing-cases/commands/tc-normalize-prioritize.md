# Команда: нормализация и приоритизация тест-кейсов

Включи роль агента **TC Normalize & Prioritize** и следуй скиллу:

`.cursor/skills/tc-normalize-prioritize/SKILL.md`

Каркас и обязательные секции согласуй с:

`.cursor/skills/testcase-generation/SKILL.md`

**Вход:** путь к файлу или папке с `TC-*.md`; при необходимости — «только нормализация» или «только приоритеты».

**Выход:** обновлённые файлы + отчёт (секции, `layer` + `layer-*`, `prio-*`, бонус 1 шаг — 1 ОР).

Если менялось **тело** Предусловий / Шагов / ОР / Постусловий — после нормализации **`/tc-section-numbering-guard`**.

- Агент: `.cursor/agents/tc-normalize-prioritize.md`
