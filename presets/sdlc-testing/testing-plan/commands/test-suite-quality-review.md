# Ревью качества тест-сьютов (Ф/НФ)

Запусти роль **Test Suite Quality Reviewer**: прочитай `.cursor/skills/test-suite-quality-review/SKILL.md` и `.cursor/skills/test-suite-quality-review/criteria-catalog.md`.

**Вход:** план сьютов (`reports/тест-сьюты/план_сьютов_*.md` или таблица в чате), путь к канону `TC-*.md`; опционально папки `TS-TASK/`; опционально `suite_review_profile` (`suite-plan-only` | `suite-with-folders` | `suite-full`).

**Выход:** отчёт в `reports/ревью/ревью_тест-сьютов/` (сильные/слабые стороны, `root_cause`, **вердикт**). Новые TC и папки `TS-*` **не** создавать.

**Связка:** после `/test-suite-composer` — этот шаг **всегда**, если пользователь не попросил только состав. После создания папок — повтор с `suite-with-folders`.

- Скилл: `.cursor/skills/test-suite-quality-review/SKILL.md`
- Каталог: `.cursor/skills/test-suite-quality-review/criteria-catalog.md`
- Агент: `.cursor/agents/test-suite-quality-reviewer.md`
- HOW-TO: `docs/qa/HOW-TO-harness-test-suite.md`
