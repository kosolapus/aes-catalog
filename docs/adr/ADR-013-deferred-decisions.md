# ADR-013: Отложенные решения Phase 1 (SSE, Helm subcharts, ESO, rolling-update тест)

## Status
Accepted

## Context
Аудит реализации против TRS-AES-v2 выявил несколько пунктов спецификации,
которые реализованы упрощённо или не реализованы вовсе. Чтобы документация
не расходилась с кодом, каждое такое отклонение фиксируется здесь как
осознанное отложенное решение с условием пересмотра.

## Decision

| # | Пункт TRS | Состояние Phase 1 | Условие пересмотра |
| :--- | :--- | :--- | :--- |
| 1 | SSE/streaming ответов MCP Gateway | Только синхронный JSON-RPC over HTTP. MCP-методы `initialize`, `ping`, `tools/list`, `tools/call` покрывают демо-сценарии | Появление агентов, требующих стриминга частичных результатов |
| 2 | Helm: umbrella chart с subchart-ами по сервисам (§8.3) | Один плоский chart `deploy/helm/aes-platform` с общим шаблоном `services.yaml`; поведение эквивалентно, структура проще | Независимое версионирование/релиз отдельных сервисов |
| 3 | Secrets через External Secrets Operator / Vault (§8.3, §10) | Обычный K8s `Secret` template; ESO упомянут в `values-prod.yaml` как целевая схема | Первый production-контур с внешним секрет-хранилищем |
| 4 | `TestRollingUpdate` (AC-D4, availability 99.9%) | Rolling-update задан стратегией в Helm (maxUnavailable 0), автоматического теста нет — требует полноценного кластера (kind) в CI | Добавление kind-based e2e job в CI |
| 5 | `TestHelmInstall` (AC-D2) | В CI — `helm lint` + рендер всех overlay-ов (dev/staging/prod); реальный install не выполняется | Тот же kind-based job, что и п.4 |
| 6 | Compose dev-профиль с hot-reload (volumes + air, §8.2) | Профили dev/demo идентичны и собирают образы; hot-reload не поддержан | Запрос от команды разработки на итеративный workflow в compose |

## Consequences

### Positive
- Документация и traceability-матрица отражают фактическое состояние кода.
- Каждое упрощение имеет явное условие, при котором к нему нужно вернуться.

### Negative
- AC-D2/AC-D4 не проверяются автоматически до появления kind-job в CI.
- Плоский Helm chart придётся реструктурировать при переходе на независимые релизы сервисов.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| Реализовать всё в Phase 1 | kind-инфраструктура в CI и ESO-интеграция не нужны для демонстрации эволюционного контура и удорожают поставку |
| Молча оставить расхождения | Аудит показал, что рассинхрон документации и кода подрывает доверие к traceability |

## References
- [TRS-AES-v2.md](../trs/TRS-AES-v2.md) §8.2, §8.3, §10, §14
- [ADR-007-deployment-strategy.md](ADR-007-deployment-strategy.md)
- [ADR-010-security.md](ADR-010-security.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-02 | AES team | Initial draft по итогам аудита реализации |
