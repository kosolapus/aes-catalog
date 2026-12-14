---
name: req-code-gap
description: >-
  Maps normalized requirements (user stories, AC, NFR) to code and Playwright spec artifacts
  without requiring TC-*.md: labels (covered/partial/not found/questionable), confidence, proof
  snippets, suggested actions and optional Playwright skeletons. Use after requirements
  prioritize+normalize; Playwright signals via CLI and static file reads (avoid MCP browser for bulk).
  Use for REQ↔code gap analysis, compliance-oriented trace hints, PoC coverage vs implementation.
---

# Несоответствия требований ↔ код (без матрицы REQ↔TC)

## Назначение

На основе **структурированных требований** (после `/requirements-prioritize` и `/requirements-normalize`, желательно после `/requirements-review`) и **исходников репозитория** построить отчёт: для каждого **AC** (и при необходимости NFR) — **метка соответствия реализации**, **численная уверенность**, **доказательства** (файл, строка, цитата), **список совпавших артефактов** (маршруты, модули, **тексты** Playwright-спеков) и **рекомендуемые действия** (ручное ревью, тикет, скелет теста).

Это **не** замена `traceability-matrix` по `TC-*.md` и **не** отменяет этапы B/C из `docs/qa/HOW-TO-harness-sdlc.md`.

Перед работой **прочитай этот файл целиком** и `docs/qa/HOW-TO-harness-req-code-gap.md`.

## Вход (уточни, если не дано)

1. **Пути к REQ**: YAML/Markdown с `id`, `acceptance_criteria[]` (`id`, `text`, опционально pre/post), `nfr`, `tags`, `action`/`object` при наличии.
2. **Корень кода**: backend/frontend (или несколько roots).
3. **Playwright**: каталог с `*.spec.ts` / `*.spec.js` (например `playwright/tests`); опционально путь к последнему JSON-отчёту прогона.
4. **Скоуп**: релиз / фича / модуль (чтобы ограничить файлы).
5. **Пороги** (если не заданы — defaults ниже): `covered_min=0.8`, `partial_min=0.5`.

## Сбор артефактов кода и тестов (без MCP-браузера)

1. **Статический обход репозитория**: чтение файлов, `grep`/`rg` по типовым паттернам маршрутов (`router.`, `@Get`, `app.get`, OpenAPI `paths` и т.д. — по стеку проекта).
2. **Playwright CLI** (из каталога с `package.json`, где установлен `@playwright/test`):
   - `npx playwright test --list` — полный список тестов;
   - `npx playwright test --list --grep "<pattern>"` — фильтр по ключевым словам из AC.
3. **Парсинг спеков**: из каждого релевантного файла извлечь `describe`/`it` заголовки, `page.goto('...')`, типовые действия (`click`, `fill`, `expect`), **строковые** селекторы и URL.

Не используй MCP-браузер как **основной** источник данных для этой задачи (дорого по токенам); точечный ручной просмотр — по явной просьбе пользователя.

## Сопоставление

### Символический слой (высокий вес при совпадении)

- Совпадение **URL/маршрута** из AC/примеров с литералом в коде или `goto`.
- Совпадение **имён** сущностей (`export`, `csv`, `report_viewer`) с идентификаторами, путями файлов, строками селекторов.
- Явные **REQ-ID / AC-ID** в комментариях или строках тестов — сильный boost.

### Семантический слой

- Сравнение формулировок AC с **чанками** кода и заголовками тестов (в агентском режиме — осмысленное сопоставление без выдумывания несуществующих файлов).
- При противоречии символического и семантического сигнала — метка **`под вопросом`** и развёрнутый `match_reason`.

### NFR

- Искать паттерны (таймауты, лимиты, роли, `authorize`, rate limit). Если доказательств нет — в `notes`, не завышать `confidence`.

## Метки

| Label (JSON) | Условие (после нормализации score в [0,1]) |
|--------------|-------------------------------------------|
| `покрыто` | max score ≥ `covered_min` и нет сильных противоречий |
| `частично` | `partial_min` ≤ max score < `covered_min` или неполные доказательства по postconditions |
| `не найдено` | max score < `partial_min` |
| `под вопросом` | конфликт сигналов, динамика/флаги, недостаточно контекста |

Допускается английская форма ключей (`covered`, `partial`, `not_found`, `uncertain`) **только** если пользователь явно просит; иначе используй русские значения из таблицы выше для поля `label`.

## Выход: JSON (один объект на AC)

Обязательные поля:

- `requirement_id`, `ac_id`, `label`, `confidence` (число 0..1)
- `matches`: массив объектов с полями: `artifact_type`, `file`, `location` (`line`, `col` опционально), `snippet`, `match_reason` (массив строк), `artifact_confidence`
- `proof_snippets`: `{ "code": [...], "tests": [...] }` где элементы `{ "file", "line", "text" }`
- `suggested_actions`: массив `{ "type", "priority", "description", ... }`  
  - для `test_skeleton` добавь строковое поле `playwright_skeleton` (один тест с комментариями-заглушками);
  - для `create_issue` — `issue_body` (Markdown).
- `notes`: строка (NFR, feature flags, ограничения анализа)

Итоговый артефакт: **массив** таких объектов + краткая **Markdown-сводка** (топ gap, топ рисков NFR).

## После построения (quality gate)

Для **оценки артефакта по каталогу** критериев и выдачи **JSON** (`verdict`, `criteria[]`, `gap_summary`) используй скилл **`req-code-gap-review`** и команду **`/req-code-gap-review`** — см. [SKILL ревью](../req-code-gap-review/SKILL.md) и [`criteria-catalog.md`](../req-code-gap-review/criteria-catalog.md). Построитель **не обязан** дублировать полный чеклист ревью.

## PoC и честность

- Не придумывай пути к файлам: если файл не найден в репозитории, **не включай** его в `matches`.
- Явно перечисли **допущения** (например, «OpenAPI не предоставлен»).
- Цель PoC на валидационной выборке: **precision ≥ 0.7** для метки «покрыто» — отметь в сводке, если разметка есть; иначе зафиксируй «метрика не посчитана».

## Связь с другими скиллами

- Подготовка REQ: `requirements-normalize`, `requirements-prioritize`, `requirements-review`.
- После появления TC: `traceability-matrix` / `traceability-matrix-review`.
- Ревью этого отчёта: **`req-code-gap-review`** / **`/req-code-gap-review`**.
- Качество автотестов: `autotest-quality-review` — если из gap родились реальные спеки.
