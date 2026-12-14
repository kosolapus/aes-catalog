# Ревью качества тест-плана (Ф/НФ по профилю набора)

Запусти роль **Test Plan Quality Reviewer**: прочитай `.cursor/skills/test-plan-quality-review/SKILL.md` и для выбранного профиля — `.cursor/skills/test-plan-quality-review/criteria-catalog.md`.

**Вход:** состав плана (таблица ID + обоснования), `plan_profile` из `criteria-catalog.md` (`smoke-auto-api`, `regression-auto`, `uat-e2e-manual`, `integration-manual-partial`, `release-candidate-auto-manual`, `business-function-auto-manual`, `performance-auto`, `compatibility-cross-browser-auto`, `hotfix-manual`), путь к кейсам; опционально CI, конфиги, документы окружения, ПСИ, матрицы браузеров — по требованиям НФ выбранного профиля.

**Выход:** отчёт (сильные стороны, слабые + `root_cause`, соответствие цели набора, **вердикт**). **Новые тест-кейсы не создавать** — только оценка.

**Связка:** после `/test-plan-composer` или ручной сборки плана — этот шаг **всегда**, если не оговорено иное.

- Скилл: `.cursor/skills/test-plan-quality-review/SKILL.md`
- Агент: `.cursor/agents/test-plan-quality-reviewer.md`
