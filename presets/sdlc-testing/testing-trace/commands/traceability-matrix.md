# Матрица трассировки (требования ↔ тест-кейсы)

Запусти роль **Traceability Matrix Author**: прочитай `.cursor/skills/traceability-matrix/SKILL.md` и каталог качества RTM `.cursor/skills/traceability-matrix/criteria-catalog.md` (Ф `TF-*`, НФ `TNF-*`, формальные `TFORM-*`, профили **`rtm_profile`**). Укажи профиль, например `rtm-scenario-3-min` | `rtm-release-gate` | `rtm-full` | `rtm-tooling-ci` | `rtm-governance`. В **сценарии 3** проекта (код + REQ, TC уже есть) — см. `docs/qa/HOW-TO-harness-project.md`; по умолчанию для оценки покрытия подойдёт **`rtm-scenario-3-min`**.

**Порядок в SDLC:** для сценариев **2 и 3** (требования на входе) эту команду запускай **после** стабилизации тест-кейсов (`/tc-quality-review` и правки), не раньше — `docs/qa/HOW-TO-harness-sdlc.md`.

**Вход:**

- документы с требованиями (пути или вставка текста);
- **либо** тест-кейсы: папка с `TC-*.md`, список файлов или вставка;
- **либо** чек-листы: папка с **`CL-*.md`** (режим **REQ↔CL**, профиль `rtm-req-checklist-min` или `rtm-release-gate`);
- при необходимости — границы скоупа (релиз/фича/модуль). Явно укажи **режим матрицы**: `REQ↔TC` или **`REQ↔CL`**.

**Выход:** лаконичный Markdown по `template_traceability_matrix_report.md`: резюме → **покрытие и пробелы** (без полной матрицы) → дубли → орфаны → расхождения → **Приложение 1. Матрица трассировки** (необязательный блок **в конце**). **Без JSON.**

**Quality gate:** после построения — **`/traceability-matrix-review`**; вердикт в отчёте ревью, не JSON.

- Агент: `.cursor/agents/traceability-matrix-author.md`
- Скилл: `.cursor/skills/traceability-matrix/SKILL.md`
