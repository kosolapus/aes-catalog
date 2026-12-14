# How to: Общая цепочка harness в SDLC (проект с требованиями на входе)

Документ задаёт **обязательные этапы** для сценариев проекта, где в качестве входных данных есть **требования (REQ)**:

- **Сценарий 2** — только требования ([HOW-TO-harness-project.md](./HOW-TO-harness-project.md), [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md)).
- **Сценарий 3** — код и требования (тот же каркас по REQ; TC пишутся **только по REQ**).

Сценарий **1** (только код) этой цепочке не следует: harness требований и RTM по REQ не обязательны, пока не появится пакет требований.

---

## Обязательные этапы (сводка)

| # | Этап | Смысл | Типичные команды / скиллы |
|---|------|--------|---------------------------|
| **A0** | **Опционально: вход в Office** | Перевести `.docx` / `.xlsx` в Markdown для стабильного контекста агента и диффов | **`/office-to-markdown`** (скилл `office-to-markdown`); затем этап **A** |
| **A** | **Анализ и подготовка требований** | Согласовать приоритеты, форму и качество REQ до тест-дизайна | `/requirements-prioritize` → `/requirements-normalize` (при необходимости) → **`/requirements-review`**; порядок normalize ↔ review см. [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) |
| **A′** | **Опционально: REQ ↔ код** | Черновой аудит реализации и Playwright-спек **без** опоры на `TC-*.md` (сценарий 3) | **`/req-code-gap`** → при gate — **`/req-code-gap-review`**; см. [HOW-TO-harness-req-code-gap.md](./HOW-TO-harness-req-code-gap.md); минимум после шагов prioritize + normalize; Playwright — через CLI и чтение файлов |
| **A_CL** | **Опционально: чек-листы** | Промежуточный или параллельный артефакт покрытия до/вместо TC | **`/checklist-author`** → **`/checklist-quality-review`**; матрица **REQ↔CL:** **`/traceability-matrix`** (режим REQ↔CL, `rtm-req-checklist-min`); план прогона: **`/test-plan-composer`** (из `CL-*.md`); переход к TC: **`/checklist-to-testcase`** |
| **B** | **Тест-кейсы** | Генерация и/или нормализация, согласование `related_req` и приоритетов с REQ | `testcase-generation` или **`/checklist-to-testcase`** (если вход — `CL-*.md`); **`/tc-normalize-prioritize`**; **`/tc-quality-review`** → при необходимости **`/tc-case-fix-from-review`** |
| **B′** | **Опционально: тест-сьюты** | Группировка стабильных TC по **цели проверки**; план-таблица, ревью Ф/НФ, папки `TS-TASK` — только после подтверждения | **`/test-suite-composer`** → **`/test-suite-quality-review`**; [HOW-TO-harness-test-suite.md](./HOW-TO-harness-test-suite.md) |
| **C** | **Матрица трассировки** | После стабилизации **TC** или при работе только с CL — см. ниже | **`/traceability-matrix`** (REQ↔TC или **REQ↔CL**) → **`/traceability-matrix-review`** |
| **D** | **Поставка** | TMS, автоматизация, отчёты | `/sync-testops-cases`, Playwright, отчёты — см. [HOW-TO-harness-test-case.md](./HOW-TO-harness-test-case.md) §2.7–2.9 |

**Правило порядка:** для **REQ↔TC** этап **C** выполняется **после** этапа **B** (матрица на согласованных и проверенных по качеству `TC-*.md`). Для **REQ↔CL** матрица допустима **после** **`/checklist-quality-review`**, без ожидания TC; после появления TC — построить/обновить матрицу REQ↔TC. Не ставить построение RTM REQ↔TC «до» ревью качества TC без явного исключения команды.

**Этап A′** имеет смысл при **сценарии 3** (в контексте есть репозиторий кода / спеки); при **сценарии 2** без кода `/req-code-gap` обычно не запускают.

**Этап B′** — после стабильных TC этапа **B**; допустим до или после **C**. Не обязателен. После плана — `/test-suite-quality-review`. Папки `TS-TASK` — только после подтверждения.

---

## Диаграмма потока (сценарии 2 и 3)

```mermaid
flowchart LR
  O0["/office-to-markdown\n(опционально)"]
  subgraph REQ["Требования"]
    P["/requirements-prioritize"]
    N["/requirements-normalize"]
    R["/requirements-review"]
  end
  subgraph CL["Чек-листы (опционально)"]
    CA["/checklist-author"]
    CQ["/checklist-quality-review"]
  end
  subgraph TC["Тест-кейсы"]
    G["Генерация TC\nили /checklist-to-testcase"]
    TN["/tc-normalize-prioritize"]
    TQ["/tc-quality-review\n+ правки"]
  end
  subgraph TS["Тест-сьюты (опционально)"]
    SU["/test-suite-composer\n+ /test-suite-quality-review\nпапки после «да»"]
  end
  subgraph RTM["Трассировка"]
    M["/traceability-matrix"]
    MR["/traceability-matrix-review"]
  end
  O0 -.-> P
  P --> N
  N --> R
  R -.->|опционально\nсценарий 3| GAP["/req-code-gap"]
  R -.->|опционально| CA
  CA --> CQ
  CQ -.->|REQ↔CL| M
  CQ -.->|опционально\nк TC| G
  R --> G
  GAP -.-> G
  G --> TN
  TN --> TQ
  TQ --> M
  TQ -.-> SU
  M --> MR
```

Если тест-кейсы **уже были** на входе, узел **G** пропускается; связь **R → TN** (или **R → TQ** после минимальной нормализации) сохраняет смысл: сначала REQ-контур, затем работа с TC, затем RTM.

---

## Где расписаны ветки «TC уже есть / нет»

| Документ | Раздел |
|----------|--------|
| [HOW-TO-harness-requirements.md](./HOW-TO-harness-requirements.md) | Сценарии 2 (ветки 2A / 2B) и 3 (ветки 3A / 3B) |
| [HOW-TO-harness-test-case.md](./HOW-TO-harness-test-case.md) | §0, сценарии 2 и 3 |
| [HOW-TO-harness-project.md](./HOW-TO-harness-project.md) | Сводка сценариев 2 и 3 |

Команды-оркестраторы: **`/tc-create-to-automation`**, отдельные **`/requirements-*`**, **`/checklist-author`**, **`/checklist-quality-review`**, **`/checklist-to-testcase`**, **`/req-code-gap`** → **`/req-code-gap-review`** (сценарий 3, gate), **`/test-suite-composer`** (опционально после стабильных TC), **`/traceability-matrix`**, **`/traceability-matrix-review`** — см. `.cursor/commands/…` и соответствующие HOW-TO по каждому действию.

Опционально до детального тест-дизайна: согласованная **тестовая стратегия** на релиз/продукт и её ревью — [HOW-TO-harness-test-strategy-review](./HOW-TO-harness-test-strategy-review.md), **`/test-strategy-review`** (не входит в обязательную цепочку REQ→TC→RTM, но усиливает gate на уровне процесса).
