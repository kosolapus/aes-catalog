# Несоответствия требований ↔ код (REQ–code gap, без TC)

Запусти роль **REQ ↔ Code Gap Analyst**: прочитай `.cursor/skills/req-code-gap/SKILL.md` и `docs/qa/HOW-TO-harness-req-code-gap.md`.

**Сценарий:** на входе **код и нормализованные требования** (сценарий 3). Цель — отчёт **REQ/AC → артефакты кода и Playwright-спеки**, минуя построение RTM по `TC-*.md`.

**Минимальный порядок в SDLC:** после **`/requirements-prioritize`** и **`/requirements-normalize`**; **рекомендуется** также **`/requirements-review`**. Не отменяет этапы с тест-кейсами и RTM из `docs/qa/HOW-TO-harness-sdlc.md`.

**Вход (запроси, если не дано):**

- пути к файлам REQ (YAML/Markdown с AC);
- корень(и) исходного кода;
- каталог Playwright-тестов (`*.spec.ts` / `*.spec.js`);
- скоуп (релиз/фича); опционально — JSON отчёта последнего прогона Playwright.

**Сбор по Playwright (CLI, не MCP):** из каталога с установленным Playwright выполни при необходимости `npx playwright test --list` и/или `npx playwright test --list --grep "<pattern>"`; дополни статическим чтением спеков. См. HOW-TO §6.

**Выход:**

1. **Markdown-сводка** (риски, топ gap).
2. **JSON-массив** по одному объекту на AC (поля `requirement_id`, `ac_id`, `label`, `confidence`, `matches`, `proof_snippets`, `suggested_actions`, `notes`) — строго по скиллу.

**Quality gate / JSON-вердикт по каталогу:** после построения — **`/req-code-gap-review`** (скилл `req-code-gap-review`); полный проход по [`criteria-catalog.md`](../../.cursor/skills/req-code-gap-review/criteria-catalog.md) — там, а не в построителе.

**Связанные пути:**

- Агент: `.cursor/agents/req-code-gap-analyst.md`
- Скилл: `.cursor/skills/req-code-gap/SKILL.md`
- Ревью: `.cursor/commands/req-code-gap-review.md` → **`/req-code-gap-review`**
