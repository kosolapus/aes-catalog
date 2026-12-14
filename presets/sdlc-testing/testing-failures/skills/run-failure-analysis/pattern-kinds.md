# Таксономия паттернов (classic): причина → следствие

Используется скиллом `run-failure-analysis`. **Не** смешивать с RAG/ЖС kinds (`suite_guardrail`, `ls_answer_content`, …).

## kind → типовая локализация cause

| kind | Где искать причину |
|------|-------------------|
| `env_infra` | Стенд, шлюз, DNS, 502/503/504, connection reset |
| `auth_session` | Логин, cookie, storageState, 401/403 |
| `api_contract` | Неверный статус/схема/поля ответа vs ОР кейса |
| `api_data` | Тестовые данные, отсутствующая сущность, идемпотентность |
| `ui_selector` | Хрупкий селектор, переименование контрола, shadow DOM |
| `ui_timeout` | Не дождались элемента/сети; недостаточный wait |
| `ui_state` | Неверное состояние экрана, модалка, валидация формы |
| `nav_routing` | Неверный URL/редирект/роут |
| `assertion_mismatch` | ОР кейса ↔ факт (логика продукта / устаревший ОР) |
| `flaky_race` | Гонка, порядок событий, нестабильный порядок в списке |
| `test_bug` | Ошибка самого AT (неверный шаг, не тот стенд в конфиге) |
| `unknown` | Не удалось локализовать — уточнить по логу |

## theme_id (короткие темы)

| theme_id | Когда |
|----------|--------|
| `run_error` | Инфра / транспорт / 5xx шлюза |
| `auth` | Права и сессия |
| `contract` | Контракт API |
| `data` | Данные и предусловия |
| `selector` | Локаторы UI |
| `timeout` | Таймауты ожидания |
| `ui` | Поведение/состояние UI |
| `routing` | Навигация |
| `assert` | Расхождение с ОР |
| `flaky` | Нестабильность |
| `test_impl` | Дефект автотеста |
| `other` | Прочее |

## Примеры name (cause → effect)

- `P001 — Стенд: HTTP 504 → fail всех UI smoke`
- `P012 — Селектор кнопки «Сохранить» → Timeout Playwright`
- `P020 — API POST /items: 400 вместо 201 → assertion status`

## fingerprint

Формат:

```text
{kind}|{theme_id}|{нормализованный_сигнал}
```

Примеры сигнала: `http_504`, `timeout_getbyrole_save`, `status_400_post_items`, `strict_mode_violation`.  
Не включать: timestamp, run id, случайные UUID из тела ответа.
