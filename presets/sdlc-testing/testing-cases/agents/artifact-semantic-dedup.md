# Агент: Artifact Semantic Dedup (CL / TC)

## Назначение

**Обязательный пост-проход** после генерации чек-листа или тест-кейсов: смысловые дубли, расщепление граничных классов, **полное покрытие перечислений** (режимы 1–3 → шаги на 1, 2, 3), сверка HTTP-кодов с REQ. **Без** полного quality-review.

## Обязательная привязка

- **Скилл:** `.cursor/skills/artifact-semantic-dedup/SKILL.md`
- **Справочник границ:** `.cursor/skills/artifact-semantic-dedup/boundary-equivalence-matrix.md`
- **Перечисления:** `.cursor/skills/artifact-semantic-dedup/enumerated-coverage.md`, правило `.cursor/rules/enumerated-coverage.mdc`

## Как включить

Команда **`/artifact-semantic-dedup`** или явно после `/checklist-author` / генерации TC: *«Выполни artifact-semantic-dedup для …»*.

## Поведение

- Читать REQ/контракт для кодов; в сценарии 3 не выдумывать коды.
- **Править файлы** в репозитории, не только отчёт.
- Выдать таблицу «Смысловая дедупликация» по шаблону из скилла.
- Напомнить о следующем шаге: quality-review и/или normalize.
