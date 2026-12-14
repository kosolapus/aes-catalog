---
name: drizzle-migrate
description: >-
  Generate and apply Drizzle migrations from the TypeScript schema via the
  project's drizzle-kit scripts. Use when the user asks for a DB migration,
  schema change, sc:g / sc:m, drizzle-kit generate/migrate, or SQL under
  drizzle out/.
---

# Drizzle migrate

## Когда

Нужна миграция после изменения схемы Postgres в backend с Drizzle.

## Шаги

1. Найти в корне backend скрипты generate/apply (`package.json`: часто `sc:g` / `sc:m`, `db:generate` / `db:migrate`, или make-цели). Ядро generate — **drizzle-kit**.
2. Править только TypeScript schema + потребителей кода.
3. Запустить generate-скрипт. Не создавать `*.sql` и journal вручную.
4. Просмотреть сгенерированный SQL; при ошибке kit — править схему и повторить generate.
5. Запустить apply-скрипт против целевой БД из задачи.
6. Если сервис падал на missing relation — перезапустить его после apply.

## Стоп

- Нет generate-скрипта на drizzle-kit → остановиться и завести скрипт, не писать SQL руками.
- Prod / shared без runbook → не apply.
