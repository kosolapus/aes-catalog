# How to: Harness для артефакта «требования» (все действия и сценарии входа)

Документ **объединяет** сценарии работы с требованиями и ссылается на отдельные HOW-TO по действиям. Сценарии входа **на уровне проекта** (включая случай «только код») — в [HOW-TO-harness-project.md](./HOW-TO-harness-project.md).

**Сценарии 2 и 3 (на входе есть REQ):** обязательны **анализ требований** (шаги приоритизации, нормализации при необходимости и **`/requirements-review`**) и **матрица трассировки только после** генерации и/или **ревью качества** тест-кейсов: **`/traceability-matrix`** → **`/traceability-matrix-review`**. Сводная SDLC-цепочка — [HOW-TO-harness-sdlc.md](./HOW-TO-harness-sdlc.md).

---

## Действия с артефактом «требования» (четвёрки harness)

| Действие | Skill | Agent | Command | HOW-TO |
|----------|--------|-------|---------|--------|
| Препроцессинг DOCX/XLSX → MD | `office-to-markdown` | — | `/office-to-markdown` | `.cursor/skills/office-to-markdown/SKILL.md` |
| Чек-листы (авторинг) | `checklist-author` | `checklist-author.md` | `/checklist-author` | `.cursor/skills/checklist-author/SKILL.md` |
| Смысловая дедупликация CL/TC (после генерации) | `artifact-semantic-dedup` | `artifact-semantic-dedup.md` | `/artifact-semantic-dedup` | `.cursor/skills/artifact-semantic-dedup/SKILL.md` (дубли, границы, **полные перечисления** 1–N в шагах) |
| Ревью чек-листа | `checklist-quality-review` | — | `/checklist-quality-review` | `.cursor/skills/checklist-quality-review/SKILL.md` |
| Чек-лист → TC | `checklist-to-testcase` | `checklist-to-testcase-converter.md` | `/checklist-to-testcase` | `.cursor/skills/checklist-to-testcase/SKILL.md` |
| Ревью | `requirements-review` | `requirements-reviewer.md` | `/requirements-review` | [HOW-TO-harness-requirements-review.md](./HOW-TO-harness-requirements-review.md) |
| Приоритизация | `requirements-prioritize` | `requirements-prioritizer.md` | `/requirements-prioritize` | [HOW-TO-harness-requirements-prioritize.md](./HOW-TO-harness-requirements-prioritize.md) |
| Нормализация | `requirements-normalize` | `requirements-normalizer.md` | `/requirements-normalize` | [HOW-TO-harness-requirements-normalize.md](./HOW-TO-harness-requirements-normalize.md) |
| Сопоставление REQ ↔ код (без TC) | `req-code-gap` | `req-code-gap-analyst.md` | `/req-code-gap` | [HOW-TO-harness-req-code-gap.md](./HOW-TO-harness-req-code-gap.md) |
| Ревью отчёта REQ ↔ код | `req-code-gap-review` | `req-code-gap-reviewer.md` | `/req-code-gap-review` | [HOW-TO-harness-req-code-gap.md](./HOW-TO-harness-req-code-gap.md) §10a |

Каталоги критериев лежат рядом со скиллами в `.cursor/skills/<skill-name>/criteria-catalog.md`.

---

## Приоритет требований → приоритет связанных тест-кейсов

Бизнес-приоритет REQ **должен быть заложен** в приоритет каждого TC, у которого во frontmatter указано **`related_req`** (тот же REQ-ID, что в артефакте `/requirements-prioritize` и в нормализованном шаблоне REQ).

| Шаг | Действие |
|-----|----------|
| 1 | Хранить **единый артефакт** приоритизации REQ (таблица или JSON): REQ-ID → уровень (P0–P3, MoSCoW и т.д.). |
| 2 | При **генерации** TC: в промпт передаётся этот артефакт; в каждом новом кейсе — `related_req` + **`priority` / тег `prio-*`**, согласованные с строкой REQ. |
| 3 | При **`/tc-normalize-prioritize`**: для кейсов с `related_req` приоритет TC **не противоречит** приоритету REQ; при конфликте с эвристиками по endpoint **приоритет у правила REQ** (см. `.cursor/skills/tc-normalize-prioritize/SKILL.md` **§3a**). |
| 4 | Чтобы скрипт нормализации не «перебил» согласованный приоритет, используйте **`priority_locked: true`** после выравнивания с REQ. |

Ориентир маппинга P0–P3 → `prio-*` приведён в скилле нормализации TC; команде рекомендуется зафиксировать **свою** таблицу в вики и сослаться на неё в шаблоне REQ.

---

## Позиция в сценариях входа проекта

| Сценарий входа | Роль harness требований |
|----------------|-------------------------|
| **1 — только код** | REQ на входе нет; harness требований **не запускается**, пока не появится пакет REQ. |
| **2 — только требования** | Полный пайплайн ниже (ветвление по наличию TC). |
| **3 — код и требования** | Полный регламент — § «Сценарий 3» ниже и [HOW-TO-harness-project.md](./HOW-TO-harness-project.md); TC пишутся **только по REQ**, приложение — только ресерч. |

---

## Сценарий 2 — на входе только требования

Общий порядок **до тест-кейсов**: сначала согласовать **что важнее** и **в каком формате** жить REQ, затем проверить содержание.

1. **Приоритизация требований** — `/requirements-prioritize` (профиль по контексту, например `prio-backlog-session`).  
   **Артефакт на выходе:** упорядоченный список / таблица REQ с полями приоритета (P0–P3, MoSCoW и т.д.), `rationale`, зависимости — см. скилл и JSON-отчёт по запросу.
2. **Нормализация требований** — `/requirements-normalize` (профиль `norm-batch-ingest` при разнородном входе). Единый шаблон, REQ-ID, glossary, FR/NFR, AC.
3. **Анализ / ревью требований** — `/requirements-review` (например `requirements-pre-test-design`). Пробелы в содержании, тестируемость.

Допустимо **уточнять порядок 2 ↔ 3** по политике команды (сначала ревью смысла, потом нормализация формы); в репозитории зафиксирован порядок **prio → normalize → review** как удобный для стабильных REQ-ID перед ревью. Если ревью выявил расщепление эпиков — повторите шаги 1–2 точечно.

### Ветка 2A — тест-кейсы **уже есть**

4. **Приоритизация и нормализация TC** — `/tc-normalize-prioritize`; при заполненных `related_req` **согласуйте** теги `prio-*` / `priority` с приоритетом соответствующего REQ из шага 1 (источник истины — **выход приоритизации требований**).
5. **Ревью качества тест-кейсов** — `/tc-quality-review`; при необходимости `/tc-case-fix-from-review` (матрица трассировки строится на **уже проверенном** наборе TC).
6. **Матрица трассировки** — **`/traceability-matrix`** (REQ ↔ TC, gaps/orphans).
7. **`/traceability-matrix-review`** — обязательный gate по каталогу критериев RTM, вердикт в отчёте.
8. Далее — TMS, автоматизация, отчёты по [Harness тест-кейса](./HOW-TO-harness-test-case.md).

### Ветка 2B — тест-кейсов **нет**

4. **Генерация тест-кейсов** — `testcase-generation` / команды генерации в чате.

**Обязательное правило (входные данные для генерации и приоритизации TC):** в контекст генерации передаётся **результат шага 1 (приоритизация требований)**: упорядоченный список REQ-ID с бизнес-приоритетом и rationale. Генерация выполняется **в порядке приоритета REQ** (сначала критичные связки REQ→область продукта). В каждом новом `TC-*.md` указывайте **`related_req`** и выравнивайте **`prio-*` / `priority`** с приоритетом исходного требования.

5. **Нормализация и приоритизация TC** — `/tc-normalize-prioritize` (те же правила согласования с REQ из шага 1).
6. **Ревью качества тест-кейсов** — `/tc-quality-review`; правки.
7. **Матрица трассировки** — обязательно **`/traceability-matrix`** после стабильного набора TC; затем **`/traceability-matrix-review`** (gate, вердикт в Markdown).
8. TMS, автоматизация, отчёты — см. [Harness тест-кейса](./HOW-TO-harness-test-case.md).

---

## Сценарий 3 — на входе и код, и требования

**Источник истины для ожидаемого поведения и для генерации тест-кейсов — только требования.** Код и работающее приложение **не** заменяют ТЗ/AC. Обход UI или кода — **только ресерч** (контекст, уточнение формулировок для аналитики), не основа для «Ожидаемый результат» в TC.

### Обязательный фронт по REQ

1. `/requirements-prioritize` — приоритеты REQ (артефакт для TC и для планов).
2. `/requirements-normalize` — при разнородном входе: REQ-ID, шаблон, glossary.
3. **`/requirements-review` — обязателен** перед генерацией или расширением TC (профиль по риску, например `requirements-pre-test-design`).

**Опционально (сценарий 3, минуя TC):** после шагов **1–2** (и желательно после шага **3**) — **`/req-code-gap`**: черновое сопоставление AC/NFR с кодом и Playwright-спеками, отчёт JSON + сводка; при необходимости gate — **`/req-code-gap-review`**. Не заменяет TC и RTM. См. [HOW-TO-harness-req-code-gap.md](./HOW-TO-harness-req-code-gap.md).

### Ветка 3A — тест-кейсы **уже есть**

4. `/tc-normalize-prioritize` — согласование `related_req`, `prio-*` с REQ (шаг 1).
5. **`/tc-quality-review`** → при необходимости правки (`/tc-case-fix-from-review`); итерации до приемлемого качества TC **перед** фиксацией трассировки.
6. **`/traceability-matrix`** — построение матрицы покрытия REQ существующими TC (gaps, orphans, дубли).
7. **`/traceability-matrix-review`** — ревью артефакта RTM по каталогу (профиль `rtm-scenario-3-min` или шире), вердикт для gate.
8. По результатам RTM — доработка REQ или TC (при необходимости повтор шагов 4–7 точечно), затем TMS, автоматизация, отчёты.

### Ветка 3B — тест-кейсов **нет**

4. **Генерация TC** — **исключительно из требований** и артефакта шага 1; в промпт **не** включать поведение приложения как спецификацию. Исследование приложения при необходимости — с явной пометкой «ресерч, не ОР».
5. `/tc-normalize-prioritize` — связка с REQ и приоритетами.
6. `/tc-quality-review` → правки; **`/traceability-matrix`** — после стабильного набора TC.
7. **`/traceability-matrix-review`** — gate по каталогу критериев.
8. TMS, автоматизация, отчёты.

---

## Быстрые ссылки на тестовые артефакты

- [Harness тест-кейса](./HOW-TO-harness-test-case.md)
- [Harness тест-плана](./HOW-TO-harness-test-plan.md)
- [Harness REQ ↔ код (gap)](./HOW-TO-harness-req-code-gap.md) — сценарий 3, опционально до или параллельно TC
