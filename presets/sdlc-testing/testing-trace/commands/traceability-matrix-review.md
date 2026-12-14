# Ревью качества матрицы трассировки (RTM)

Запусти роль **Traceability Matrix Reviewer**: прочитай `.cursor/skills/traceability-matrix-review/SKILL.md` и каталог критериев `.cursor/skills/traceability-matrix/criteria-catalog.md`.

**Вход:** готовый артефакт RTM (Markdown: сводка, таблица, дубли, орфаны, расхождения); **`rtm_profile`** (`rtm-scenario-3-min` | `rtm-release-gate` | `rtm-full` | `rtm-tooling-ci` | `rtm-governance`); опционально пути к REQ и `TC-*.md` для факт-чека.

**Выход:** Markdown по `template_traceability_matrix_review_report.md` (резюме и вердикт, сильные стороны без колонки «Слой», единая таблица «Замечания и доработки» с полными названиями слоя и критерия). **Без JSON.** Не копировать Приложение 1 матрицы в отчёт ревью.

**Запрещено:** заново строить полную матрицу и придумывать связи без материалов.

**Связка:** сразу после `/traceability-matrix` — **quality gate / CI**. В цепочке REQ-сценариев (2, 3) матрица и этот ревью-шаг идут **после** ревью качества TC — `docs/qa/HOW-TO-harness-sdlc.md`; детали §2.6–2.6a в `docs/qa/HOW-TO-harness-test-case.md`.

- Скилл ревью: `.cursor/skills/traceability-matrix-review/SKILL.md`
- Скилл построения: `.cursor/skills/traceability-matrix/SKILL.md`
- Агент: `.cursor/agents/traceability-matrix-reviewer.md`
