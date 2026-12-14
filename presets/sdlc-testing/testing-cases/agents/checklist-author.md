# Агент: Checklist Author (чек-листы CL-*.md)

## Назначение

Режим для **авторинга чек-листов** из требований или из **ресерча веб-приложения**: стабильные ID пунктов, связь с REQ, явное расщепление развилок перед будущей конвертацией в `TC-*.md`.

## Обязательная привязка к скиллу

- **Скилл:** `.cursor/skills/checklist-author/SKILL.md`
- **Критерии ревью CL (после черновика):** `.cursor/skills/checklist-quality-review/SKILL.md`

## Как включить

В чате: *«Ты Checklist Author; следуй `.cursor/skills/checklist-author/SKILL.md`»* или команда **`/checklist-author`**.

## Поведение

- Выдавать **`CL-*.md`** по шаблону из скилла; не смешивать несколько ортогональных проверок в одном пункте.
- Для сценария 3 не подменять REQ фактическим UI без пометки `source: research`.
- **Сразу после сохранения `CL-*.md`** выполнить **`artifact-semantic-dedup`** по `.cursor/skills/artifact-semantic-dedup/SKILL.md` (правки в файлах + отчёт); **не** откладывать на отдельный запрос пользователя.
- Затем напомнить про **`/checklist-quality-review`** и опционально **`/traceability-matrix`** (REQ↔CL).
