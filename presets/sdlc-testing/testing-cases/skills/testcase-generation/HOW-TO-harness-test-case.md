# How to: Harness для артефакта "тест-кейс"

Документ описывает рабочий поток по схеме SDLC для артефакта **тест-кейс** с несколькими входами и разветвлениями.

## 0) Сценарии входа на уровне проекта

Три сценария входных данных и их сводка — в **[HOW-TO-harness-project.md](./HOW-TO-harness-project.md)**. Ниже — привязка **именно к артефакту тест-кейс**.

Для сценариев **2** и **3** (на входе есть требования) общая SDLC-цепочка harness — **[HOW-TO-harness-sdlc.md](./HOW-TO-harness-sdlc.md)** (обязательно: анализ REQ → работа с TC → **`/traceability-matrix`** и **`/traceability-matrix-review`** после ревью качества TC).

| Сценарий проекта | Когда использовать этот HOW-TO как главный |
|------------------|---------------------------------------------|
| **1 — только код** | Основной документ: генерация и сопровождение TC без пакета REQ на входе. |
| **2 — только требования** | После этапов с REQ см. **[HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md)**; здесь — ветки «уже есть TC» / «нет TC» и шаги TMS/авто. |
| **3 — код и требования** | TC **только по REQ**; приложение — ресерч; см. § «Сценарий 3» и [HOW-TO-harness-project.md](./HOW-TO-harness-project.md). |

---

## 1) Маршруты для артефакта «тест-кейс»

### Сценарий 1 — на входе только код

Требования как входной пакет **отсутствуют**. Цепочка по TC:

1. **Создание/генерация тест-кейсов** (`testcase-generation` из кода/поведения).
2. **Нормализация и приоритизация TC** — `/tc-normalize-prioritize`.
3. **Ревью качества TC** — `/tc-quality-review`.
4. **Правки после ревью** — `/tc-case-fix-from-review`.
5. **Синхронизация в TMS** — `/sync-testops-cases`.
6. **Автоматизация** (Playwright), запуск, отчётность, баг-черновики.

Если тест-кейсы **уже есть** в репозитории: шаг 1 пропускается; старт с **шага 2** (нормализация TC → ревью → …).

*Ранее в документе это соответствовало «Вход B» (нет TC) и «Вход C» (есть TC).*

---

### Сценарий 2 — на входе только требования

Полный порядок по REQ (приоритизация → нормализация → ревью) и ветвление **«есть TC» / «нет TC»** описаны в **[HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md)**. Здесь — только то, что касается **тест-кейсов**.

**Важно:** результат **приоритизации требований** (`/requirements-prioritize`) является **входом** для:

- **генерации** тест-кейсов (порядок и фокус покрытия, обязательное поле `related_req`, согласование приоритета TC с REQ);
- **нормализации и приоритизации TC** (`/tc-normalize-prioritize`): выравнивание `prio-*` / `priority` с бизнес-приоритетом соответствующего REQ при наличии `related_req`.

Правило **«приоритет REQ заложен в приоритет TC»** и таблица согласования — в [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) § «Приоритет требований → приоритет связанных тест-кейсов» и в `.cursor/skills/tc-normalize-prioritize/SKILL.md` §**3a**.

#### 2A — тест-кейсы уже есть

1. Выполнить REQ-пайплайн из [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) (шаги 1–3).
2. `/tc-normalize-prioritize` — согласование с приоритетами REQ.
3. `/tc-quality-review` → при необходимости `/tc-case-fix-from-review` (сначала стабилизировать TC).
4. **`/traceability-matrix`** — REQ ↔ TC.
5. **`/traceability-matrix-review`** — gate по каталогу RTM, вердикт в отчёте.
6. TMS → автоматизация → отчёты (как в §2.7–2.9).

#### 2B — тест-кейсов нет

1. Выполнить REQ-пайплайн из [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) (шаги 1–3).
2. **Генерация TC** — в запрос явно включить **артефакт приоритизации REQ** (упорядоченный список REQ-ID, уровни приоритета, rationale).
3. **`artifact-semantic-dedup`** — пост-проход по TC (дубли, границы, коды по REQ).
4. **`tc-section-numbering-guard`** — нумерация и **1:1 шаг↔ОР** после любых правок тела.
5. `/tc-normalize-prioritize` — согласование `prio-*` с REQ.
6. `/tc-quality-review` → `/tc-case-fix-from-review` (после fix снова **numbering-guard**).
7. **`/traceability-matrix`** → **`/traceability-matrix-review`** (обязательно для сценария с REQ на входе).
8. TMS → автоматизация → отчёты.

#### 2B-CL — сначала чек-листы, затем TC (опционально)

1. REQ-пайплайн — как в **2B**, шаг 1.
2. **`/checklist-author`** — получить `CL-*.md` из REQ и/или ресерча UI (сценарий 3: ресерч не канон).
3. **`artifact-semantic-dedup`** — **обязательный** пост-проход по CL (и позже по TC): смысловые дубли, расщепление absent/null/""/пробел, коды по REQ; скилл `.cursor/skills/artifact-semantic-dedup/SKILL.md`, команда `/artifact-semantic-dedup`.
4. **`/checklist-quality-review`** — гейт по `.cursor/skills/checklist-quality-review/criteria-catalog.md`.
5. Опционально: **`/traceability-matrix`** в режиме **REQ↔CL** (`rtm-req-checklist-min`) → **`/traceability-matrix-review`**; **`/test-plan-composer`** по `CL-*.md` для плана прогона по пунктам.
6. **`/checklist-to-testcase`** → **`artifact-semantic-dedup`** для TC → **`tc-section-numbering-guard`** → далее как **2B** (нормализация, ревью, RTM **REQ↔TC**, TMS).

*Ранее «Вход A» объединял эти ветки без явного деления «TC есть / нет».*

---

### Сценарий 3 — на входе и код, и требования

Сводка принципов — [HOW-TO-harness-project.md](./HOW-TO-harness-project.md) § «Сценарий 3»; пошагово по REQ — [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) § «Сценарий 3».

**Источник истины для ожидаемого поведения и для генерации TC — только требования.** Код и работающее приложение **не** заменяют ТЗ. Исследование UI/кода (в т.ч. Playwright, MCP) — **только ресерч**; шаги и **«Ожидаемый результат»** в `TC-*.md` должны опираться на REQ/AC и артефакт `/requirements-prioritize`, а не на «как сейчас в продукте».

**Обязательно:** `/requirements-review` до генерации или существенного расширения TC.

**Если TC уже есть:** после `/tc-normalize-prioritize` (согласование с REQ) — **`/tc-quality-review`** и правки; затем **`/traceability-matrix`** и **`/traceability-matrix-review`** (критерии в `.cursor/skills/traceability-matrix/criteria-catalog.md`, профиль `rtm_profile`, например `rtm-scenario-3-min`).

**Если TC нет:** либо генерация по REQ (`testcase-generation` с контекстом REQ + prio REQ **без** использования приложения как спецификации), либо цепочка **чек-лист** (`/checklist-author` → `/checklist-quality-review` → при необходимости RTM REQ↔CL → `/checklist-to-testcase`) — см. §**2B-CL**; затем `/tc-normalize-prioritize` → `/tc-quality-review` → правки → **обязательно** **`/traceability-matrix`** (REQ↔TC) → **`/traceability-matrix-review`** → TMS и автоматизация (§2.7–2.9).

## 2) Локальный запуск каждой функции

Ниже два типа запуска:

- **Cursor-команды** (`/.cursor/commands/...`) для агентной работы в IDE.
- **Локальные скрипты** (Node/Playwright/PowerShell) для выполнения из терминала.

## 2.1 Анализ требований

- **Цель:** проверить полноту, непротиворечивость, тестопригодность, согласованность UI/API по **Ф / НФ / формальным** критериям и слоям предметной области (см. [Harness ревью требований](./HOW-TO-harness-requirements-review.md)).
- **Принцип:** скилл `requirements-review` + каталог `.cursor/skills/requirements-review/criteria-catalog.md`; профиль ревью `req_review_profile` (дефолт для тест-дизайна: `requirements-pre-test-design`).
- **Cursor-команда:** `/requirements-review` → `.cursor/commands/requirements-review.md`.
- **Локально (через Cursor-чат):**
  - `Запусти /requirements-review для <путь/текст требований>, профиль requirements-pre-test-design, выдели пробелы и риски.`
  - (опционально) агент `.cursor/agents/requirements-reviewer.md`.

## 2.2 Создание/генерация тест-кейсов

- **Цель:** создать `TC-*.md` по правилам структуры и покрытию без дублей.
- **Принцип:** testcase-generation skill, обязательные `## Шаги` + `## Ожидаемый результат`, без инструкций "как нажимать в Swagger/Postman".
- **Сценарий 2 (только требования):** в промпт генерации приложите **выход приоритизации REQ** (упорядоченный список, приоритеты, rationale) — см. [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md). Генерация идёт **в порядке бизнес-приоритета REQ**; в каждом TC укажите `related_req` и согласуйте приоритет TC с REQ.
- **Сценарий 3 (код и требования):** те же правила, что и в сценарии 2 по передаче артефакта prio REQ; **дополнительно** — не подставляйте поведение приложения как канон ОР; см. `.cursor/skills/testcase-generation/SKILL.md` подраздел «Сценарий 3 harness».
- **Локально (через Cursor-чат):**
  - `Сгенерируй TC-*.md для слоя api по требованиям <...> в папку cases_doc_search/cases_playwright/api/.`
  - `Сгенерируй TC-*.md для слоя ui по требованиям <...> в папку cases_doc_search/cases_playwright/ui/.`

## 2.2a Смысловая дедупликация (обязательно после генерации CL/TC)

- **Цель:** убрать смысловые дубли, границы, перечисления, коды по REQ — **без** полного quality-review.
- **Принцип:** скилл `artifact-semantic-dedup`; справочник границ `boundary-equivalence-matrix.md`; для API — также `testcase-generation/api-checks.md`.
- **Когда:** сразу после `/checklist-author` (CL) или после генерации TC.
- **Harness:** `harness/features/artifact-semantic-dedup/feature.yaml`; recipe `tc-only` — шаг 2.
- **Команда:** `/artifact-semantic-dedup`.

## 2.2b Нумерация и парность шаг ↔ ОР (обязательно для TC)

- **Цель:** **N** шагов = **N** ожидаемых результатов, номера **1…N** без дыр и смещения; после каскадного удаления (напр. шаг «HTTP 200») — перенумерация **обеих** секций.
- **Принцип:** `tc-section-numbering-guard`; справочники `tc-section-numbering.md`, `tc-steps-or-pairing.md`.
- **Когда:** после `artifact-semantic-dedup`, `/tc-case-fix-from-review`, правок тестировщика; **до** normalize и quality-review.
- **Harness:** `tc-only` — шаг 3; gates `tc-section-numbering-preserved`, `tc-steps-or-paired`.
- **Команда:** `/tc-section-numbering-guard`.

## 2.3 Нормализация и приоритизация

- **Цель:** выровнять frontmatter, `layer`, `layer-*`, `prio-*`, метаданные и согласованность структуры.
- **Принцип:** tc-normalize-prioritize skill + пакетный скрипт нормализации.
- **Сценарий 2:** при заполненном `related_req` **приоритет TC** выравнивайте с **приоритетом соответствующего REQ** из результата `/requirements-prioritize` (источник истины для бизнес-важности).
- **Cursor-команда:** `/tc-normalize-prioritize` (или открыть `.cursor/commands/tc-normalize-prioritize.md`).
- **Локально (в терминале, из корня `compliance`):**

```powershell
node cases_doc_search/cases_playwright/scripts/normalize-tc-playwright.mjs
```

- **Изолированно по слою:**

```powershell
$env:CASES_ROOT='cases_doc_search/cases_playwright/api'
node cases_doc_search/cases_playwright/scripts/normalize-tc-playwright.mjs
Remove-Item Env:CASES_ROOT
```

```powershell
$env:CASES_ROOT='cases_doc_search/cases_playwright/ui'
node cases_doc_search/cases_playwright/scripts/normalize-tc-playwright.mjs
Remove-Item Env:CASES_ROOT
```

## 2.4 Ревью качества тест-кейсов

- **Цель:** оценка качества артефакта TC по Ф/НФ критериям + слоевые критерии API/UI.
- **Принцип:** tc-quality-review skill (сначала 12 общих критериев, затем layer-specific без дублирования).
- **Cursor-команда:** `/tc-quality-review`.
- **Локально (в Cursor-чат для слоя):**
  - `Запусти /tc-quality-review только для cases_doc_search/cases_playwright/api/**/*.md`
  - `Запусти /tc-quality-review только для cases_doc_search/cases_playwright/ui/**/*.md`

## 2.5 Правки после ревью

- **Цель:** исправить только замечания ревью без расширения скоупа.
- **Принцип:** tc-case-fix-from-review + testcase-generation (режим fix from review); в Предусловиях / Шагах / ОР / Постусловиях **сохранять нумерацию** `1. 2. 3.` (не заменять на `-` без цифр).
- **Cursor-команда:** `/tc-case-fix-from-review`.
- **Сразу после правок (обязательно):** `/tc-section-numbering-guard` — скилл `tc-section-numbering-guard`, справочник `testcase-generation/tc-section-numbering.md`.
- **Локально (через Cursor-чат):**
  - `Запусти /tc-case-fix-from-review для <список файлов> по замечаниям <таблица/список>.`

## 2.6 Матрица трассировки (построение)

- **Цель:** связать требования с кейсами, найти gap/duplicates/orphans (артефакт: **сводка и таблица пробелов** в основном тексте; **полная матрица REQ×TC — Приложение 1 в конце**, необязательный блок).
- **Принцип:** скилл `traceability-matrix`; шаблон [`template_traceability_matrix_report.md`](../../.cursor/skills/traceability-matrix/template_traceability_matrix_report.md); каталог [`criteria-catalog.md`](../../.cursor/skills/traceability-matrix/criteria-catalog.md) — ориентир при построении.
- **Cursor-команда:** `/traceability-matrix`.
- **Сценарии 2 и 3 (REQ на входе):** запускать **после** `/tc-quality-review` (и правок), на стабильном наборе `TC-*.md` — см. [HOW-TO-harness-sdlc.md](./HOW-TO-harness-sdlc.md).
- **Сценарий 3, ветка «TC уже есть»:** построение RTM **обязательно** после согласования `related_req`, приоритетов **и** приемлемого качества TC.

## 2.6a Ревью качества RTM (отдельно от построения)

- **Цель:** проверить готовую матрицу по релевантным критериям каталога (Ф/НФ/FORM), выдать **verdict** в лаконичном Markdown-отчёте (без JSON).
- **Принцип:** скилл `traceability-matrix-review`; шаблон [`template_traceability_matrix_review_report.md`](../../.cursor/skills/traceability-matrix-review/template_traceability_matrix_review_report.md); профиль **`rtm_profile`**.
- **Cursor-команда:** `/traceability-matrix-review`.
- **Когда:** сразу после `/traceability-matrix` в цепочке SDLC для REQ-сценариев — [HOW-TO-harness-sdlc.md](./HOW-TO-harness-sdlc.md); для `rtm-release-gate` / `rtm-full` — по смыслу обязателен, если не отменено командой.

## 2.6b Тест-сьюты (опционально)

- **Цель:** сгруппировать стабильные `TC-*.md` по **цели проверки** (слой или ожидаемое поведение); таблица в MD; остаточные кейсы допустимы.
- **Принцип:** сначала план (`/test-suite-composer`); ревью Ф/НФ (`/test-suite-quality-review`); папки `TS-TASK` с копиями — только после явного подтверждения. Не путать с тест-планом прогона.
- **Cursor-команда:** `/test-suite-composer`; ревью — `/test-suite-quality-review`.
- **HOW-TO:** [HOW-TO-harness-test-suite.md](./HOW-TO-harness-test-suite.md). После появления сьютов soft-выравнивание TC: [HOW-TO-harness-tc-suite-alignment.md](./HOW-TO-harness-tc-suite-alignment.md).

## 2.7 Перенос в TMS (TestOps)

- **Цель:** синхронизировать Markdown-кейсы в TMS через CSV + API import.
- **Принцип:** testops-markdown-sync skill, строгий импорт через API.
- **Cursor-команда:** `/sync-testops-cases`.
- **Локально (из корня `compliance`):**

```powershell
node --env-file=.env cases_doc_search/cases_playwright/scripts/sync-testops.mjs
```

- **Только CSV (без импорта):**

```powershell
node cases_doc_search/cases_playwright/scripts/export-testops-csv.mjs
```

- **Изолированно по слою api/ui:**

```powershell
$env:TESTOPS_CASES_ROOT='cases_doc_search/cases_playwright/api'
node --env-file=.env cases_doc_search/cases_playwright/scripts/sync-testops.mjs
Remove-Item Env:TESTOPS_CASES_ROOT
```

```powershell
$env:TESTOPS_CASES_ROOT='cases_doc_search/cases_playwright/ui'
node --env-file=.env cases_doc_search/cases_playwright/scripts/sync-testops.mjs
Remove-Item Env:TESTOPS_CASES_ROOT
```

## 2.8 Автоматизация (написание/запуск автотестов)

- **Цель:** реализовать или обновить Playwright-автотесты для кейсов и выполнить прогон.
- **Принцип:** маппинг `TC-*` на авто-покрытие + качество автотестов (autotest-quality-review).
- **Локально (из папки `playwright`):**

```powershell
npm test
```

- **Прогон с генерацией heatmap:**

```powershell
npm run test:heat
```

- **Эталон скриптов heatmap в этом репозитории:** `playwright/` — см. [HOW-TO-harness-playwright-heatmap](./HOW-TO-harness-playwright-heatmap.md).

- **Изолированно по слою (grep по категории кейса):**

```powershell
npx playwright test tests/tc-matrix.spec.ts --grep "\[api/"
```

```powershell
npx playwright test tests/tc-matrix.spec.ts --grep "\[ui/"
```

- **Оценка качества автотестов:** `/autotest-quality-review`.

## 2.9 Отчетность и баг-репорты (после запуска)

- **Отчет о прогоне:** `/test-run-report`.
- **Черновики баг-репортов по падениям:** `/bug-draft-from-failures`.

## 3) Сквозная цепочка "от создания тест-кейсов до автоматизации"

Для единого оркестратора добавлена команда:

- `/tc-create-to-automation` -> `.cursor/commands/tc-create-to-automation.md`

Она ведет пайплайн:

1. Генерация TC.
2. Нормализация.
3. Ревью.
4. Правки.
5. Синхронизация в TMS.
6. Автоматизация + запуск smoke/targeted прогона.

## 4) Разграничение слоев: API и UI

Минимальные правила:

- Для **API-слоя** использовать папки `cases_doc_search/cases_playwright/api/**`, `layer: api`, тег `layer-api`.
- Для **UI-слоя** использовать папки `cases_doc_search/cases_playwright/ui/**`, `layer: ui`, тег `layer-ui`.
- Операции нормализации, ревью, фиксов, синхронизации в TMS и запусков должны поддерживать **изолированный scope** по слою.
- E2E выделять как отдельный слой (`layer: e2e`) и не смешивать с API/UI в одном кейсе без явной необходимости.

## 5) Какие правила/принципы у агентов (кратко)

- **requirements-review:** Ф/НФ/формальные критерии артефакта требований, слои L-BIZ…L-FORM, профили `req_review_profile`; согласование UI и API (см. [Harness ревью требований](./HOW-TO-harness-requirements-review.md)).
- **requirements-prioritize:** ранжирование REQ; **выход обязателен как вход** для генерации TC и выравнивания `prio-*` в TC ([Harness](./HOW-TO-harness-requirements-prioritize.md), [сводка REQ](./HOW-TO-harness-requirements.md)).
- **requirements-normalize:** единый шаблон REQ, glossary, FR/NFR, дедуп, AC, трассировка; профили `req_normalize_profile` ([Harness](./HOW-TO-harness-requirements-normalize.md)); не путать с `tc-normalize-prioritize`.
- **testcase-generation:** корректный test-design, обязательный каркас TC, минимизация дублирования; после набора — **artifact-semantic-dedup**.
- **artifact-semantic-dedup:** обязательный пост-проход CL/TC (дубли, границы, коды по REQ); не заменяет quality-review.
- **tc-normalize-prioritize:** структурная нормализация, классификация по слою, приоритетные теги для TMS.
- **tc-quality-review:** quality gate TC по общим и слоевым критериям (API/UI).
- **tc-case-fix-from-review:** адресные исправления по замечаниям ревью, без расширения покрытия; затем **tc-section-numbering-guard**.
- **tc-section-numbering-guard:** после генерации/обновления TC — нумерация сохранена; **N шагов = N ОР**, индексы 1…N совпадают (`tc-steps-or-pairing.md`).
- **traceability-matrix:** построение RTM (REQ → TC, gaps/orphans/duplicates).
- **traceability-matrix-review:** ревью готовой RTM по `criteria-catalog.md`, **`verdict`** в отчёте (`/traceability-matrix-review`).
- **test-suite-composer:** план сьютов по цели проверки; папки `TS-TASK` только после подтверждения.
- **test-suite-quality-review:** quality gate сьютов по Ф/НФ (`suite_review_profile`); без новых TC и без папок.
- **testops-markdown-sync:** безопасный и повторяемый импорт Markdown в TMS через API.
- **autotest-quality-review:** качество реализации автотестов (P0–P3, scoring, структурированный отчёт).
- **test-run-report / bug-draft-from-failures:** отчетность по запуску и формализация дефектов.

## 6) Безопасность токенов (обязательно)

После завершения синхронизации в TMS через `TESTOPS_API_TOKEN`:

1. Удалите токен из локальных переменных окружения/`.env`.
2. Отзовите (delete/revoke) токен в TMS UI.
3. Не храните токен в репозитории, логах CI и скриншотах.
