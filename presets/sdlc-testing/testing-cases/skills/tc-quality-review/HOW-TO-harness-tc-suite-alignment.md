# How to: соответствие TC/данных цели тест-сьюта (soft)

При ревью тест-кейсов в classic-проектах:

1. База всегда: `/tc-quality-review` (12 общих + слой).
2. Если есть тест-сьют(ы) — дополнительно soft-проверка цели кейса и **тестовых данных** vs цель сьюта:  
   `.cursor/skills/tc-quality-review/suite-goal-alignment.md`.
3. Если сьютов нет — режим **base-only**, блок suite не включать в оценку.

В пайплайне задачи (`/task-design`, шаги 3–5) то же правило: секция в `template_testcase_review_report.md`.

Создание сьютов: [HOW-TO-harness-test-suite.md](./HOW-TO-harness-test-suite.md) (`/test-suite-composer` → `/test-suite-quality-review`). Soft-alignment срабатывает, когда план или папки `TS-TASK` уже есть.

По умолчанию suite-расхождения — **замечания**, не block. Strict — только по явной просьбе.
