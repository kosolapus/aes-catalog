# Ревью тестовой стратегии

Запусти роль **Test Strategy Reviewer**: прочитай `.cursor/skills/test-strategy/SKILL.md` (раздел «Ревью стратегии») и каталог `.cursor/skills/test-strategy/criteria-catalog.md`.

- Агент: `.cursor/agents/test-strategy-reviewer.md`
- Harness: `docs/qa/HOW-TO-harness-test-strategy-review.md`
- Укажи **`strategy_review_profile`**: `strategy-min` | `strategy-release-gate` (default) | `strategy-ai-heavy` | `strategy-full`
- Вход: путь к Markdown стратегии, вставка текста или ссылка на документ

Итог — **вердикт** и таблица критериев в Markdown (раздел «Вердикт и оценки» в `SKILL.md`).
