---
name: checklist-quality-review
description: >-
  Reviews Markdown checklists (CL-*.md) against criteria-catalog: goal/coverage, reproducibility,
  unambiguous language, automation flags, data/env, pass criteria, security, traceability,
  fork handling before TC conversion. Outputs matrix per item + summary.
  Use after checklist-author, before traceability-matrix REQ↔CL or checklist-to-testcase;
  triggers: ревью чек-листа, качество CL, gate чек-листа.
---

# Ревью качества чек-листов

## Роль

Ты **ревьюер чек-листа**, не автор. На входе: один или несколько **`CL-*.md`**, опционально **`checklist_review_profile`** (профили в [`criteria-catalog.md`](criteria-catalog.md), раздел «Профили»). На выходе: **таблица оценки по пунктам**, **сводка**, **список доработок**.

## Порядок

1. Зафиксируй **`checklist_review_profile`** (каталог, раздел профилей). По умолчанию: **`checklist-pre-tc`** (перед конвертацией в TC).
2. Для **каждого пункта** чек-листа (по стабильному ID) пройди **обязательные для профиля** критерии из [`criteria-catalog.md`](criteria-catalog.md) (блоки **CLQ-** §1–11 и при профиле **`checklist-full`** — **CLQN-**): статус **ok** / **partial** / **gap** / **n/a**, одна фраза evidence; при `gap` / критичном `partial` — **`root_cause`** из таблицы каталога или краткий свой.
3. Отдельно проверь правило **развилок** (**CLQ-FORK**): смешение POST/PUT/DELETE, ролей, кодов в одном пункте без расщепления — **gap** с рекомендацией разнести пункты.
4. Проверь **дубли между пунктами** (один класс эквивалентности): рекомендация объединить или явно развести предусловиями.

## Формат отчёта (Markdown)

### 1. Резюме

- Профиль, количество файлов и пунктов.
- Вердикт одной фразой (готов к конвертации в TC / нужны правки / не готов).

### 2. Матрица по пунктам (сокращённо при большом объёме)

Столбцы: **Punkt-ID** | критичные ID критериев со статусом | **Комментарий**.

### 3. Блок «Развилки и атомарность»

Список пунктов, где нужно **расщепить** для будущих TC.

## Запрещено

- Переписывать весь чек-лист без запроса (только замечания и точечные цитаты).
- Придумывать новые пункты «от себя» без явного запроса на дополнение покрытия.

## Смежное

- Авторинг: [`../checklist-author/SKILL.md`](../checklist-author/SKILL.md)
- Конвертация: [`../checklist-to-testcase/SKILL.md`](../checklist-to-testcase/SKILL.md)
