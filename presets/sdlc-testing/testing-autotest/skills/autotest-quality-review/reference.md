# Playwright UI E2E: чеклист и пороги

Используется агентом **Autotest Quality Review** при оценке спецификаций Playwright. Категории ниже **маппятся** на `scores_by_category` в основном скилле: объединяй подпроверки в `correctness`, `stability`, и т.д. при расчёте итога по весам из `SKILL.md`.

## Маппинг на категории скилла

| Блок чеклиста | `scores_by_category` |
|---------------|----------------------|
| correctness | correctness |
| stability | stability |
| coverage | coverage |
| performance | performance |
| maintainability | maintainability |
| security_and_data | security_data |
| diagnostics | diagnostics |
| metrics_quantitative | metrics |
| ai_generation_checks | ai_generation |

---

## Чеклист Playwright UI (кратко)

Веса блоков **дополняют** детализацию UI; итоговые веса 0–100 — из **`SKILL.md`**. В отчёте указывай **check_id**, статус и краткое evidence; пороги и `auto_fix_suggestion` — в таблицах ниже (не выводи большие JSON-блоки в ответ пользователю).

### Корректность (weight 22)

| check_id | Приоритет | Суть | severity_on_fail |
|----------|-----------|------|------------------|
| c1 | P0 | Соответствие шагам и ОР тест-кейса | critical |
| c2 | P0 | Явные expect(locator) | critical |
| c3 | P0 | Конкретные ожидания, не только навигация | major |
| c4 | P1 | Предусловия, fixture, storageState | major |
| c5 | P1 | Негативы с ожиданием ошибки/валидации | minor |

### Устойчивость (weight 20)

| check_id | Приоритет | Суть | severity_on_fail |
|----------|-----------|------|------------------|
| s1 | P0 | Flakiness (N прогонов) | critical |
| s2 | P1 | Без waitForTimeout | major |
| s3 | P1 | data-testid / getByRole | major |
| s4 | P1 | Изоляция порядка / parallel | major |
| s5 | P1 | Teardown / откат данных | major |

### Покрытие (weight 11), производительность (8), поддерживаемость (12), безопасность (10), диагностика (8), метрики (4), ИИ (5)

См. полные формулировки и пороги в разделе **2** скилла `autotest-quality-review/SKILL.md`; для UI-детализации используй check_id **v1–v3**, **p1–p2**, **m1–m3**, **d1–d2**, **g1–g2**, **q1**, **a1–a3** по той же схеме, что в категориях выше.
