# How to: Harness для артефакта «требования», действие «нормализация»

Документ описывает **нормализацию требований**, когда входные данные по проекту **уже есть** (не сгенерированы в этом репозитории): приведение к **единому шаблону**, glossary, классификации FR/NFR, тестируемым AC и трассировке. Критерии — **Ф** (`RF-*`), **НФ** (`NNF-*`), **формальный результат** (`RNFORM-*`) — см. `.cursor/skills/requirements-normalize/criteria-catalog.md`.

**Не путать** с [нормализацией тест-кейсов](./HOW-TO-harness-test-case.md) (`tc-normalize-prioritize`, артефакт `TC-*.md`).

Четвёрка harness:

- **requirements-normalize (skill)** — `.cursor/skills/requirements-normalize/SKILL.md`
- **requirements-normalizer.md (agent)** — `.cursor/agents/requirements-normalizer.md`
- **requirements-normalize.md (command)** — `.cursor/commands/requirements-normalize.md` → **`/requirements-normalize`**
- **docs/qa/HOW-TO-harness-requirements-normalize.md** — этот файл

---

## 1) Назначение

- Единая структура и термины для **импортированных** REQ.
- Подготовка стабильных **REQ-ID** и полей для `related_req` в тест-кейсах и TMS.
- Снижение дублей и «эпиков без декомпозиции» до тест-дизайна.

---

## 2) Слои предметной области

| Код | Кратко |
|-----|--------|
| **L-GOAL** | Зачем нормализуем |
| **L-TPL** | Шаблон, поля, порядок секций |
| **L-TERM** | Glossary, стиль |
| **L-CLASS** | FR/NFR, декомпозиция |
| **L-SEM** | Семантика, дедуп |
| **L-TRACE** | Ссылки, зависимости |
| **L-GOV** | Версии, верификация, метрики, аудит |
| **L-TOOL** | CI, импорт/экспорт, валидаторы |
| **L-SEC** | Права, ПДн, backup |

---

## 3) Профили `req_normalize_profile`

| Профиль | Когда |
|---------|--------|
| `norm-process-audit` | Оценка зрелости процесса и инструментов |
| `norm-batch-ingest` | Пакет сырых REQ → единый формат (дефолт при списке) |
| `norm-governance` | Версии, аудит, ACL, backup, compliance |
| `norm-automation-ready` | JSON Schema, CI, линтеры |

---

## 4) Скилл, агент и команда

| Тип | Путь |
|-----|------|
| Скилл | `.cursor/skills/requirements-normalize/SKILL.md` |
| Каталог | `.cursor/skills/requirements-normalize/criteria-catalog.md` |
| Агент | `.cursor/agents/requirements-normalizer.md` |
| Команда | `/requirements-normalize` → `.cursor/commands/requirements-normalize.md` |

---

## 5) Рекомендуемый порядок с другими harness

Согласовано с [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) (сценарий 2):

1. [Приоритизация](./HOW-TO-harness-requirements-prioritize.md) REQ.
2. **Нормализация требований** (этот документ) — шаблон, REQ-ID, glossary.
3. [Ревью требований](./HOW-TO-harness-requirements-review.md) — содержание и тестируемость.
4. Генерация `TC-*.md` — `testcase-generation` (на вход — артефакт шага 1); затем [Harness тест-кейса](./HOW-TO-harness-test-case.md) §2.3 для TC.

---

## 6) Как вызвать

1. Соберите вход: файл, таблица или вставка текста.
2. Cursor: **`/requirements-normalize`** или запрос со ссылкой на скилл и **`req_normalize_profile`**.
3. При необходимости прикрепите **шаблон** команды (пример одного нормализованного REQ).

**Сценарии проекта:** [HOW-TO-harness-project.md](./HOW-TO-harness-project.md); цепочка REQ: [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md).

---

## 7) Ожидаемый результат

1. Таблица нормализованных REQ (или список полей к заполнению / TBD).
2. Чеклист критериев с ID из каталога.
3. Блок дедупликации и эпиков; замечания по glossary/стилю.
4. По запросу — JSON из `SKILL.md`.

---

## 8) Обновление каталога

Правки — в `.cursor/skills/requirements-normalize/criteria-catalog.md` и при необходимости в разделе 3 этого HOW-TO.
