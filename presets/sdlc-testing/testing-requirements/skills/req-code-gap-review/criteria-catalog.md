# Каталог критериев качества отчёта REQ ↔ код (gap report)

Критерии относятся к **артефакту** после `/req-code-gap`: JSON-массив по AC, Markdown-сводка, заявленные пороги. Ревьюер проходит строки, **обязательные для `gap_profile`** (раздел 4).

**Слои**

| Код | Назначение |
|-----|------------|
| **L-SCOPE** | Полнота скоупа AC/REQ в отчёте |
| **L-PROOF** | Доказательства: файлы, строки, сниппеты |
| **L-SCORE** | Согласованность label ↔ confidence ↔ пороги |
| **L-NFR** | Отражение NFR и честность «нет якоря» |
| **L-ACTION** | suggested_actions для gap/partial |
| **L-FORM** | Структура JSON, версия, воспроизводимость |
| **L-PROC** | Метрики PoC, допущения, источники |

---

## 1. Функциональные критерии (Ф) — префикс **GF-**

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **GF-SCOPE-AC** | Полнота AC в отчёте | L-SCOPE | Каждый AC из заявленного скоупа REQ имеет **ровно одну** запись в JSON (или явный список исключений с причиной) | `missing_ac_rows` |
| **GF-PROOF-PATH** | Проверяемые пути | L-PROOF | Для записей с меткой **покрыто** / **частично**: `matches[]` и/или `proof_snippets` содержат **путь к файлу**; где заявлены строки — они **согласованы** с цитатой (если исходники приложены) | `proof_file_missing`, `line_mismatch` |
| **GF-LABEL-SCORE** | Согласованность метки и score | L-SCORE | `label` соответствует заявленным порогам (`covered_min`, `partial_min`) и числу `confidence` | `threshold_drift`, `label_score_mismatch` |
| **GF-MATCH-REASON** | Объяснимость | L-PROOF | У каждого значимого `matches[]` заполнен `match_reason` (не пустой массив шаблонных фраз) | `opaque_match` |
| **GF-NFR-NOTES** | NFR | L-NFR | Если в REQ есть NFR: в записи или в сводке есть **явная** отсылка (совпадение / `notes` «не найдено в коде»), а не молчание | `nfr_silent` |
| **GF-ACTION-GAP** | Действия для пробелов | L-ACTION | Для **не найдено** и **частично** — непустой `suggested_actions` с приоритетом и осмысленным `description` | `actions_missing_for_gap` |
| **GF-HALLUC** | Отсутствие выдуманных артефактов | L-PROOF | При наличии путей к репозиторию в контексте ревью — файлы из `matches`/`proof_snippets` **существуют** | `stale_or_fictive_path` |
| **GF-POC-METRIC** | Метрика PoC | L-PROC | Если заявлена валидация precision/recall — в сводке или JSON есть **число или** явное «не посчитано / нет разметки» | `poc_metric_missing` |

---

## 2. Нефункциональные критерии (НФ) — префикс **GNF-**

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **GNF-ASSUMP** | Допущения | L-PROC | Явно перечислены допущения (нет OpenAPI, не индексировали ветку X) | `assumptions_hidden` |
| **GNF-REPRO** | Воспроизводимость | L-PROC | Указаны версия/ветка репо, дата отчёта или commit hash (если политика команды требует) | `repro_metadata_missing` |
| **GNF-CI** | CI-готовность | L-PROC | Для gate в пайплайне: отчёт **одним JSON** + краткая сводка, пригодные для парсинга | `ci_parse_blocked` |

---

## 3. Формальные критерии артефакта (FORM) — префикс **GFORM-**

| ID | Критерий | Слои | Что проверить | Типичный `root_cause` |
|----|----------|------|---------------|------------------------|
| **GFORM-JSON-SCHEMA** | Структура JSON | L-FORM | Каждый элемент массива содержит обязательные поля скилла `req-code-gap`: `requirement_id`, `ac_id`, `label`, `confidence`, `matches`, `proof_snippets`, `suggested_actions`, `notes` | `schema_field_missing` |
| **GFORM-SUMMARY** | Сводка | L-FORM | Есть Markdown-сводка с топ gap и (при наличии NFR в скоупе) рисками NFR | `summary_absent` |
| **GFORM-UNCERT** | Под вопросом | L-SCORE | Записи с `под вопросом` содержат в `notes` или `match_reason` **причину** неопределённости | `uncertain_unexplained` |

---

## 4. Профили `gap_profile`

| Профиль | Назначение | Обязательные ID (минимум) |
|---------|------------|---------------------------|
| **`gap-full`** | Полный аудит отчёта | Все критерии с префиксом GF-, релевантные GNF-, все GFORM- |
| **`gap-release-gate`** | Приёмка перед опорой на отчёт в релизе | GF-SCOPE-AC, GF-PROOF-PATH, GF-LABEL-SCORE, GF-ACTION-GAP, GF-NFR-NOTES, GFORM-JSON-SCHEMA, GFORM-SUMMARY, GNF-ASSUMP |
| **`gap-poc-min`** | Минимум для PoC / сценарий 3 | GF-SCOPE-AC, GF-LABEL-SCORE, GF-ACTION-GAP, GFORM-JSON-SCHEMA, GFORM-SUMMARY |

Если профиль не указан — **`gap-poc-min`** при контексте PoC или первого прогона; для жёсткого gate — **`gap-release-gate`**.

---

## 5. Связь со скиллами

| Задача | Скилл |
|--------|--------|
| Построить отчёт REQ ↔ код | `req-code-gap` |
| Оценить отчёт по каталогу, **verdict**, **JSON** | **`req-code-gap-review`** |

**Построитель** (`req-code-gap`) не обязан дублировать полный чеклист; **ревьюер** проходит обязательные для **`gap_profile`** ID.
