# Команда: TC → Postman Collection

Включи роль агента **TC → Postman** и следуй скиллу:

`.cursor/skills/tc-postman-export/SKILL.md`

**Запрос пользователя:** преобразовать указанные тест-кейсы (или папку с `TC-*.md`) в **Postman Collection v2.1**.

**Обязательно:**

- Переменные: `baseUrl` (стенд), учётные данные, токены — только через `{{…}}`, без реальных секретов в JSON.
- По желанию пользователя — шаблон `postman_environment.json` с пустыми значениями.

Подробности: `.cursor/agents/tc-postman-export.md`.
