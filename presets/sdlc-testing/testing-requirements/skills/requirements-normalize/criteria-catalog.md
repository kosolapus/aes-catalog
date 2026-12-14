# Каталог критериев: задача «Нормализация требований» (Ф / НФ / формальный артефакт)

Критерии относятся к **процессу и результату** приведения внешних/сырых требований к **единому шаблону**, глоссарию и проверяемым AC. Не путать с **нормализацией тест-кейсов** (`tc-normalize-prioritize`).

## Слои предметной области

| Код | Назначение |
|-----|------------|
| **L-GOAL** | Зачем нормализуем (дубли, трассировка, тестирование) |
| **L-TPL** | Шаблон полей, порядок секций, типы данных |
| **L-TERM** | Glossary, стиль языка, единицы |
| **L-CLASS** | Классификация FR vs NFR, декомпозиция эпиков |
| **L-SEM** | Семантика, противоречия с бизнес-правилами |
| **L-TRACE** | Ссылки на источники, задачи, TC |
| **L-GOV** | Версионирование, верификация, метрики, аудит |
| **L-TOOL** | CI-валидация, импорт/экспорт, скрипты |
| **L-SEC** | Права, ПДн, backup |

---

## 1. Функциональные критерии (Ф)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **RF-GOAL** | Цель нормализации сформулирована | L-GOAL | Снижение дублей, единая структура, трассировка, вход в тест-дизайн | `normalization_purpose_unclear` |
| **RF-TEMPLATE** | Единый шаблон/формат определён | L-TPL | ID, заголовок, описание, pre/post, AC, priority, estimate, owner, dependencies | `template_not_documented` |
| **RF-STRUCT** | Структура: одинаковые поля и порядок | L-TPL | Все REQ в одном каркасе секций | `structural_drift` |
| **RF-GLOSS** | Glossary и применение терминов | L-TERM | Список терминов; отклонения от словаря в текстах | `glossary_missing_or_unused` |
| **RF-STYLE** | Язык и стиль | L-TERM | Короткие фразы, активный залог; без лишних модальных глаголов; единицы измерения | `style_guide_absent` |
| **RF-FRNFR** | Разделение функциональных и нефункциональных | L-CLASS | Явный тип/тег FR vs NFR | `type_unclassified` |
| **RF-DECOMP** | Декомпозиция эпиков | L-CLASS | Атомарные проверяемые элементы | `epic_not_split` |
| **RF-DEDUP** | Уникальность и слияние дубликатов | L-SEM, L-TPL | Правила обнаружения дубля; merge vs reject | `dedup_rules_missing` |
| **RF-SEMVAL** | Валидация семантики | L-SEM | Логические противоречия, несоответствие бизнес-правилам | `semantic_conflict_unresolved` |
| **RF-REQATTR** | Обязательные атрибуты заданы перечнем | L-TPL | Список must-fill полей (AC, owner, priority, …) | `mandatory_fields_undefined` |
| **RF-TESTABLE** | Проверяемость: тестируемые AC | L-TPL, L-SEM | У каждого REQ есть конкретные AC | `ac_vague_or_missing` |
| **RF-TRACE** | Трассируемость к источникам и TC/задачам | L-TRACE | Бриф, истории, регламенты; ссылки рабочие | `upstream_link_missing` |
| **RF-DEPS** | Зависимости и ограничения | L-TRACE | Входящие/исходящие; внутренние/внешние | `dependency_fields_empty` |
| **RF-VERPOL** | Правила версионирования | L-GOV | Версия документа/REQ; комментарий к изменению | `versioning_ad_hoc` |
| **RF-VERIFY** | Процесс верификации нормализации | L-GOV | Шаги review/approve; ответственные | `verification_process_missing` |
| **RF-METRICS** | Метрики успеха нормализации | L-GOV | % по шаблону, число дублей, время поиска REQ и т.д. | `success_metrics_not_defined` |
| **RF-AUTO** | Автоматизируемость проверки шаблона | L-TOOL | CI, скрипты, схема JSON/YAML, линтер | `no_machine_validation` |
| **RF-CHANGELOG** | Аудит изменений при нормализации | L-GOV | Автор, причина, diff | `change_audit_gap` |

---

## 2. Нефункциональные критерии (НФ)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **NNF-PERF** | Производительность процесса | L-GOV | Целевое время на REQ или пакет | `norm_time_unbounded` |
| **NNF-SCALE** | Масштабируемость | L-TOOL, L-GOV | Лимит N тыс. записей; стратегия пакетов | `process_breaks_at_volume` |
| **NNF-RELIABLE** | Надёжность / повторяемость | L-TOOL | Одинаковый вход → тот же нормализованный каркас | `non_idempotent_transform` |
| **NNF-ACCESS** | Доступность хранилища для стейкхолдеров | L-SEC | SLA чтения/поиска | `stakeholder_access_unclear` |
| **NNF-INTEG** | Интеграция с инструментами | L-TOOL | Jira/Confluence/Wiki/CSV/API | `export_import_gap` |
| **NNF-SEC** | Безопасность доступа | L-SEC | Роли edit/approve/view | `acl_not_mapped` |
| **NNF-PROC-TEST** | Тестируемость процесса | L-TOOL | Автопроверки шаблона, тесты скриптов | `pipeline_checks_absent` |
| **NNF-MAINT** | Поддерживаемость шаблона и правил | L-TPL, L-TOOL | Владелец шаблона; простота смены правил | `template_owner_missing` |
| **NNF-UX** | Юзабилити редактирования/просмотра | L-TOOL | Трение при массовом редактировании | `ux_friction_unassessed` |
| **NNF-AUDIT** | Логирование и аудит | L-GOV, L-SEC | История правок, retention | `audit_retention_unspecified` |
| **NNF-COMP** | Соответствие регламентам | L-SEC | Корпоративные стандарты, внешние нормы | `compliance_not_checked` |
| **NNF-PRIV** | Конфиденциальность | L-SEC | Политика для чувствительных полей | `pii_in_uncontrolled_docs` |
| **NNF-DATAVAL** | Валидация данных полей | L-TOOL | Даты, enum, форматы ссылок | `validators_missing` |
| **NNF-BACKUP** | Резервное копирование артефактов | L-SEC, L-TOOL | Политика backup/restore | `backup_policy_absent` |

---

## 3. Формальные критерии артефакта после нормализации (FORM)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **RNFORM-COMPLETE** | Полнота обязательных полей | L-TPL | Все must-fill заполнены | `required_field_empty` |
| **RNFORM-FORMAT** | Корректность формата шаблона | L-TPL | Структура, типы, max length | `schema_violation` |
| **RNFORM-UNAMB** | Однозначность формулировок | L-TERM | Нет терминов вне glossary без определения | `ambiguous_term` |
| **RNFORM-NODUP** | Отсутствие дубликатов после дедупа | L-SEM | Один REQ-ID — одна запись смысла | `duplicate_survives` |
| **RNFORM-MEAS** | Измеримость числовых/булевых полей | L-TPL | Стандартизованные типы и единицы | `inconsistent_units` |
| **RNFORM-TRACEOK** | Трассируемость: ссылки валидны | L-TRACE | HTTP 200 / известный ID в трекере | `broken_reference` |
| **RNFORM-VERSTAT** | Версия и статус | L-GOV | draft / approved / archived | `status_missing` |
| **RNFORM-RATIONALE** | Документированное обоснование ключевых правок | L-GOV | Краткий rationale при смене смысла | `rationale_not_recorded` |
| **RNFORM-ACOK** | AC конкретны и тестируемы | L-TPL | Given/When/Then или проверяемый чеклист | `ac_not_testable` |
| **RNFORM-META** | Метаданные | L-GOV | author, date, reviewer, tags | `metadata_incomplete` |

---

## 4. Профили `req_normalize_profile`

| Профиль | Назначение | Акцент ID |
|---------|------------|-----------|
| **`norm-process-audit`** | Зрелость процесса и инструментов нормализации | RF-GOAL, RF-TEMPLATE, RF-VERIFY, RF-METRICS, RF-AUTO, RF-CHANGELOG + блок **NNF-*** и ожидания к **RNFORM-*** как целевому состоянию |
| **`norm-batch-ingest`** | Нормализация **конкретного** набора входных требований под шаблон | RF-TEMPLATE, RF-STRUCT, RF-GLOSS, RF-REQATTR, RF-TESTABLE, RF-TRACE, RF-DEPS, RF-DEDUP, RF-DECOMP, RF-FRNFR + RNFORM-* |
| **`norm-governance`** | Версии, аудит, права, backup, compliance | RF-VERPOL, RF-VERIFY, RF-CHANGELOG, NNF-SEC, NNF-AUDIT, NNF-BACKUP, NNF-COMP, NNF-PRIV |
| **`norm-automation-ready`** | Готовность к CI/схеме/линтерам | RF-AUTO, NNF-PROC-TEST, NNF-DATAVAL, NNF-INTEG |

Если профиль не указан и есть **список требований** — по умолчанию **`norm-batch-ingest`**. Если только описание процесса — **`norm-process-audit`**.

---

## 5. Связь с другими harness

| Действие | Скилл / документ |
|----------|------------------|
| Проверка содержания и пробелов ТЗ | `requirements-review` |
| Ранжирование беклога | `requirements-prioritize` |
| Нормализация **тест-кейсов** | `tc-normalize-prioritize` |
| Генерация TC после стабильных REQ | `testcase-generation` |

Рекомендуемый порядок для «сырых» требований с проекта: **review → (prioritize) → normalize requirements → testcase-generation**.
