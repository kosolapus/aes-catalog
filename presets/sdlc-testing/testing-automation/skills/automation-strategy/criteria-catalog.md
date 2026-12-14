# Каталог критериев качества артефакта «стратегия автоматизации»

Критерии для **документа стратегии автоматизации** и описываемого процесса. Специфика: **платформа с LLM (чёрный ящик)**, автоматизация **релевантности/качества ответов** и инфраструктурных проверок; исполнитель — **функциональный тестировщик с ИИ-помощником**; **финальное утверждение оценок и допуска — QA**.

**Слои** (для замечаний при ревью):

| Код | Назначение |
|-----|------------|
| **L-SCOPE** | Цели автоматизации, охват сценариев, in/out of scope |
| **L-LLM-EVAL** | Метрики качества ответов, oracle, релевантность, hallucination |
| **L-DATA** | Golden datasets, ground truth, синтетика, версии датасетов |
| **L-PROC** | Аннотация, пилот/калибровка, эскалация, жизненный цикл suites |
| **L-AI** | ИИ в генерации/оценке автотестов, human-in-the-loop |
| **L-RACI** | Роли, права, sign-off |
| **L-CI** | CI/CD, canary/A/B, ML-tracking, триггеры |
| **L-METRICS** | Пороги, отчёты, дашборды, качество самих автопроверок |
| **L-GOV** | Версионирование тест↔модель↔dataset, трассируемость, формальность |

Статус по строке: **ok** | **partial** | **gap** | **n/a** (с кратким обоснованием).

---

## 1. Функциональные критерии (Ф)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|-----------|------|---------------|------------------------|
| **AF-GOAL** | Цель автоматизации | L-SCOPE | Явно: валидация релевантности LLM, регресс качества, мониторинг деградации, latency под нагрузкой (что из этого в scope) | `automation_goal_vague_or_generic` |
| **AF-COV** | Области покрытия | L-SCOPE | Перечислены автоматизируемые сценарии: smoke, regression, accuracy/precision/recall/F1, relevance ranking, hallucination, prompt-robustness, edge-cases, safety filters — по релевантности | `llm_coverage_types_missing` |
| **AF-QUAL-MET** | Критерии оценки ответов | L-LLM-EVAL, L-METRICS | По категориям тестов: метрики и пороги (relevance ≥ X, BLEU/ROUGE/embedding cosine, human agreement ≥ Z) | `answer_quality_thresholds_missing` |
| **AF-HITL** | Human-in-the-loop | L-AI, L-RACI | Когда обязательна финальная проверка QA: низкая уверенность, спорные оценки, safety/ethics | `qa_hitl_rules_absent` |
| **AF-GOLDEN** | Эталонные данные | L-DATA | Golden datasets, ground truth, тестовые запросы, негативы; синтетика и анонимизация | `golden_data_policy_missing` |
| **AF-ANNOT** | Аннотация и валидация | L-PROC | Правила создания/ревью аннотаций; blinded review; inter-annotator agreement | `annotation_process_undefined` |
| **AF-RELEVANCE** | Подход к релевантности | L-LLM-EVAL | Автоматические методы (embedding similarity, rank-correlation, пороги) + когда human-label | `relevance_method_not_specified` |
| **AF-EDGE-RESP** | Нестандартные ответы | L-LLM-EVAL | Нет ответа, отказ, ПДн в генерации — ожидаемое поведение и проверки | `edge_response_oracle_missing` |
| **AF-BB-ORACLE** | Чёрный ящик | L-LLM-EVAL | Inputs (prompts), expected behaviour (инварианты), oracle (heuristic, model-agnostic, ensemble) | `black_box_test_model_undefined` |
| **AF-DATA-MGMT** | Управление данными ИИ | L-DATA | Версии датасетов, seed, контроль дрейфа данных, детерминизация где возможно | `dataset_versioning_missing` |
| **AF-CANARY** | A/B и Canary | L-CI | Правила автотестов при rollout моделей; критерии accept/rollback | `canary_ab_rules_missing` |
| **AF-AUTO-QUAL** | Метрики качества автопроверок | L-METRICS | TP/FP автоматической релевантности vs human; precision hallucination detector; стабильность во времени | `auto_evaluator_quality_unmeasured` |
| **AF-TRACE** | Трассируемость | L-GOV | Связь результатов с релизом, моделью, датасетом, ticket, owner | `automation_traceability_weak` |
| **AF-ACCEPT** | Acceptance criteria автоматизации | L-SCOPE, L-METRICS | Что считается успешной автоматизацией (доля сценариев, F1 vs human labels) | `automation_acceptance_criteria_missing` |
| **AF-ESCAL** | План эскалации | L-PROC | При падении метрик: alerting, triage, rollback triggers | `metric_degradation_playbook_missing` |
| **AF-RACI** | Права и роли | L-RACI | Кто запускает/редактирует сценарии; кто утверждает ИИ-оценку; финальное решение QA | `automation_raci_missing` |
| **AF-INTEG** | Интеграция с инструментами | L-CI | CI/CD, мониторинг, ML-tracking (версии моделей, метаданные) | `toolchain_integration_unspecified` |
| **AF-VERSION** | Версионирование | L-GOV | Связка версия тестов ↔ модель ↔ dataset | `test_model_dataset_version_unlinked` |
| **AF-REPORT** | Репорты и дашборды | L-METRICS | Формат по relevance, latency, regression drift; периодичность и аудитория | `reporting_insufficient` |
| **AF-PILOT** | Пилот и калибровка | L-PROC | Этапы калибровки автоматических метрик на подмножестве с human validation | `calibration_phases_missing` |
| **AF-TOOLS** | Инструментарий и уровни | L-SCOPE, L-CI | RF/Playwright/скрипты; smoke/regress/integration/e2e; владелец suite, триггер, отчёт | `classic_automation_skeleton_only` |
| **AF-LIFECYCLE** | Жизненный цикл suites | L-PROC | Add / Maintain / Retire — правила | `suite_lifecycle_placeholders` |
| **AF-RUN** | Модель запуска | L-CI | on-demand, scheduled, pre-release; привязка к веткам/релизам | `run_triggers_vague` |
| **AF-AI-ASSIST** | ИИ в автоматизации | L-AI | generation, refactoring, failure analysis, maintenance + валидация QA | `ai_in_automation_without_validation` |

---

## 2. Нефункциональные критерии (НФ)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|-----------|------|---------------|------------------------|
| **ANF-REPRO** | Надёжность и воспроизводимость | L-LLM-EVAL, L-DATA | Стабильные результаты при тех же версиях модели/датасета/окружения | `reproducibility_unaddressed` |
| **ANF-ACCURACY** | Точность автоматической оценки | L-METRICS | Целевые precision/recall/F1 vs human labels (напр. precision ≥ 0.9 для hallucination detector) | `evaluator_accuracy_thresholds_missing` |
| **ANF-DRIFT** | Чувствительность к дрейфу | L-METRICS, L-LLM-EVAL | Детекция degradation метрик; пороговые алерты | `quality_drift_detection_missing` |
| **ANF-PERF** | Производительность тестов | L-CI | Время smoke и полного набора; SLA прогона | `test_execution_sla_unspecified` |
| **ANF-FLAKY** | Flaky автотесты | L-CI | Политика flaky для детерминированных проверок (не путать с недетерминизмом LLM) | `flaky_policy_missing` |
| **ANF-MAINT** | Поддерживаемость | L-PROC | Дубли, устаревание промптов в автонаборе, ревью качества спеков | `maintainability_not_addressed` |

---

## 3. Формальные критерии (FORM)

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|-----------|------|---------------|------------------------|
| **AFORM-STRUCT** | Структура документа | L-GOV | Цели, инструменты, уровни, LLM-блок, CI, данные, роли, метрики | `document_skeleton_incomplete` |
| **AFORM-MEAS** | Измеримость | L-METRICS | Числовые пороги или явные «TBD с владельцем» | `thresholds_vague` |
| **AFORM-VER** | Версия и changelog | L-GOV | Версия, дата, автор, история изменений | `version_history_missing` |
| **AFORM-LINKS** | Связь с test strategy / load | L-GOV | Ссылки на test-strategy, load-testing, architecture | `cross_doc_links_missing` |
| **AFORM-VAL** | Ревью стратегии | L-GOV | Каденс пересмотра документа | `strategy_review_cadence_missing` |

---

## 4. Профили `automation_strategy_review_profile`

| Профиль | Когда использовать | Обязательные ID (минимум) |
|---------|---------------------|---------------------------|
| **`auto-strategy-min`** | Быстрый просмотр черновика | **AF-GOAL**, **AF-TOOLS**, **AF-RUN**, **AFORM-STRUCT**, **AFORM-VER** |
| **`auto-strategy-platform`** | Платформа без акцента на LLM-метриках | **auto-strategy-min** + **AF-LIFECYCLE**, **AF-INTEG**, **AF-RACI**, **ANF-PERF**, **ANF-FLAKY** |
| **`auto-strategy-llm-heavy`** | **Default для AI-Unit** — LLM black-box + автооценка | Все **Ф** кроме опционально **AF-ANNOT** если нет human labels; все **НФ**; **AFORM-MEAS**, **AFORM-LINKS** |
| **`auto-strategy-full`** | Полный аудит | Все **Ф**, **НФ**, **FORM** |

Если профиль не указан — **`auto-strategy-llm-heavy`**.

---

## 5. Связь с тестовой стратегией

- Ручная/гибридная проверка LLM: `alternative_testing_strategy.md` или `docs/qa/test-strategy` в продуктовом репо.
- Нагрузка: `docs/qa/load-testing.md`.
- Ревью качества Playwright-спеков: скилл `autotest-quality-review`.
