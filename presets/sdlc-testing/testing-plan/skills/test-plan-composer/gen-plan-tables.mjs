import * as fs from 'fs';
import * as path from 'path';

const CASES_ROOT = path.resolve(import.meta.dirname, '../../cases_doc_search/cases_playwright');

function walkTcMd(dir, out) {
  if (!fs.existsSync(dir)) return;
  for (const name of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, name.name);
    if (name.isDirectory()) walkTcMd(p, out);
    else if (name.name.startsWith('TC-') && name.name.endsWith('.md')) out.push(p);
  }
}

function parseFrontmatterField(content, field) {
  const re = new RegExp(`^${field}:\\s*(.+)$`, 'm');
  const m = content.match(re);
  return m ? m[1].trim() : null;
}

function parseId(content) {
  return parseFrontmatterField(content, 'id');
}

function parsePriority(content) {
  const raw = parseFrontmatterField(content, 'priority');
  if (!raw) return null;
  const up = raw.toUpperCase();
  if (/^P[0-3]$/.test(up)) return up;
  return raw;
}

function parseFrontmatterBlock(content) {
  const m = content.match(/^---\r?\n([\s\S]*?)\r?\n---/);
  return m ? m[1] : '';
}

/** `tags: [a, b, c]` в YAML frontmatter между первыми `---` */
function parseTags(content) {
  const fm = parseFrontmatterBlock(content);
  const m = fm.match(/^tags:\s*\[([^\]]*)\]\s*$/m);
  if (!m) return [];
  return m[1]
    .split(',')
    .map((t) => t.trim().replace(/^['"]|['"]$/g, ''))
    .filter(Boolean);
}

/** Smoke: явный тег `smoke` (README) или приоритет P0 — «каждый PR». */
function isSmokeCase(priority, tags) {
  if (priority === 'P0') return true;
  return tags.some((t) => t.toLowerCase() === 'smoke');
}

function priorityRank(p) {
  if (p === 'P0') return 0;
  if (p === 'P1') return 1;
  if (p === 'P2') return 2;
  if (p === 'P3') return 3;
  return 9;
}

/** Рекомендуемая волна по скиллу test-plan-composer + шкала репозитория P0–P3 */
function waveForPriority(p) {
  if (p === 'P0') return 'Каждый PR: вместе со smoke или сразу после него';
  if (p === 'P1') return 'Ядро регресса: каждый PR / nightly (после smoke)';
  if (p === 'P2') return 'Полный регресс: перед релизом, weekly, или CI-nightly';
  if (p === 'P3') return 'Расширенный регресс: pre-major, по времени, placeholder-кейсы';
  return 'Уточнить: нет `priority` во frontmatter';
}

const files = [];
walkTcMd(CASES_ROOT, files);

const cases = [];
for (const abs of files) {
  const content = fs.readFileSync(abs, 'utf8');
  const id = parseId(content);
  if (!id) continue;
  const rel = path.relative(CASES_ROOT, abs);
  const category = path.dirname(rel).split(path.sep).join('/') || 'root';
  const priority = parsePriority(content);
  const tags = parseTags(content);
  cases.push({ id, category, relPath: rel, priority, tags });
}

cases.sort((a, b) => {
  const pr = priorityRank(a.priority) - priorityRank(b.priority);
  if (pr !== 0) return pr;
  const c = a.category.localeCompare(b.category);
  return c !== 0 ? c : a.id.localeCompare(b.id);
});

function rationale(cat, id) {
  const base = {
    'api/delete':
      'Мутация данных: удаление Q&A-документа; влияет на консистентность корпуса и списков в UI.',
    'api/get':
      'Контракт read-only API и сценарии без сессии (401), инвентаризация и health.',
    'api/post':
      'Мутации и валидация тел POST (логин, чат, диагностика AI, CSRF-заглушки).',
    'api/put':
      'Сохранение настроек провайдера; критично для работы LLM на стенде.',
    e2e: 'Сквозной пользовательский сценарий в браузере; часть с моками сети для стабильности.',
    ui: 'Регресс отображения страниц, навигации и ключевых блоков без полного сквозного потока.',
    'other/accessibility':
      'Доступность: клавиатура, ориентиры, axe-placeholder по согласованию.',
    'other/negative':
      'Негатив и границы: ввод, файлы, маршруты, устойчивость UI/API.',
    'other/nfr': 'Заготовки под бюджеты производительности и матрицу браузеров.',
    'other/security':
      'Контроль доступа, сессия, инструменты разработчика (placeholder).',
    'other/smoke': 'Быстрая проверка «скелета» приложения перед глубоким регрессом.',
    'other/test-design':
      'Мета-проверка исполнимости комбинаций (pairwise) в матрице.',
  };
  const prefix = base[cat] || 'Регресс по области матрицы.';
  let hint = '';
  if (/chat/i.test(id)) hint += ' Зона чата/AI.';
  if (/settings/i.test(id)) hint += ' Зона настроек.';
  if (/document-check/i.test(id)) hint += ' Зона проверки документов.';
  if (/summary/i.test(id)) hint += ' Зона summary.';
  if (/login|SEC/i.test(id)) hint += ' Аутентификация/безопасность.';
  return prefix + hint;
}

function rowFull(c, idx) {
  const rel = c.relPath.split(path.sep).join('/');
  const pr = c.priority || '—';
  const wave = waveForPriority(c.priority);
  const r = rationale(c.category, c.id);
  return `| ${idx} | ${pr} | ${wave} | ${c.id} | \`cases_playwright/${rel}\` | ${c.category} | ${r} |`;
}

let n = 1;
const regressRows = cases.map((c) => rowFull(c, n++));

const coreRows = cases
  .filter((c) => c.priority === 'P0' || c.priority === 'P1')
  .map((c, i) => rowFull(c, i + 1));

const smokeCases = cases
  .filter((c) => isSmokeCase(c.priority, c.tags))
  .sort(
    (a, b) =>
      priorityRank(a.priority) - priorityRank(b.priority) ||
      a.category.localeCompare(b.category) ||
      a.id.localeCompare(b.id),
  );

const smokeRows = smokeCases.map((c, i) => {
  const rel = c.relPath.split(path.sep).join('/');
  const pr = c.priority || '—';
  const via =
    pr === 'P0' && c.tags.some((t) => t.toLowerCase() === 'smoke')
      ? '**P0** и тег **smoke**'
      : pr === 'P0'
        ? 'приоритет **P0** (обязательный минимум на каждый PR)'
        : 'тег **smoke** в `tags`';
  return `| ${i + 1} | ${pr} | ${c.id} | \`cases_playwright/${rel}\` | Включён в smoke: ${via}. |`;
});

const counts = { P0: 0, P1: 0, P2: 0, P3: 0, none: 0 };
for (const c of cases) {
  if (c.priority === 'P0') counts.P0++;
  else if (c.priority === 'P1') counts.P1++;
  else if (c.priority === 'P2') counts.P2++;
  else if (c.priority === 'P3') counts.P3++;
  else counts.none++;
}

const outDir = import.meta.dirname;
const generatedAt = new Date().toISOString().slice(0, 10);

const planMd = `# Тест-план: Compliance (матрица Playwright)

**Версия:** 1.2  
**Дата пересборки:** ${generatedAt}  
**Связанные документы:** [Тестовая стратегия](./compliance-test-strategy.md) · [Отчёт о прогоне](./compliance-test-run-report-2026-04-08.md)

**Назначение:** зафиксировать состав **smoke** и **регресса** строго по метаданным кейсов (\`priority\`, \`tags\`) из \`cases_doc_search/cases_playwright/README.md\`.

**Исполнение:** из каталога \`playwright/\` выполнить \`npx playwright test tests/tc-matrix.spec.ts\` (переменные \`BASE_URL\`, \`E2E_USER\`, \`E2E_PASSWORD\` при необходимости).

---

## 1. Порядок прогона (с учётом приоритетов)

1. **Smoke-plan** (раздел 2) — все **P0** и все кейсы с тегом **smoke**; без ручного списка ID в генераторе.  
2. **Регресс «ядро» P0 + P1** (раздел 4) — быстрый прогон без полной матрицы.  
3. **Полный регресс** (раздел 5) — все кейсы, сортировка **P0 → P3 → без приоритета**, затем слой и ID.  
4. После фиксов — повтор упавших и смежных кейсов.

Технически Playwright сейчас гоняет полную матрицу; выбор поднабора в CI — через фильтры по \`id\`/проекты (договор команды).

---

## 2. Smoke-plan (по приоритетам и тегам)

**Правило включения (автоматически):**

- приоритет **P0**, **или**
- в frontmatter указан тег \`smoke\` в массиве \`tags:\` (см. README каталога кейсов).

Сортировка строк: приоритет (P0 первыми), затем папка, затем ID.  
Если нужны в smoke представители **DELETE/PUT** и т.д. при их приоритете P2 — либо повысьте приоритет до **P0**, либо добавьте тег \`smoke\` в соответствующий \`TC-*.md\`.

**Сейчас в наборе: ${smokeCases.length} кейсов.**

| № | Приоритет | ID кейса | Файл (от \`cases_doc_search/\`) | Обоснование |
|---|-----------|----------|----------------------------------|-------------|
${smokeRows.join('\n')}

---

## 3. Приоритизация регресса (этап явно выполнен)

### 3.1 Источник

- **Основной источник:** поле \`priority:\` во frontmatter каждого \`TC-*.md\` (значения **P0**, **P1**, **P2**, **P3** в репозитории).  
- **Если поля нет:** в сводке учитывается как «не задан»; такой кейс в полном списке помечен **—** и требует заполнения приоритета владельцем набора.

### 3.2 Правила (risk-based, по скиллу test-plan-composer)

1. База — приоритет из кейса; он отражает договор команды о критичности.  
2. При планировании волны **после smoke** сначала закрываются **P0 и P1** (ядро).  
3. **P2** — широкий регресс перед релизом / по расписанию.  
4. **P3** и placeholder-кейсы (NFR, часть A11Y) — по времени или перед мажорным релизом.  
5. Smoke-план — подмножество по правилу раздела 2 (P0 ∪ \`smoke\` в tags), а не фиксированный список в коде генератора.

### 3.3 Сводка по приоритетам (текущий репозиторий)

| Приоритет | Количество кейсов | Рекомендуемая периодичность |
|-----------|-------------------|-----------------------------|
| P0 | ${counts.P0} | Каждый PR (частично пересекается со smoke) |
| P1 | ${counts.P1} | Ядро регресса: каждый PR / nightly после smoke |
| P2 | ${counts.P2} | Полный регресс перед релизом, weekly |
| P3 | ${counts.P3} | Расширенный регресс, по ресурсу |
| Не задан (\`priority\` отсутствует) | ${counts.none} | Заполнить frontmatter и пересобрать план (\`node docs/qa/gen-plan-tables.mjs\`) |

### 3.4 Волны регресса (для планирования времени)

| Волна | Критерий | Кейсов |
|-------|-----------|--------|
| Smoke | раздел 2 (P0 ∪ тег \`smoke\`) | ${smokeCases.length} |
| Ядро | P0 + P1 (раздел 4) | ${counts.P0 + counts.P1} |
| Без низкого приоритета | P0 + P1 + P2 (исключён P3) | ${cases.filter((c) => c.priority !== 'P3').length} |
| Полный | все ID (раздел 5) | ${cases.length} |

---

## 4. Regress-plan «ядро» (P0 + P1)

Сокращённый набор для ситуаций, когда **полные ${cases.length} кейса** из раздела 5 экономически нецелесообразны. Охват: **${counts.P0 + counts.P1}** кейсов.

| № | Приоритет | Рекомендуемая волна | ID кейса | Файл | Слой | Обоснование включения |
|---|-----------|---------------------|----------|------|------|------------------------|
${coreRows.join('\n')}

---

## 5. Regress-plan полный (${cases.length} кейса, упорядочено по приоритету)

Все актуальные \`TC-*.md\` с полем \`id\`. Порядок строк: **P0 → P1 → P2 → P3 → без приоритета**; внутри группы — слой (папка), затем ID.

| № | Приоритет | Рекомендуемая волна | ID кейса | Файл | Слой | Обоснование включения в регресс |
|---|-----------|---------------------|----------|------|------|----------------------------------|
${regressRows.join('\n')}

---

## 6. Integration-plan (фрагмент)

Кейсы с **реальной** зависимостью от внешнего AI или нестабильной сети рекомендуется выносить в отдельный прогон (nightly / ручной), если не используются моки:

| ID | Внешняя зависимость | Примечание |
|----|---------------------|------------|
| TC-API-POST-001-chat-test | Провайдер LLM / задержки стенда | Долгий ответ → таймауты CI; см. отчёт прогона |
| TC-E2E-002-document-search-question-flow | LLM при отключённых моках | В матрице уточнять режим моков |
| TC-E2E-025-ai-test-buttons-network | Сетевые вызовы AI-тест страницы | Проверять на стабильном стенде |

Остальные E2E с моками в названии/описании остаются в общем регрессе.

---

## 7. Security-plan (фрагмент)

Все кейсы \`TC-SEC-*\` + негативы логина и CSRF-placeholder из матрицы входят в **security-smoke** вместе с smoke-plan или сразу после него. Удобно отфильтровать по столбцу «Слой» = \`other/security\` и по \`TC-NEG-*\` / \`TC-API-GET-007\` в разделе 5.

---

## Обновление документа

Из корня репозитория: \`node docs/qa/gen-plan-tables.mjs\` — пересборка сводки, smoke, ядра P0+P1 и полной таблицы из актуальных \`TC-*.md\`.
`;

fs.writeFileSync(path.join(outDir, 'compliance-test-plan.md'), planMd, 'utf8');
console.log(
  'cases',
  cases.length,
  'smoke',
  smokeCases.length,
  'core P0+P1',
  coreRows.length,
  'counts',
  JSON.stringify(counts),
  '-> compliance-test-plan.md',
);
