# Препроцессинг: DOCX / XLSX → Markdown

Запусти вспомогательный скилл **Office → Markdown**: прочитай `.cursor/skills/office-to-markdown/SKILL.md` и при необходимости [reference.md](../../.cursor/skills/office-to-markdown/reference.md).

**Вход:** путь к `.docx` и/или `.xlsx` (требования, спеки, матрицы кейсов, RTM-черновики).

**Выход:** один или несколько `.md` (см. соглашения об именах в скилле); дальше — целевой harness (`/requirements-review`, `/requirements-normalize`, `/requirements-prioritize`, генерация или ревью `TC-*.md`).

**Инструменты:** Pandoc для DOCX; для XLSX — `python ".cursor/skills/office-to-markdown/scripts/xlsx_to_markdown.py"` (нужен `openpyxl`).

- Скилл: `.cursor/skills/office-to-markdown/SKILL.md`
