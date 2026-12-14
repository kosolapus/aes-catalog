---
name: task-run
description: >-
  Classic task run pipeline: mark manuals as expected manual, run AT-TASK on stand,
  build heatmap-TASK-N-dd-mm-yyyy.html, classic bug drafts on fail. Use for /task-run,
  прогон TASK-xxx, запуск автотестов задачи, heatmap задачи (classic).
---

# Прогон по задаче (classic)

## Назначение

По **`TASK-<N>`** выполнить прогон покрытия: отделить ручные кейсы, прогнать AT на стенде, построить heatmap, при падениях — классические черновики багов.

**Не путать** с пайплайном проектирования (`task-design`: ревью → TC → матрица → AT?).

---

## Вход

| Параметр | Обязательность | Пример |
|----------|----------------|--------|
| Номер задачи | да | `TASK-94` → `<N>` = `94` |
| Стенд UI / baseURL | да (спросить, если нет в `.env` / конфиге проекта) | `https://app.example.com` |
| Только plan | опционально | без запуска браузера |

Если `TASK-<N>` не задан — **спросить** и не стартовать. Дефолтный chat-assistant стенд **не** подставлять.

---

## Жёсткие пути

| # | Артефакт | Путь |
|---|----------|------|
| 1 | TC | `TC-TASK/TC-TASK-<N>/{layer}/TC-TASK-<N>-*.md` |
| 2 | AT | `AT-TASK/AT-TASK-<N>/{layer}/AT-TASK-<N>-*.spec.ts` |
| 3 | Ревью AT (покрытие) | `reports/ревью/ревью_автотестов/ревью_автотестов_TASK-<N>_*.md` |
| 4 | План прогона | `reports/прогоны/план_прогона_TASK-<N>_dd-mm-yyyy.md` |
| 5 | Playwright results | `AT-TASK/AT-TASK-<N>/test-results/results.json` |
| 6 | Heatmap | `heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html` |
| 7 | Баг-черновики (AT) | `reports/bug_drafts/bug-drafts-TASK-<N>_dd-mm-yyyy.md` |

Дата в именах: **локальная** `dd-mm-yyyy` дня прогона.

---

## Правило: ручное прохождение (обязательно)

Кейс **не автоматизирован**, если выполняется **любое**:

1. в ревью автотестов в таблице покрытия статус **нет** / нет парного AT;
2. есть файл в `TC-TASK/TC-TASK-<N>/`, но **нет** парного `AT-TASK/AT-TASK-<N>-NNN-*.spec.ts`.

Для **каждого** такого кейса в плане и в итоговом отчёте вывести id и **жирным**:

**ожидается ручное прохождение**

Не запускать их как Playwright. Причину указать рядом одной фразой.

---

## Правило: шаблоны баг-репортов

| Источник падений | Шаблон | Доказательная база |
|------------------|--------|--------------------|
| `AT-TASK/` (этот прогон) | `templates/bug_drafts_classic.md` + скилл `bug-draft-from-failures` | **нет** |

Не подмешивать library/nightly-шаблоны в classic task-run.

---

## Чеклист

```
TASK-<N> run:
- [ ] 0. Вход: TASK-<N>, стенд
- [ ] 1. Инвентаризация TC / AT / ревью AT → план → RU-check плана
- [ ] 2. Список ручных: id + **ожидается ручное прохождение**
- [ ] 3. Запуск AT на стенде (только покрытые)
- [ ] 4. Heatmap → heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html
- [ ] 5. При fail: bug drafts (classic) → RU-check
- [ ] 6. Краткий итог в чат
```

**RU-check** после плана и bug-drafts: `.cursor/skills/ru-artifact-check/SKILL.md`. Heatmap HTML и `results.json` — вне gate.

---

## Шаг 0. Контекст

| Элемент | Роль |
|---------|------|
| Этот скилл | оркестрация |
| `bug-draft-from-failures` | классические баги AT |
| `playwright-heatmap` | построение матрицы прогона |
| `AT-TASK/AT-TASK-<N>/playwright.config.ts` | конфиг прогона (если есть) |
| Ревью AT | **источник истины** по покрытию |
| HOW-TO | `docs/qa/HOW-TO-harness-task-run.md` |
| Шаблон плана | [`template_run_plan.md`](template_run_plan.md) |

Опционально: `scripts/task_run.py` (plan / run / heatmap), если проект добавил скрипт. Иначе — шаги агента ниже.

---

## Шаг 1. План покрытия

1. Собери все `TC-TASK-<N>-NNN` из `TC-TASK/TC-TASK-<N>/`.
2. Собери все `AT-TASK-<N>-NNN` из `AT-TASK/AT-TASK-<N>/`.
3. Парси ревью AT (если есть): строки со статусом **нет** → ручные.
4. Пиши `reports/прогоны/план_прогона_TASK-<N>_dd-mm-yyyy.md` по шаблону.
5. **RU-check** плана.
6. В чат продублируй ручные id с жирным **ожидается ручное прохождение**.

Если есть скрипт:

```bash
python scripts/task_run.py plan --task <N>
```

---

## Шаг 2. Запуск AT

Только кейсы с AT (и «есть» в ревью, если ревью есть):

```bash
# пример; уточни конфиг проекта
npx playwright test -c AT-TASK/AT-TASK-<N>/playwright.config.ts
```

или:

```bash
python scripts/task_run.py run --task <N>
```

Нужны: Node + `@playwright/test`, `BASE_URL` / storageState по проекту. Reporter: json → `AT-TASK/AT-TASK-<N>/test-results/results.json`.

---

## Шаг 3. Heatmap

Следуй `.cursor/skills/playwright-heatmap/SKILL.md` (или `python scripts/task_run.py heatmap --task <N>`).

Выход **строго**: `heatmaps/heatmap-TASK-<N>-dd-mm-yyyy.html`.

В матрице:

- авто: pass / fail / skip / not-run по `results.json`;
- ручные: отдельный статус / подпись **ожидается ручное прохождение**.

Имя не смешивать с другими прогонами проекта.

---

## Шаг 4. Анализ падений и баг-черновики

При fail по AT:

1. Предпочтительно: `/run-failure-analysis` — heatmap/`results.json` → **причина→следствие** → `pattern_library/classic` → classic bug-drafts.
2. Либо сразу `bug-draft-from-failures` + `templates/bug_drafts_classic.md`, если разбор паттернов не нужен.
3. Выход: `reports/bug_drafts/bug-drafts-TASK-<N>_dd-mm-yyyy.md`.
4. **Без** раздела «Доказательная база» (classic / не RAG).
5. **RU-check** Markdown (bug-drafts и отчёт анализа).

---

## Шаг 5. Итог в чат

1. **TC:** Y; **AT запущено:** X; **ручные:** Z.
2. Ручные id — каждый с **ожидается ручное прохождение** (+ причина).
3. Результат авто: pass / fail / skip.
4. Путь heatmap.
5. Путь bug-drafts или «падений нет».

---

## Чего не делать

- Прогонять как авто TC без AT / со статусом «нет» в ревью AT.
- Путать с генерацией TC/AT (`task-design`).
- Подставлять library/nightly bug-шаблон для AT-TASK.
- Стартовать без стенда / `TASK-<N>`.

---

## Связанные артефакты

| Тип | Путь |
|-----|------|
| Команда | `.cursor/commands/task-run.md` → `/task-run` |
| Агент | `.cursor/agents/task-run-worker.md` |
| HOW-TO | `docs/qa/HOW-TO-harness-task-run.md` |
| Шаблон плана | `template_run_plan.md` |
| Classic bugs | `templates/bug_drafts_classic.md` + `bug-draft-from-failures` |
| Анализ fail | `.cursor/skills/run-failure-analysis/SKILL.md` → `/run-failure-analysis` |
| RU-check | `.cursor/skills/ru-artifact-check/SKILL.md` |
| Проектирование | `.cursor/skills/task-design/SKILL.md` → `/task-design` |
