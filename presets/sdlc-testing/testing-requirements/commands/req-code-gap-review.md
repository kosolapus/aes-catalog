# Ревью качества отчёта REQ ↔ код (gap report)

Запусти роль **REQ ↔ Code Gap Reviewer**: прочитай `.cursor/skills/req-code-gap-review/SKILL.md` и каталог критериев `.cursor/skills/req-code-gap-review/criteria-catalog.md` (Ф `GF-*`, НФ `GNF-*`, формальные `GFORM-*`, профили **`gap_profile`**).

**Вход:** готовый артефакт после `/req-code-gap` — **JSON-массив** по AC + **Markdown-сводка**; **`gap_profile`** (`gap-poc-min` | `gap-release-gate` | `gap-full`); опционально пути к REQ и корню репозитория для проверки `file` в `matches` / `proof_snippets`.

**Выход:** резюме, сильные стороны, таблица слабых мест с `root_cause`, **вердикт** по шаблону скилла.

**Запрещено:** заново строить полное сопоставление REQ ↔ код без запроса пользователя.

**Связка:** сразу после `/req-code-gap` — **quality gate / CI**. Harness: `docs/qa/HOW-TO-harness-req-code-gap.md` §10a.

- Скилл ревью: `.cursor/skills/req-code-gap-review/SKILL.md`
- Скилл построения: `.cursor/skills/req-code-gap/SKILL.md`
- Агент: `.cursor/agents/req-code-gap-reviewer.md`
