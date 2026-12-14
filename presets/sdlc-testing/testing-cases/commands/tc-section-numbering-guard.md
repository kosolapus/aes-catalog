# Проверка нумерации в секциях TC

Прочитай и выполни `.cursor/skills/tc-section-numbering-guard/SKILL.md`.

**Вход:** пути к изменённым `TC-*.md`; при возможности — кратко, какие секции правились.

**Действия:** нумерация в секциях → **парность шаг↔ОР** (N шагов = N ОР, номера 1…N) → каскадное выравнивание после удаления строк (в т.ч. HTTP 200) → блок «Проверка нумерации и парности шаг↔ОР».

**Когда:** после генерации TC, после `artifact-semantic-dedup`, `/tc-case-fix-from-review`, правок тестировщика; до normalize/quality-review.

- Парность: `.cursor/skills/testcase-generation/tc-steps-or-pairing.md`

- Справочник: `.cursor/skills/testcase-generation/tc-section-numbering.md`
- Агент: `.cursor/agents/tc-section-numbering-guard.md`
