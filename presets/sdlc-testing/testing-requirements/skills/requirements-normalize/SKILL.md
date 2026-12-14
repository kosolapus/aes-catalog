---
name: requirements-normalize
description: >-
  Normalizes external project requirements to a single template: structure, glossary,
  FR/NFR classification, decomposition, dedup, testable AC, traceability, versioning,
  and governance criteria. Use when входные требования не из этого репо, нормализация REQ,
  единый шаблон Confluence/Jira/Markdown, dedup перед testcase-generation; see
  docs/qa/HOW-TO-harness-requirements-normalize.md.
---

# Нормализация требований

## Назначение

Привести **сырые или разнородные** требования с проекта к **единому шаблону** и правилам (термины, стиль, обязательные поля, AC, трассировка), чтобы дальше без потерь работали **ревью**, **приоритизация**, **testcase-generation** и TMS. Не заменяет **ревью содержания** (`requirements-review`) и не является **нормализацией тест-кейсов** (`tc-normalize-prioritize`).

Перед работой прочитай этот файл и [`criteria-catalog.md`](criteria-catalog.md).

Вход в **`.docx` / `.xlsx`**: сначала **[`office-to-markdown`](../office-to-markdown/SKILL.md)** (`/office-to-markdown`), затем нормализация по этому скиллу.

**Чек-листы:** нормализованный REQ — хороший вход для **`checklist-author`** (`/checklist-author`), если команда выбрала слой чек-листов до TC.

## Порядок работы

1. Зафиксируй **`req_normalize_profile`** (каталог, раздел 4). По умолчанию: **`norm-batch-ingest`** при наличии списка REQ, иначе **`norm-process-audit`**.
2. Если пользователь не дал **шаблон** — предложи минимальный каркас (YAML frontmatter + секции Markdown или таблица) и согласуй с командой; не навязывай лишние поля без цели.
3. Для **`norm-batch-ingest`**: для каждого входного REQ выдай **нормализованную запись** (или дельту полей), отметь **дубли**, **эпики на декомпозицию**, термины вне glossary, слабые AC.
4. Пройди обязательные для профиля **критерии** со статусом ok / partial / gap / n-a и `root_cause` из каталога.

**Harness:** `docs/qa/HOW-TO-harness-requirements-normalize.md`.

## Принципы

- **Не выдумывать бизнес-факты:** если в исходнике нет оценки или владельца — пометь `TBD` и вынеси в список вопросов.
- **Семантика:** при противоречии между двумя REQ — зафиксируй в отчёте, не «автосливай» без явного правила dedup.
- **Связь с TC:** после нормализации в полях должны быть стабильные **REQ-ID** для `related_req` в кейсах.

## Формат результата (Markdown)

```markdown
# Нормализация требований: [проект / релиз]

**req_normalize_profile:** …
**Шаблон (кратко):** …

## Оценка процесса / профиля (чеклист)
| ID | Статус | Слой | Комментарий |
|----|--------|------|-------------|

## Нормализованные записи (или дельта по каждому REQ-ID)
| REQ-ID | Заголовок | Тип FR/NFR | Изменения / заполненные поля | Открытые TBD |
|--------|-----------|------------|------------------------------|---------------|

## Glossary: новые/спорные термины
- …

## Дедупликация и эпики
- …
```

## JSON (по запросу или gate)

```json
{
  "req_normalize_profile": "norm-batch-ingest",
  "template_id": "string or inline summary",
  "verdict": "pass | partial | fail",
  "criteria": [
    { "id": "RF-TEMPLATE", "kind": "F", "status": "ok|partial|gap|n/a", "root_cause": null }
  ],
  "items": [
    {
      "req_id": "REQ-1",
      "normalized": true,
      "fields_filled": ["owner", "priority"],
      "fields_tbd": ["estimate"],
      "duplicate_of": null
    }
  ]
}
```

**verdict:** **fail** — нет согласованного шаблона или критичные поля не заполнимы; **partial** — можно идти в генерацию TC с оговорками; **pass** — пакет соответствует профилю и RNFORM для готовых строк.

## Портативность

Подставляй Confluence/Jira/Notion/Azure DevOps в примеры в зависимости от контекста пользователя.
