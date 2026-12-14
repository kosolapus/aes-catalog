# How to: Harness для артефакта «стратегия автоматизации», действие «ревью»

Ревью **стратегии автоматизации** как quality gate: полнота и измеримость относительно **функциональных**, **нефункциональных** и **формальных** критериев, с акцентом на **LLM (чёрный ящик)** и **ИИ-помощь при разработке автотестов** при **финальном sign-off QA**.

**Не путать** с [ревью тестовой стратегии](./HOW-TO-harness-test-strategy-review.md): там — общая рамка QA; здесь — **автоматизация**, метрики ответов модели, датасеты, CI/canary, качество автоматических оракулов.

---

## Артефакты на входе

| Тип | Примеры |
|-----|---------|
| Markdown в docs | `docs/qa/automation-strategy.md` |
| HTML-экспорт MkDocs | `AIII/[WIP] Automation Strategy - … .html` |
| Черновик + контекст | `alternative_testing_strategy.md`, architecture, load-testing |

---

## Скилл, каталог, команда

| Тип | Путь |
|-----|------|
| Каталог критериев | `.cursor/skills/automation-strategy/criteria-catalog.md` |
| Скилл (ревью) | `.cursor/skills/automation-strategy/SKILL.md` |
| Агент ревью | `.cursor/agents/automation-strategy-reviewer.md` |
| Команда | `/automation-strategy-review` → `.cursor/commands/automation-strategy-review.md` |
| Правило Cursor | `.cursor/rules/automation-strategy.mdc` |

---

## Профили

`automation_strategy_review_profile`: `auto-strategy-min` | `auto-strategy-platform` | **`auto-strategy-llm-heavy`** (default) | `auto-strategy-full`.

---

## Ожидаемый результат ревью

1. Резюме готовности / блокеры.
2. Сильные и слабые стороны.
3. Таблица критериев: ID, статус, evidence, рекомендация.
4. Рекомендации по улучшению (приоритет).
5. **Вердикт** и таблица критериев с `root_cause` — в тексте отчёта (раздел «Вердикт» в `SKILL.md`).
