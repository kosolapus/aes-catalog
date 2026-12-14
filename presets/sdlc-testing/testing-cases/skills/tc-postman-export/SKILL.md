---
name: tc-postman-export
description: >-
  Converts Markdown test cases (TC-*.md, frontmatter method/path) into valid Postman Collection
  v2.1 JSON and optional environment templates. Uses variables for base URL (стенд), credentials,
  and tokens — never embeds secrets in requests. Use when exporting cases to Postman, building
  API collections from TC files, or when the user asks for Postman collection from test cases.
---

# Экспорт тест-кейсов в Postman

## Цель

Собрать **Postman Collection v2.1** из одного или нескольких Markdown-кейсов так, чтобы:

- **Стенд** и все чувствительные значения были только в **переменных** (`{{…}}`), не в сыром теле коллекции как константы.
- Запросы отражали **method**, **path**, **заголовки** и **тело** из кейса (включая примеры `curl`/JSON).
- Имена папок и запросов были **читаемыми** и связаны с `id` кейса в описании или в имени.

## Обязательные переменные (шаблон)

Определи по кейсам, какие из списка реально нужны; остальные можно не объявлять.

| Переменная | Назначение |
|------------|------------|
| `baseUrl` | Базовый URL стенда **без** завершающего `/` (например `https://staging.example.com`) |
| `username` / `password` | Учётные данные для логина (или `login` / `password`, если так в продукте — **одна** пара на весь набор) |
| `accessToken` | Bearer / access token после логина |
| `refreshToken` | При наличии refresh-флоу в кейсах |
| `apiKey` | Если в кейсах явный API-key заголовок |

**Правила:**

- В `url.raw` использовать `{{baseUrl}}/api/...` (или эквивалент с `host` + `path`, но значения всё равно через переменные).
- Пароли, логины, токены в **body и headers** — только `{{username}}`, `{{password}}`, `{{accessToken}}` и т.д.
- Значения секретов в JSON коллекции — **пустая строка** `""` или плейсхолдер в `description` переменной; не подставлять реальные пароли даже как «пример».

## Структура выхода

1. **Один файл** `*.postman_collection.json` (schema `https://schema.getpostman.com/json/collection/v2.1.0/collection.json`).
2. По запросу — **шаблон окружения** `*.postman_environment.json` с теми же ключами и пустыми `value`, чтобы пользователь заполнил локально (файл с секретами не коммитить — напомни в комментарии к ответу).

## Маппинг из TC-*.md

- **Имя запроса:** префикс из `id` frontmatter + краткий заголовок H1 (без дублирования длинного текста).
- **Метод / путь:** из `method:` и `path:`; path-параметры `{id}` → сегменты path + `variable` в URL или отдельная переменная коллекции `resourceId`, если в кейсе явно сказано подставлять из шага.
- **Папки:** по `tags`, префиксу `TC-API-*`, или по первому сегменту пути (`api`, `auth`, …).
- **Тело:** из секции «Пример запроса» / `curl` / JSON в шагах; нормализовать в `raw` + `options.raw.language` (`json`).
- **Заголовки:** `Content-Type`, `Authorization: Bearer {{accessToken}}` — если в кейсе или предусловиях указана авторизация.
- **Описание запроса (description):** цель, предусловия, ожидаемый код — кратко из кейса; ссылка на файл кейса при известном пути.

## Авторизация в коллекции

- Если есть отдельный кейс логина: отдельный запрос **в начале** папки `Auth`; в успешном сценарии опционально **Tests**-скрипт (Postman) для `pm.collectionVariables.set("accessToken", pm.response.json().token)` — **только если** в кейсе или контракте указано имя поля токена; иначе опиши в description ручную подстановку.
- Для остальных запросов: `Authorization: Bearer {{accessToken}}` или тип `bearer` на уровне коллекции с `{{accessToken}}`.

## Валидация перед отдачей

- JSON парсится без ошибок; присутствуют `info.name`, `info.schema`, `item`.
- Нет литералов вида реальных доменов продакшена, если пользователь не передал их явно как целевой стенд — для `baseUrl` допустим нейтральный пример `https://api.example.com` в **description** переменной, а в `value` пусто или тот URL, что дал пользователь.
- Повторяющиеся эндпоинты из разных кейсов: либо отдельные запросы с разными телами/ожиданиями в description, либо одна папка «variants» — по смыслу, без потери негативных тел.

## Противоречие с testcase-generation

Скилл `testcase-generation` запрещает шаги «открой Postman». Здесь наоборот — **артефакт для Postman**; при генерации **кейса** по-прежнему не писать инструкции к UI Postman, а при **экспорте** — выдавать готовую коллекцию.

## Минимальный каркас коллекции (ориентир)

```json
{
  "info": {
    "name": "<Product> — из TC",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
    "_postman_id": "<uuid>",
    "description": "Собрано из Markdown TC; секреты задайте в Environment."
  },
  "variable": [
    { "key": "baseUrl", "value": "" },
    { "key": "username", "value": "" },
    { "key": "password", "value": "" },
    { "key": "accessToken", "value": "" },
    { "key": "refreshToken", "value": "" }
  ],
  "auth": {
    "type": "bearer",
    "bearer": [{ "key": "token", "value": "{{accessToken}}", "type": "string" }]
  },
  "item": []
}
```

Подставь реальные `item` из кейсов; `auth` на коллекции отключай (`noauth` на запросе), если кейс про неавторизованный доступ.

## Шаблон environment (опционально)

```json
{
  "name": "Staging (local secrets)",
  "values": [
    { "key": "baseUrl", "value": "", "enabled": true },
    { "key": "username", "value": "", "enabled": true },
    { "key": "password", "value": "", "enabled": true },
    { "key": "accessToken", "value": "", "enabled": true },
    { "key": "refreshToken", "value": "", "enabled": true }
  ]
}
```

Поле `id` для environment Postman может сгенерировать пользователь при импорте; при необходимости добавь UUID.
