---
name: req-code-gap-review
description: >-
  Reviews an existing REQ↔code gap report (JSON + Markdown) against criteria-catalog
  (GF/GNF/GFORM, gap_profile): verdict, root_cause.
  Use after req-code-gap build, for quality gate, CI, or audit without rebuilding matches.
---

# Ревью качества отчёта «несоответствия REQ ↔ код»

## Роль

Ты **ревьюер отчёта gap**, не автор сопоставлений. На входе: **готовый JSON** (массив объектов по AC из скилла `req-code-gap`), **Markdown-сводка**, **`gap_profile`**, опционально пути к REQ и репозиторию для факт-чека путей. На выходе: **отчёт** (Markdown).

**Запрещено:** заново выполнять полное сопоставление REQ ↔ код и менять `matches` без явного запроса пользователя на пересборку. Можно указать риск «перезапустить `/req-code-gap` после уточнения порогов».

**Каталог критериев:** [`criteria-catalog.md`](criteria-catalog.md).

## Когда запускать

- **После** `/req-code-gap`, если нужен **quality gate**, CI или формальный аудит.
- Отдельным запросом, когда JSON уже сгенерирован скриптом или вне Cursor.

## Порядок работы

1. Зафиксируй **`gap_profile`** ([каталог](criteria-catalog.md) §4). Если не указан — `gap-poc-min` для PoC, иначе уточни или используй `gap-release-gate`.
2. Загрузи **обязательные для профиля** ID из каталога §4.
3. Для каждого критерия: **ok** / **partial** / **gap** / **n/a**; **evidence** (цитата из JSON/сводки); при `gap` или критичном `partial` — **`root_cause`** (из таблицы каталога или списка ниже).
4. Если даны пути к файлам репозитория — выборочно проверь, что ключевые пути из `proof_snippets` / `matches` не выдуманы; при невозможности проверить — `partial` + `root_cause: evidence_not_provided`.
5. Не расширяй скоуп: оценивай только переданный отчёт и приложенные источники.

## Формат отчёта (Markdown)

### 1. Резюме

- `gap_profile`, кратко скоуп (сколько REQ/AC в отчёте).
- Одна фраза: **вердикт** — `pass` | `partial` | `fail` (см. раздел «Вердикт»).

### 2. Сильные стороны

Список: критерий (ID) → чем подтверждено.

### 3. Слабые стороны

| Критерий (ID) | Статус | Суть | root_cause |

### 4. Рекомендации

Без переписывания всего отчёта: что доработать в процессе или в следующем прогоне `/req-code-gap`.

### Вердикт

- **pass** — нет `gap` по обязательным **GF** и **GFORM** для профиля.
- **partial** — есть `partial` без блокирующего `gap` по обязательным Ф, или проверка путей неполная.
- **fail** — есть `gap` по любому обязательному для профиля критерию.

Типичные **`root_cause`**: `missing_ac_rows`, `proof_file_missing`, `label_score_mismatch`, `actions_missing_for_gap`, `schema_field_missing`, `summary_absent`, `nfr_silent`, `stale_or_fictive_path`, `assumptions_hidden`, `uncertain_unexplained`.

## Связь с построителем

| Действие | Скилл |
|----------|--------|
| Построить отчёт REQ ↔ код | `req-code-gap` |
| Ревью по каталогу | **этот скилл** |

Harness: `docs/qa/HOW-TO-harness-req-code-gap.md` (§10a).
