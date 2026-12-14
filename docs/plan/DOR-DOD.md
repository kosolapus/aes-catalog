# DoR / DoD / AC — Определения для артефактов плана AES

## 1. Уровни артефактов

```
Эпик (E0X)
 └── Фича (E0X-FXX)
      └── Таск (E0X-FXX-TXX)
           └── Тест (E0X-FXX-TXX-TEST)
```

---

## 2. Definition of Ready (DoR)

### 2.1. DoR Эпика

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| E-DOR-1 | ADR для ключевых решений эпика приняты (Accepted) | ADR status = Accepted |
| E-DOR-2 | Proto-контракты определены (если эпик включает API) | `api/` directory contains relevant proto files |
| E-DOR-3 | Зависимости от других эпиков закрыты или явно указаны | Dependency graph in PLAN.md |
| E-DOR-4 | NFR эпика определены и измеримы | NFR section in epic file |
| E-DOR-5 | Фичи декомпозированы с оценками | Feature list with S/M/L estimates |

### 2.2. DoR Фичи

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| F-DOR-1 | Таски декомпозированы с TDD-шагами | Each task has TDD section |
| F-DOR-2 | Контракты (proto/API) для фичи определены | Proto files or API spec exists |
| F-DOR-3 | Тест-план написан (unit + integration scope) | Test section in feature |
| F-DOR-4 | Зависимости от других фич/эпиков закрыты | No blocked dependencies |
| F-DOR-5 | AC (критерии приемки) сформулированы | AC section in feature |

### 2.3. DoR Таска

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| T-DOR-1 | Описание таска однозначно и выполнимо за 1-3 дня | Task description ≤ 3 day scope |
| T-DOR-2 | TDD-шаги определены (какие тесты писать первыми) | TDD section lists test names |
| T-DOR-3 | AC таска определены | AC section present |
| T-DOR-4 | Зависимости от других тасков закрыты | No blocked dependencies |
| T-DOR-5 | Оценка (S/M/L) указана | Estimate field present |

---

## 3. Definition of Done (DoD)

### 3.1. DoD Таска

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| T-DOD-1 | Unit-тесты написаны **до** кода (TDD) и зелёные | `go test ./...` pass |
| T-DOD-2 | Integration-тесты зелёные (если применимо) | testcontainers tests pass |
| T-DOD-3 | Coverage business logic ≥ 80% для изменённых пакетов | `go test -cover` report |
| T-DOD-4 | Код проходит `golangci-lint` без ошибок | CI lint job green |
| T-DOD-5 | Нет TODO/FIXME без linked issue | Code review |
| T-DOD-6 | Коммит содержит тест + реализацию | Git history |

### 3.2. DoD Фичи

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| F-DOD-1 | Все таски фичи Done (T-DOD-1..6) | Task status = Done |
| F-DOD-2 | Contract-тесты зелёные | Contract test job green |
| F-DOD-3 | AC фичи выполнены | AC checklist verified |
| F-DOD-4 | Proto/API docs актуальны | buf lint pass |
| F-DOD-5 | Integration test для фичи существует и зелёный | Integration test pass |

### 3.3. DoD Эпика

| # | Критерий | Проверка |
| :--- | :--- | :--- |
| E-DOD-1 | Все фичи эпика Done (F-DOD-1..5) | Feature status = Done |
| E-DOD-2 | AC эпика выполнены | AC checklist verified |
| E-DOD-3 | Docker-образ сервиса собирается | `docker build` success |
| E-DOD-4 | Сервис стартует в docker-compose dev profile | compose up + health check |
| E-DOD-5 | Observability: метрики и health endpoints работают | `/metrics`, `/healthz`, `/readyz` |
| E-DOD-6 | Документация сервиса обновлена (README, config) | Doc review |

---

## 4. Acceptance Criteria (AC) — Шаблоны

### 4.1. AC Эпика (пример)

```markdown
| # | Критерий | Тест |
| :--- | :--- | :--- |
| E04-AC-1 | tools/list возвращает ≤ budget инструментов | unit: TestContextBudgeting |
| E04-AC-2 | p99 latency < 50ms при 10K artifacts | k6: projection_latency.js |
| E04-AC-3 | Cache hit ratio > 70% при повторных запросах | integration: TestCacheHitRatio |
```

### 4.2. AC Фичи (пример)

```markdown
| # | Критерий | Тест |
| :--- | :--- | :--- |
| F-AC-1 | CreateEntityType создаёт тип с valid schema | unit: TestCreateEntityType |
| F-AC-2 | ValidateMetadata отклоняет invalid metadata | unit: TestValidateMetadata_Invalid |
| F-AC-3 | gRPC API соответствует proto contract | contract: TestOntologyServiceContract |
```

### 4.3. AC Таска (пример)

```markdown
| # | Критерий | Тест |
| :--- | :--- | :--- |
| T-AC-1 | N-gram extractor находит повторяющиеся паттерны длины 3 | unit: TestNgramExtraction_3gram |
| T-AC-2 | Паттерн из 5+ повторений генерирует candidate | unit: TestPatternToCandidate |
| T-AC-3 | Дубликат (similarity > 0.9) не создаёт новый artifact | unit: TestDeduplication |
```

---

## 5. TDD Workflow (обязательный для каждого таска)

```
1. READ   task description + AC
2. RED    write failing test(s) → go test → FAIL
3. GREEN  minimal implementation → go test → PASS
4. REFACTOR (optional) → go test → PASS
5. INTEGRATION write integration test(s) if external deps → PASS
6. COMMIT test + implementation together
7. PR → CI gates (lint, coverage, contract) → merge
```

---

## 6. Оценки (Estimation)

| Size | Scope | Duration |
| :--- | :--- | :--- |
| **S** | 1-2 unit tests + minimal impl; no external deps | 0.5-1 day |
| **M** | 3-5 tests + impl + integration test; 1 external dep | 1-2 days |
| **L** | 5+ tests + impl + integration + contract; 2+ external deps | 2-3 days |

---

## 7. Статусы артефактов

| Status | Meaning |
| :--- | :--- |
| `Backlog` | Определён, DoR не выполнен |
| `Ready` | DoR выполнен, можно начинать |
| `In Progress` | TDD cycle started |
| `Done` | DoD выполнен, AC verified |
| `Blocked` | Зависимость не закрыта (указать blocker) |
