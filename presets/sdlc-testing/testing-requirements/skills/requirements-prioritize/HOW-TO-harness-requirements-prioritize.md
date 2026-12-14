# How to: Harness для артефакта «требования», действие «приоритизация»

Документ описывает **приоритизацию требований**: построение или оценку **процесса и артефактов** ранжирования (цель, метод, данные, роли, зависимости, выходной беклог/матрица). Критерии качества — **функциональные (Ф)**, **нефункциональные (НФ)** и **формальные** по отношению к **задаче приоритизации** и её результату.

Это **не** замена [ревью требований](./HOW-TO-harness-requirements-review.md): ревью проверяет полноту и тестируемость **формулировок**; приоритизация — **порядок и политика** относительно целей релиза/ценности.

Четвёрка harness (как для ревью):

- **requirements-prioritize (skill)** — `.cursor/skills/requirements-prioritize/SKILL.md`
- **requirements-prioritizer.md (agent)** — `.cursor/agents/requirements-prioritizer.md`
- **requirements-prioritize.md (command)** — `.cursor/commands/requirements-prioritize.md`
- **docs/qa/HOW-TO-harness-requirements-prioritize.md** — этот файл

---

## 1) Назначение

- **Практическая сессия:** упорядочить переданный список REQ с обоснованием и учётом зависимостей.
- **Аудит зрелости:** проверить, что описанный в команде процесс приоритизации удовлетворяет Ф/НФ/FORM из каталога.

---

## 2) Слои предметной области

| Код | Кратко |
|-----|--------|
| **L-GOAL** | Зачем ранжируем, связь с релизом и риском |
| **L-METHOD** | Метод, веса, шкала |
| **L-DATA** | Источники и поля входных данных |
| **L-GOV** | RACI, частота пересмотра, эскалации |
| **L-OUT** | Формат беклога/матрицы, AC результата |
| **L-TOOL** | Трекер, API, скрипты scoring |
| **L-SEC** | Права, ПДн, retention истории |

Полные определения и ID критериев — `.cursor/skills/requirements-prioritize/criteria-catalog.md`.

---

## 3) Профили `req_prioritize_profile`

| Профиль | Когда |
|---------|--------|
| `prio-process-audit` | Оценка описанной политики и инструментов без конкретного списка |
| `prio-backlog-session` | Сортировка конкретного набора требований (дефолт при наличии списка) |
| `prio-governance-nfr` | Акцент на ролях, аудите, безопасности доступа, регламенте |
| `prio-tooling-quality` | Интеграции, масштаб метода, тесты расчётов |

---

## 4) Скилл, агент и команда

| Тип | Путь |
|-----|------|
| Скилл | `.cursor/skills/requirements-prioritize/SKILL.md` |
| Каталог Ф/НФ/FORM | `.cursor/skills/requirements-prioritize/criteria-catalog.md` |
| Агент | `.cursor/agents/requirements-prioritizer.md` |
| Команда Cursor | `/requirements-prioritize` → `.cursor/commands/requirements-prioritize.md` |

---

## 5) Как вызвать

1. Подготовьте список требований (ID, краткое описание, при наличии — effort, value, risk) **или** документ с описанием процесса.
2. В Cursor: **`/requirements-prioritize`** или явный запрос со ссылкой на скилл и **`req_prioritize_profile`**.
3. Сохраните **артефакт ранжирования** (таблица/JSON) для передачи в **генерацию TC** и в `/tc-normalize-prioritize` — см. [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) (сценарий 2). Обновление `related_req` / `prio-*` в TC: [Harness тест-кейса](./HOW-TO-harness-test-case.md) §2.3.

---

## 6) Ожидаемый результат

1. Зафиксированные цель, метод и шкала (или зрелость процесса по чеклисту).
2. Таблица ранжирования с **rationale** и зависимостями (для сессии с беклогом).
3. Пробелы по критериям каталога с владельцем доработки (процесс/инструмент/данные).
4. По запросу — JSON из `SKILL.md`.

---

## 7) Связанные harness

- [Сценарии проекта](./HOW-TO-harness-project.md), [сводка по требованиям](./HOW-TO-harness-requirements.md)
- [Ревью требований](./HOW-TO-harness-requirements-review.md)
- [Нормализация требований](./HOW-TO-harness-requirements-normalize.md) (единый шаблон REQ перед тест-дизайном)
- [Тест-кейс](./HOW-TO-harness-test-case.md) (нормализация и приоритеты TC)
- [Тест-план](./HOW-TO-harness-test-plan.md) (планы из уже приоритизированных кейсов)

---

## 8) Обновление каталога

Новые критерии или профили — правка `.cursor/skills/requirements-prioritize/criteria-catalog.md` и при необходимости таблицы в разделе 3 этого HOW-TO.
