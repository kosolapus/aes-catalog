# Тест-сьюты из существующих кейсов

Запусти роль **Test Suite Composer**: прочитай `.cursor/skills/test-suite-composer/SKILL.md` (оси — `reference.md`, шаблон — `template_test_suite_plan.md`).

**Вход:** путь к папке с `TC-*.md` и/или задача `TASK-<N>`. Опционально — желаемые оси (слой и/или поведение).

**Выход (планирование):**

1. Markdown-план в `reports/тест-сьюты/` со **сводной таблицей**: название сьюта, номера и названия тест-кейсов.
2. Секция остаточных кейсов (не каждый кейс обязан войти в сьют).
3. Вопрос **дословно**: `Создать папки тест-сьютов с копиями кейсов?`
4. **Ревью качества** (если не отменено): `/test-suite-quality-review`, профиль `suite-plan-only` — до вопроса про папки; после папок — `suite-with-folders`.

**Папки** `TS-TASK/TS-TASK-<N>/<suite-slug>/` — **только после** явного подтверждения в этом диалоге. Оригиналы в `TC-TASK/` не перемещать.

Не путать с `/test-plan-composer` (smoke/regress/integration).

- Скилл: `.cursor/skills/test-suite-composer/SKILL.md`
- Агент: `.cursor/agents/test-suite-composer.md`
- Ревью: `.cursor/skills/test-suite-quality-review/SKILL.md` → `/test-suite-quality-review`
- HOW-TO: `docs/qa/HOW-TO-harness-test-suite.md`
- Правила папок: `.cursor/rules/ts-task-folder-naming.mdc`
