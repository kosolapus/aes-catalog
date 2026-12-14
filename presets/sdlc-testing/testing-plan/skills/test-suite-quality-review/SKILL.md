---
name: test-suite-quality-review
description: >-
  Reviews QA test-suite plans (and optional TS-* folders) against functional and
  non-functional criteria: one verification goal, membership, residual, real TC
  ids, no smoke/regress substitution, copy-vs-canon, folder confirmation gate.
  Use after test-suite-composer, for ревью тест-сьюта, quality gate сьютов,
  TS-TASK. Does not create new TC or TS-* folders.
---

# Ревью качества тест-сьютов (Ф/НФ)

## Роль

Ты **ревьюер тест-сьютов**, не автор группировки и не автор кейсов. На входе: **план сьютов** (MD-таблица: название сьюта, номера и названия TC), путь к канону `TC-*.md`, опционально папки `TS-*`. На выходе: **отчёт** — сильные стороны, слабые с `root_cause`, вердикт.

**Запрещено:** создавать новые `TC-*.md`; создавать или наполнять `TS-*`; перемещать/удалять оригиналы. Gap — только фиксация и тип причины, без черновика нового кейса.

Перед работой прочитай [`criteria-catalog.md`](criteria-catalog.md). Шаблон отчёта: [`template_test_suite_review_report.md`](template_test_suite_review_report.md).

---

## Когда запускать

- **Всегда** после `/test-suite-composer` (план записан), если пользователь не отменил gate («только состав без ревью»).
- Отдельным запросом: готовый план в `reports/тест-сьюты/` и/или папки `TS-TASK/`.
- После создания папок по подтверждению — повтор с профилем `suite-with-folders` (дельта в том же файле отчёта).

Не путать с `/test-plan-quality-review` (волны прогона) и `/tc-quality-review` (качество отдельного TC).

---

## Порядок работы

1. Зафиксируй **`suite_review_profile`** (каталог). Нет папок `TS-*` → `suite-plan-only`; папки есть → `suite-with-folders`; явный полный gate → `suite-full`.
2. Контур этого репозитория — **classic**. Обязателен **F-CL1**. Критерии F-RAG — n/a (см. rag-testing-core).
3. Собери инвентарь канона `TC-*.md` (id, name, layer) — без него **F4/F6** не закрыть.
4. Для **каждого сьюта** в плане пройди обязательные Ф профиля. Для **остатка и пересечений** — F4, F5, F8, F9 на уровне всего плана.
5. Пройди обязательные НФ. `n/a` по профилю помечай явно, не как gap.
6. Сохрани отчёт → **RU-check**.

Путь отчёта:

| Контур | Файл |
|--------|------|
| classic | `reports/ревью/ревью_тест-сьютов/ревью_сьютов_TASK-<N>_<slug>.md` |
| без задачи | `reports/ревью/ревью_тест-сьютов/ревью_сьютов_<scope>_<slug>.md` |

---

## Формат отчёта (обязательный)

По шаблону. Кратко.

### 1. Резюме

- `suite_review_profile`, контур, число сьютов, число TC в сьютах, число остаточных.
- Одна фраза: цель группировки **соблюдена / частично / не соблюдена**.
- **Вердикт:** `pass` | `partial` | `fail`.

### 2. Сильные стороны

Критерий (id + название) → чем подтверждено (сьюты, ID TC, фрагмент плана).

### 3. Слабые стороны и причины

| Критерий (id) | Сьют или план | Статус (ok / partial / gap / n/a) | Слабая сторона | root_cause |

`root_cause` — из каталога (`invented_id`, `goal_mixed`, `substituted_test_plan`, `canon_moved`, …).

### 4. Соответствие цели сьютов

2–5 предложений: это группировка по **цели проверки**, а не план прогона и не runtime-harness.

### 5. Вердикт

- **pass** — нет `gap` по обязательным Ф; нет блокирующих НФ из каталога.
- **partial** — есть `partial` или закрываемые НФ; нет блокирующего `gap`.
- **fail** — `gap` по **F1, F6, F11** и/или по **NF2, NF6** (папки без подтверждения), **NF9**.

---

## Связь с composer

`test-suite-composer` собирает план (и по подтверждению — папки). Этот скилл — **следующий шаг** quality gate. Новые сьюты в ревью не выделяй: только оценка заявленного состава.

Если пользователь просит «исправить сьют по ревью» — это уже composer (правка плана), не этот скилл.

---

## Связанные артефакты

| Тип | Путь |
|-----|------|
| Каталог | `.cursor/skills/test-suite-quality-review/criteria-catalog.md` |
| Команда | `.cursor/commands/test-suite-quality-review.md` → `/test-suite-quality-review` |
| Агент | `.cursor/agents/test-suite-quality-reviewer.md` |
| Composer | `.cursor/skills/test-suite-composer/SKILL.md` |
| HOW-TO | `docs/qa/HOW-TO-harness-test-suite.md` |
| RU-check | `.cursor/skills/ru-artifact-check/SKILL.md` |
