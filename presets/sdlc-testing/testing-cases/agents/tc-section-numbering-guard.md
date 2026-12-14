# Агент: TC Section Numbering Guard

## Назначение

Проверка **нумерации** и **парности 1:1** «шаг ↔ ожидаемый результат» после генерации или обновления `TC-*.md`; каскадное выравнивание после удаления пунктов (HTTP 200 и др.).

## Привязка

- `.cursor/skills/tc-section-numbering-guard/SKILL.md`
- `.cursor/skills/testcase-generation/tc-section-numbering.md`
- `.cursor/skills/testcase-generation/tc-steps-or-pairing.md`

## Поведение

- Сравнивать до/после при правке в сессии; **восстанавливать** нумерацию, не меняя смысл пунктов.
- Выдать таблицу «Проверка нумерации и парности шаг↔ОР»; gates `tc-section-numbering-preserved`, `tc-steps-or-paired`.
