---
name: automation-strategy
description: >-
  Reviews automation strategy for LLM platforms: coverage, relevance metrics, golden data,
  black-box oracles, CI/canary, HITL with QA sign-off. Use when reviewing or authoring
  automation strategy, auto-strategy quality gate, LLM test automation.
---

# Стратегия автоматизации (ревью и авторинг)

## Ревью (harness)

1. Каталог: [`criteria-catalog.md`](criteria-catalog.md).
2. HOW-TO: `docs/qa/HOW-TO-harness-automation-strategy-review.md`.
3. Профиль по умолчанию: **`auto-strategy-llm-heavy`**.

Для каждой строки каталога: **статус** `ok|partial|gap|n/a`, **слой**, **цитата/раздел** источника, при `gap`/`partial` — **`root_cause`** из каталога.

Проверь: **QA финально утверждает** оценки качества LLM и допуск автоматизации к гейту; ИИ — только помощник в генерации/анализе.

## Формат результата ревью

```markdown
# Ревью стратегии автоматизации: [продукт]

**automation_strategy_review_profile:** …

## Резюме
## Сильные стороны
## Слабые стороны
## Матрица критериев
| ID | Слой | Статус | Суть | Рекомендация |
## Рекомендации (приоритет)
## Открытые вопросы
```

### Вердикт

- **pass** — нет `gap` по обязательным для профиля критериям.
- **partial** — есть `partial` без блокирующего `gap`.
- **fail** — есть `gap` по обязательным для профиля критериям LLM (AF-GOAL, AF-QUAL-MET, AF-HITL, AF-GOLDEN и т.д.).

При необходимости укажи сводные оценки **0–100** по **F** / **НФ** / **FORM** в резюме; для **`gap`** / **`partial`** — **`root_cause`** в таблице критериев.

## Связанные артефакты

- Тестовая стратегия (ручное/гибрид): `test-strategy` skill, `alternative_testing_strategy.md`.
- Качество Playwright: `autotest-quality-review`.
