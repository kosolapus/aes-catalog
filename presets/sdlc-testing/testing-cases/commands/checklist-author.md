# Авторинг чек-листов (CL-*.md)

Запусти роль **Checklist Author**: прочитай `.cursor/skills/checklist-author/SKILL.md`.

**Вход:** требования (после ревью/нормализации — лучше) и/или заметки **ресерча** веб-приложения (обход, MCP, скриншоты); опционально приоритизация REQ (`/requirements-prioritize`).

**Выход:** один или несколько файлов **`CL-*.md`** со стабильными ID пунктов, связью с REQ, явными развилками для будущих TC.

**Сразу после выдачи (обязательно):** пост-проход **`artifact-semantic-dedup`** по `.cursor/skills/artifact-semantic-dedup/SKILL.md` — дубли, границы absent/null/""/пробел, коды по REQ (без полного quality-review).

**Дальше:** `/checklist-quality-review` → при необходимости `/traceability-matrix` (режим **REQ↔CL**) → `/test-plan-composer` (режим из CL) → `/checklist-to-testcase` (снова dedup для TC) → `/tc-normalize-prioritize`.

- Скилл: `.cursor/skills/checklist-author/SKILL.md`
- Агент: `.cursor/agents/checklist-author.md`
