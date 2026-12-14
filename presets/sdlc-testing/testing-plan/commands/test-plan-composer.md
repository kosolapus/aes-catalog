# Тест-планы из существующих кейсов

Запусти роль **Test Plan Composer**: прочитай `.cursor/skills/test-plan-composer/SKILL.md`.

**Вход:** путь к папке с `TC-*.md`, список ID или вставленная таблица кейсов; **или** путь к **`CL-*.md`** (режим **плана из чек-листа** — см. раздел в скилле); при необходимости — OpenAPI/список методов API для сверки покрытия.

**Выход:**

1. Приоритизация и **smoke-plan** (самые приоритетные; по одному представителю на каждый метод API из кейсов + **login**, **logout**).
2. **regress-plan** (разные приоритет и слой, включая **e2e**).
3. **integration-plan** (кейсы с внешними вызовами после явной идентификации).
4. Предложения **дополнительных планов** (sanity, api-regress, e2e-journey, security, RC и др. — по скиллу).
5. **Ревью качества плана** (фаза 5 скилла): по `plan_profile` из `.cursor/skills/test-plan-quality-review/criteria-catalog.md` — отчёт сильные/слабые стороны + JSON; новые TC **не** создавать. Для smoke только API — профиль `smoke-auto-api`. Отдельно: `/test-plan-quality-review`.

- Агент: `.cursor/agents/test-plan-composer.md`
- Скилл: `.cursor/skills/test-plan-composer/SKILL.md`
- Ревью плана: `.cursor/skills/test-plan-quality-review/SKILL.md`
- Harness: `docs/qa/HOW-TO-harness-test-plan.md`
