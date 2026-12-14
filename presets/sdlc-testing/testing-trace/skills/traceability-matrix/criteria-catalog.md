# Каталог критериев качества матрицы трассировки (RTM)

Критерии относятся к **артефакту RTM** (таблицы, отчёты, машинные выгрузки) и к **процессу** её построения и сопровождения. Ревьюер / агент проходит строки, релевантные **`rtm_profile`** (раздел 4).

**Слои** (куда относится замечание):

| Код | Назначение |
|-----|------------|
| **L-COV** | Покрытие, %, пороги приёмки матрицы |
| **L-TR** | Связи REQ↔TC, двусторонность, гранулярность, зависимости |
| **L-ATTR** | Статусы, типы теста, приоритет, owner, даты |
| **L-ART** | Ссылки на REQ, TC, задачи, баги, релизы |
| **L-CALC** | Агрегаты, метрики, воспроизводимость расчётов |
| **L-TOOL** | Инструмент, производительность, UX, CI-валидация |
| **L-GOV** | Версии, аудит, доступ, retention, конфиденциальность |

**В отчёте ревью RTM** (для людей) — **полное название слоя**, не код `L-*`:

| Код (внутренний проход) | Полное название в отчёте |
|-------------------------|---------------------------|
| L-COV | Покрытие и пороги приёмки |
| L-TR | Связи требований и тестов |
| L-ATTR | Статусы и атрибуты пар |
| L-ART | Ссылки на артефакты |
| L-CALC | Метрики и расчёты |
| L-TOOL | Инструмент и CI |
| L-GOV | Версионирование и аудит |

---

## 1. Функциональные критерии (Ф)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **TF-COVER** | Полнота покрытия | L-COV | Каждое REQ в скоупе имеет ≥0 связей с TC; явно указан **% покрытия** (например 100% / 95%) по правилам скоупа | `coverage_percent_missing` |
| **TF-BIDIR** | Двусторонняя трассируемость | L-TR | Для каждого REQ — связанные TC; для каждого TC в матрице — связанные REQ (forward + backward) | `one_way_trace_only` |
| **TF-LINK-CLR** | Ясность связей | L-TR, L-ATTR | У связи REQ–TC указано **назначение**: позитив / негатив / интеграционный / регрессионный (или эквивалент в колонках) | `link_purpose_unstated` |
| **TF-ACCURACY** | Точность соответствия | L-TR | TC покрывают **AC и ожидаемое поведение** REQ, а не только общие шаги без проверки смысла | `weak_trace_shallow_steps` |
| **TF-GRAN** | Гранулярность | L-TR | Связи на уровне **атомарного** REQ / user story / requirement ID, а не только эпик без раскрытия | `epic_only_no_atomic` |
| **TF-ATTR** | Атрибуты пары REQ–test | L-ATTR | Для пары (или для строки REQ + столбца TC): **coverage status** (Not Covered / Covered / Partially Covered), **тип теста**, **приоритет теста**, **owner** — где применимо по шаблону | `pair_attributes_incomplete` |
| **TF-ART-LINKS** | Трассируемость к артефактам | L-ART | Рабочие ссылки или однозначные ID на REQ, TC, задачи разработки, баги, релизы | `artifact_link_missing` |
| **TF-TESTABLE-REQ** | Тестируемость требований | L-COV | В матрицу включены только **проверяемые** REQ; непроверяемые **исключены с пометкой** и планом (defer / аналитика) | `untestable_req_in_matrix` |
| **TF-DEPS** | Учёт зависимостей | L-TR | Связи/строки отражают **блокирующие/условные** зависимости REQ, видны цепочки влияния на покрытие | `dependency_invisible` |
| **TF-ACCEPT-RTM** | Критерии приёмки матрицы | L-COV | Заданы **минимальные пороги** (например >95% для критичных REQ, отдельно для модуля/релиза) и сверка с фактом | `acceptance_thresholds_missing` |
| **TF-FRESH** | Актуальность | L-GOV | **Дата** последнего обновления матрицы, **автор/ответственный** за изменение | `stale_or_ownerless` |
| **TF-REPRO** | Воспроизводимость | L-TR | От ячейки/строки можно перейти к **конкретным шагам и ОР** TC (ссылка на файл, якорь, ID шага) | `no_path_to_steps` |

---

## 2. Нефункциональные критерии (НФ)

Применяй строку как **n/a** только если артефакт RTM **явно вне** этого класса (например нет чувствительных данных — кратко «NFR не применимо»).

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **TNF-DATA-INT** | Целостность данных | L-ART, L-CALC | Нет **битых** ссылок; **уникальность** ID REQ/TC в скоупе; нет дубликатов строк одной пары без обоснования | `broken_or_duplicate_ids` |
| **TNF-ACCESS** | Доступность и права | L-GOV | Роли чтение/правка для стейкхолдеров согласованы с политикой | `access_model_undefined` |
| **TNF-PERF** | Производительность | L-TOOL | При заявленных **X** REQ и **Y** TC инструмент/таблица остаётся пригодной (время открытия, пересчёт) | `volume_performance_untested` |
| **TNF-SCALE** | Масштабируемость | L-TOOL | Возможность роста: новые поля, типы тестов, тысячи записей без поломки шаблона | `schema_rigid` |
| **TNF-RELIABLE** | Надёжность и устойчивость | L-GOV | Данные сохраняются; **backup**; восстановление после сбоя | `no_backup_policy` |
| **TNF-TRANSP** | Прозрачность расчётов | L-CALC | **Coverage %**, aggregate scores **объяснены** (формула, знаменатель) и воспроизводимы | `opaque_metrics` |
| **TNF-INTEG** | Интеграция с инструментами | L-TOOL | Синхронизация с трекером REQ, TMS, CI/CD (API, импорт/экспорт) по необходимости проекта | `integration_not_specified` |
| **TNF-AUTO-VAL** | Автоматизируемая валидация | L-TOOL | Линтеры/скрипты/CI на необработанные REQ, битые ссылки, дубли пар | `no_ci_gates` |
| **TNF-AUDIT** | Логирование и аудит | L-GOV | История изменений связей и статусов: **кто**, **когда**, **почему** | `change_history_absent` |
| **TNF-PRIV** | Конфиденциальность | L-GOV | Чувствительные данные в матрице — шифрование/ACL по политике | `pii_uncontrolled` |
| **TNF-UX** | Юзабилити | L-TOOL | Фильтры по статусу, приоритету, owner; поиск | `ux_filters_missing` |
| **TNF-RETENTION** | Retention / архивирование | L-GOV | Политика хранения **версий** матрицы и исторических связей | `retention_unspecified` |
| **TNF-REPORT-ACC** | Точность отчётности | L-CALC | Агрегаты по модулю/релизу/приоритету **корректны** и обновляются в согласованный момент | `stale_or_wrong_aggregate` |

---

## 3. Формальные критерии артефакта «матрица» (FORM)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **TFORM-STRUCT** | Структура шаблона | L-ATTR | Стандартные поля: requirement ID, title, **acceptance criteria ref**, test ID, test title, **test type**, **test owner**, **coverage status**, **last tested date**, **result**, **comments** (или явное сопоставление колонок проекта) | `column_set_incomplete` |
| **TFORM-UNIFORM** | Единообразие | L-ART | Формат ID и полей соответствует **корпоративному шаблону / glossary** | `id_format_drift` |
| **TFORM-MEAS** | Измеримость | L-CALC | Метрики (**coverage %**, gap count, risk-weighted coverage) **числом** и с определением | `metrics_undefined` |
| **TFORM-VER** | Версионность и статус | L-GOV | Версия матрицы, дата, автор(ы), статус **draft / approved / archived** | `version_status_missing` |
| **TFORM-NODUP** | Отсутствие дубликатов | L-TR | Нет дублирующих **записей связи** REQ–TC без merge-правила | `duplicate_link_rows` |
| **TFORM-LINK-VAL** | Валидация ссылок | L-ART | Все ссылки на REQ/TC **валидны и доступны** на момент отчёта | `stale_link` |
| **TFORM-RATIONALE** | Rationale для незакрытого покрытия | L-COV | Для Gap / Partial — **причина** и **план** (тест в разработке, REQ deferred, …) | `gap_without_plan` |
| **TFORM-Q-DATA** | Качество заполнения | L-ATTR | Минимальный обязательный набор: owner, coverage status, last tested date (по политике) заполнены | `mandatory_cells_empty` |
| **TFORM-DEFECT** | Трассируемость до дефектов | L-ART | Для TC с **fail** — ссылка на **баг** и статус решения (если в скоупе матрицы учитываются прогоны) | `fail_without_bug_link` |

---

## 4. Профили `rtm_profile`

| Профиль | Назначение | Обязательные ID (минимум) |
|---------|------------|---------------------------|
| **`rtm-full`** | Полный аудит RTM и процесса | Все **Ф**, релевантные **НФ**, все **FORM** |
| **`rtm-release-gate`** | Приёмка перед релизом | TF-COVER, TF-BIDIR, TF-ACCURACY, TF-ACCEPT-RTM, TF-TESTABLE-REQ, TFORM-STRUCT, TFORM-VER, TFORM-RATIONALE, TNF-REPORT-ACC, TNF-DATA-INT |
| **`rtm-scenario-3-min`** | Сценарий 3 (REQ+код, TC уже есть) в compliance | TF-COVER, TF-BIDIR, TF-ACCURACY, TF-GRAN, TF-ATTR, TF-ART-LINKS, TF-ACCEPT-RTM, TFORM-STRUCT, TFORM-LINK-VAL, TNF-DATA-INT, TNF-REPORT-ACC |
| **`rtm-tooling-ci`** | Инструмент и автопроверки | TNF-INTEG, TNF-AUTO-VAL, TNF-PERF, TNF-SCALE, TNF-AUDIT, TFORM-NODUP |
| **`rtm-governance`** | Доступ, аудит, retention, ПДн | TNF-ACCESS, TNF-AUDIT, TNF-RETENTION, TNF-PRIV, TNF-RELIABLE, TF-FRESH |
| **`rtm-req-checklist-min`** | Матрица **REQ ↔ пункты чек-листа** (`CL-*.md`) до появления `TC-*.md` | TF-COVER, TF-BIDIR, TF-ACCURACY, TF-GRAN, TF-ART-LINKS, TF-ACCEPT-RTM, TFORM-STRUCT, TFORM-LINK-VAL, TNF-DATA-INT, TNF-REPORT-ACC |

Если профиль не указан — **`rtm-scenario-3-min`** при запросе матрицы в контексте сценария 3 проекта; иначе **`rtm-release-gate`** для отчёта о покрытии релиза; для глубокого аудита — **`rtm-full`**. Для матрицы **REQ↔CL** без TC — по умолчанию **`rtm-req-checklist-min`**.

---

## 5. Соответствие раннему «временному минимуму» (RTM-T-*)

Для обратной совместимости с чеклистами в **SKILL.md**:

| Старый ID | Новый основной ID |
|-----------|-------------------|
| RTM-T-01 | TF-COVER + TFORM-STRUCT (скоуп) |
| RTM-T-02 | TF-ACCURACY |
| RTM-T-03 | TFORM-RATIONALE |
| RTM-T-04 | TF-BIDIR (орфаны TC) |
| RTM-T-05 | TFORM-NODUP + дубли в содержании TF-ACCURACY |
| RTM-T-06 | отдельный блок «Расхождения» в SKILL; формально **TF-ACCURACY** + комментарий |

---

## 6. Связь со скиллами

| Задача | Скилл |
|--------|--------|
| Построить RTM (сводка, пробелы, дубли, орфаны; матрица — **Приложение 1**) | `traceability-matrix` — шаблон [`template_traceability_matrix_report.md`](template_traceability_matrix_report.md) |
| Оценить RTM по этому каталогу, **verdict** (Markdown) | **`traceability-matrix-review`** — шаблон [`../traceability-matrix-review/template_traceability_matrix_review_report.md`](../traceability-matrix-review/template_traceability_matrix_review_report.md) |
| Авторинг `CL-*.md` | `checklist-author` |
| Ревью чек-листа перед матрицей / TC | `checklist-quality-review` |

**Построитель:** фокус на артефактах §1–5 в своём SKILL; каталог — как ориентир при построении.

**Ревьюер:** полный проход по обязательным для **`rtm_profile`** ID (внутренне); **отчёт для людей** — по [`../traceability-matrix-review/SKILL.md`](../traceability-matrix-review/SKILL.md) и шаблону ревью, **без JSON**.

---

## 7. Режим REQ ↔ чек-листы (интерпретация критериев)

Если артефакт — матрица **REQ × пункты `CL-*`**, а не **REQ × `TC-*`**:

- Критерии с упоминанием **тест-кейса** / **TC** применяй к **пункту чек-листа** как к атомарной проверяемой единице: наличие **шагов и pass-критерия** в тексте пункта, ссылка на REQ, отсутствие дублирования смысла между пунктами.
- **TF-REPRO** («перейти к шагам и ОР TC»): для CL достаточно **однозначной ссылки** на файл `CL-*.md` и ID пункта (якорь заголовка).
- **TF-ACCURACY**: пункт **содержательно** покрывает AC/формулировку REQ, а не только общие слова без критерия pass.
