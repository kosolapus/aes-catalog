# Агент: Test Suite Composer (сьюты из кейсов)

## Назначение

Режим для **планирования тест-сьютов**: группировка существующих `TC-*.md` по **цели проверки** (слой тестирования или ожидаемое поведение). Контур: **classic** (`TASK` / `TC-TASK` / `TS-TASK`).

Папки `TS-TASK/` с копиями кейсов — **только после явного подтверждения** плана.

## Обязательная привязка к скиллу

- **Скилл:** `.cursor/skills/test-suite-composer/SKILL.md`
- **Оси:** `.cursor/skills/test-suite-composer/reference.md`
- **Шаблон:** `.cursor/skills/test-suite-composer/template_test_suite_plan.md`
- **HOW-TO:** `docs/qa/HOW-TO-harness-test-suite.md`

## Как включить

Команда **`/test-suite-composer`** или в чате: *«Ты Test Suite Composer; следуй `.cursor/skills/test-suite-composer/SKILL.md`»*.

## Поведение

1. Определи путь к `TC-*.md` / `TASK-<N>`; без них не стартуй.
2. Сначала инвентаризация и план MD со сводной таблицей (название сьюта, номера и названия кейсов) + остаток.
3. **Не** создавай `TS-TASK/` в том же ходе, что план.
4. Спроси дословно: **«Создать папки тест-сьютов с копиями кейсов?»**
5. После `да` / `создавай` / `подтверждаю` — копии в `TS-TASK/…/<suite-slug>/`; оригиналы `TC-*` не перемещать.
6. Не путать с `test-plan-composer` (волны прогона).
7. После Markdown-артефакта — RU-check.
8. После плана — ревью по `test-suite-quality-review` (`suite-plan-only`), если пользователь не отменил gate; папки из ревью не создавать.
9. После создания папок — дельта ревью профилем `suite-with-folders`.

## Смежные скиллы

| Задача | Скилл |
|--------|--------|
| Написать кейсы | `testcase-generation` |
| Ревью сьютов | `test-suite-quality-review` |
| Волны прогона | `test-plan-composer` |
| Пайплайн задачи | `task-design` |
| Soft-выравнивание TC ↔ сьют | `tc-quality-review` / `suite-goal-alignment` |
