#!/usr/bin/env node
// tool: stand-health
// usage: stand-health [--timeout 10]
// env: STAND_URL [STAND_USER] [STAND_PASSWORD]
// description: Проверяет, что удалённый стенд отвечает и учётные данные тестового пользователя заданы, не раскрывая их. Используется skills/stand-tester перед запуском Playwright. Печатает JSON {url, status, credentials}.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

loadEnv();
const { values: a } = parseArgs({ options: { timeout: { type: 'string', default: '10' } } });
const url = need('STAND_URL').replace(/\/$/, '');
const credentials = process.env.STAND_USER && process.env.STAND_PASSWORD ? 'set' : 'missing';

const started = Date.now();
let status = 0;
try {
  const res = await fetch(url, { redirect: 'follow', signal: AbortSignal.timeout((Number(a.timeout) || 10) * 1000) });
  status = res.status;
} catch (err) {
  console.log(JSON.stringify({ ok: false, url, status: 0, error: String(err?.cause?.code ?? err?.name ?? err), credentials }, null, 2));
  process.exit(1);
}
const ok = status > 0 && status < 500;
console.log(JSON.stringify({ ok, url, status, ms: Date.now() - started, credentials }, null, 2));
process.exit(ok && credentials === 'set' ? 0 : 1);

// --- helpers (self-contained by design: every tool is one file) ---
function loadEnv() {
  const file = join(dirname(fileURLToPath(import.meta.url)), '.env');
  if (!existsSync(file)) return;
  for (const line of readFileSync(file, 'utf8').split('\n')) {
    const m = /^\s*(?:export\s+)?([A-Z_][A-Z0-9_]*)\s*=\s*(.*)\s*$/.exec(line);
    if (m && process.env[m[1]] === undefined) process.env[m[1]] = m[2].replace(/^(['"])(.*)\1$/, '$2');
  }
}
function need(name) {
  const v = process.env[name];
  if (!v) fail(`${name} не задан: заполните tools/.env (см. tools/env.example)`);
  return v;
}
function fail(msg) {
  console.error(`stand-health: ${msg}`);
  process.exit(1);
}
