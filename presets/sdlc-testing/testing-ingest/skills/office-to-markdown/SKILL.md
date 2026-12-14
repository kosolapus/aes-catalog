---
name: office-to-markdown
description: >-
  Converts Microsoft Word (.docx) and Excel (.xlsx) sources into Markdown for downstream
  harness steps (requirements-review, requirements-normalize, testcase-generation, tc-quality-review).
  Use when входные требования или тест-спеки лежат в DOCX/XLSX, перед ревью REQ/TC, нормализацией
  или генерацией кейсов из таблиц; triggers: docx, xlsx, Word, Excel, конвертация в md.
---

# Office → Markdown (вспомогательный препроцессинг harness)

## Назначение

Получить **читаемый агентом и диффабельный** Markdown из `.docx` и `.xlsx`, чтобы дальше без потери структуры запускать скиллы **`requirements-review`**, **`requirements-normalize`**, **`requirements-prioritize`**, **`testcase-generation`**, **`tc-quality-review`**, **`traceability-matrix`** и др.

**Исходники Office в репозитории не подменяют** канонический REQ/TC-артефакт: по согласованию с командой сохраняй вывод рядом (например `docs/imports/…`) или в отдельную ветку импорта.

## Когда выполнять первым

- Пользователь приложил **`.docx`** (ТЗ, user stories, BRD) — **до** `/requirements-review`, `/requirements-normalize`, `/requirements-prioritize`.
- Пользователь приложил **`.xlsx`** (матрица кейсов, чеклист, RTM-черновик) — **до** ревью/нормализации TC или ручного переноса в `TC-*.md`.
- В чате нет текста REQ/TC, только путь к файлу Office — сначала конвертация, затем целевой скилл.

## Выход (соглашения)

| Вход | Рекомендуемый выход | Примечание |
|------|---------------------|------------|
| `name.docx` | `name.from-docx.md` или `docs/imports/name.from-docx.md` | Заголовки `#`/`##` по стилям Word; встроенные картинки — см. ниже |
| `name.xlsx` | `name.from-xlsx.md` (все листы подряд) или **по одному файлу на лист** при большом объёме | Таблицы GFM; первая строка — шапка |

В начале сгенерированного `.md` добавь блок метаданных (комментарий или YAML по желанию команды), например:

```markdown
<!-- source: path/to/original.docx converted_at: ISO-8601 tool: pandoc|script -->
```

## DOCX → Markdown

1. Проверь наличие Pandoc: `pandoc --version`.
2. Базовая команда (сохраняет медиа рядом, удобно для ссылок из MD):

```bash
pandoc -f docx -t gfm --wrap=none -o "<out>.md" "<in>.docx" --extract-media="<media_dir>"
```

Если формат `gfm` недоступен в твоей версии Pandoc, замени на `-t markdown`.

3. Если Pandoc **нет**: установи [Pandoc](https://pandoc.org/installing.html) или используй одноразовый контейнер/CI с `pandoc`. **Не** проси пользователя вручную копировать весь документ в чат вместо конвертации, если доступен shell.
4. **Ограничения:** сложные текстовые поля, некоторые колонтитулы и SmartArt могут уехать в упрощённый вид; сложные таблицы — сверь с исходником. После конвертации кратко перечисли риски в заметке пользователю, если документ объёмный или юридически значимый.

Подробнее: [reference.md](reference.md).

## XLSX → Markdown

1. Убедись, что установлен **openpyxl**: `pip install openpyxl` (в активном venv проекта или пользовательский).
2. Запусти скрипт репозитория (пути — POSIX-стиль или абсолютные Windows-пути в кавычках):

```bash
python ".cursor/skills/office-to-markdown/scripts/xlsx_to_markdown.py" "<in>.xlsx" -o "<out>.md"
```

Опции скрипта: `-o` путь выхода; `--sheet NAME` только один лист; `--stdout` в stdout.

3. **Ограничения:** объединённые ячейки отображаются как в `openpyxl` (значение в master-cell); формулы — по возможности последнее вычисленное значение из файла; огромные листы — предложи разбить по листам или `--sheet`.

## После конвертации

- Для REQ: передай полученный `.md` в **`requirements-normalize`** или сразу в **`requirements-review`** (по регламенту команды).
- Для TC: приведи к `TC-*.md` через **`testcase-generation`** / **`tc-normalize-prioritize`**; ревью — **`tc-quality-review`**.

## Связанные артефакты harness

- Команда-шпаргалка: `.cursor/commands/office-to-markdown.md`
- SDLC-цепочка: `docs/qa/HOW-TO-harness-sdlc.md`, `docs/qa/HOW-TO-harness-requirements.md`
