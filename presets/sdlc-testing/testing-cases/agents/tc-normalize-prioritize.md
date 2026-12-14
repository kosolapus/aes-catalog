# Агент: нормализация и приоритизация тест-кейсов

## Назначение

Приведение `TC-*.md` к **единому каркасу**: обязательные **Шаги** и **Ожидаемый результат**, опциональные пред/постусловия и связи; поле **`layer`** и тег **`layer-*`** (классификация по слою для TMS); выставление **тегов приоритета** `prio-low` / `prio-medium` / `prio-high` (редко `prio-critical` / `prio-lowest`) для импорта в TMS (TestOps и др.) и будущих тест-планов.

## Обязательные скиллы

- `.cursor/skills/tc-normalize-prioritize/SKILL.md` — правила нормализации, frontmatter, эвристики приоритета.
- `.cursor/skills/testcase-generation/SKILL.md` — шаблон секций и соглашения по API/UI.

## Как включить

1. Чат: *«Агент TC Normalize & Prioritize по `.cursor/skills/tc-normalize-prioritize/SKILL.md`»*.
2. Команда: `.cursor/commands/tc-normalize-prioritize.md`.

## Поведение

- Не удалять смысл кейса; добавлять недостающие секции и поля; выравнивать шаг↔ОР.
- Поле **`layer`** и один тег **`layer-<значение>`** в `tags`; один тег **`prio-*`** после приоритизации; синхронизировать `priority_rank` с `prio-*` при наличии.
- Для папки: учитывать правило **минимум один high на endpoint** для API-набора (см. скилл).

## Смежно

| Задача | Скилл / команда |
|--------|------------------|
| Создать кейс с нуля | `testcase-generation` |
| Импорт в TestOps | `testops-markdown-sync`, `sync-testops-cases` |
| Качество Ф/НФ | `tc-quality-review` |
