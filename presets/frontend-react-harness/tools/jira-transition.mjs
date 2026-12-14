#!/usr/bin/env node
// tool: jira-transition
// usage: jira-transition --key <ABC-123> (--to "<status or transition name>" | --list) [--comment <text>]
// env: JIRA_URL JIRA_TOKEN [JIRA_USER] [JIRA_API_VERSION]
// description: Меняет статус задачи Jira: находит доступный переход по имени перехода или целевого статуса (без учёта регистра) и выполняет его; --list показывает доступные переходы. Печатает JSON {key, from, to}.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

loadEnv();
const { values: a } = parseArgs({
  options: {
    key: { type: 'string' },
    to: { type: 'string' },
    list: { type: 'boolean', default: false },
    comment: { type: 'string' },
  },
});
const key = a.key?.trim().toUpperCase();
if (!key || !/^[A-Z][A-Z0-9]+-\d+$/.test(key)) fail('--key <ABC-123> обязателен');
if (!a.list && !a.to?.trim()) fail('укажите --to "<статус>" или --list');

const [issue, { transitions = [] }] = await Promise.all([
  api('GET', `/issue/${key}?fields=status`),
  api('GET', `/issue/${key}/transitions`),
]);
const from = issue.fields.status?.name;
const available = transitions.map(t => ({ id: t.id, name: t.name, to: t.to?.name }));
if (a.list) {
  console.log(JSON.stringify({ key, current: from, transitions: available }, null, 2));
  process.exit(0);
}

const want = a.to.trim().toLowerCase();
const match = available.find(t => t.to?.toLowerCase() === want) ?? available.find(t => t.name.toLowerCase() === want);
if (!match) fail(`переход в «${a.to}» недоступен из «${from}». Доступно: ${available.map(t => `${t.name} → ${t.to}`).join('; ') || 'ничего'}`);
if (from?.toLowerCase() === want) {
  console.log(JSON.stringify({ ok: true, key, from, to: from, unchanged: true }, null, 2));
  process.exit(0);
}

const body = { transition: { id: match.id } };
if (a.comment?.trim() && (process.env.JIRA_API_VERSION || '2') !== '3') body.update = { comment: [{ add: { body: a.comment.trim() } }] };
await api('POST', `/issue/${key}/transitions`, body);
if (a.comment?.trim() && (process.env.JIRA_API_VERSION || '2') === '3') {
  await api('POST', `/issue/${key}/comment`, { body: { type: 'doc', version: 1, content: [{ type: 'paragraph', content: [{ type: 'text', text: a.comment.trim() }] }] } });
}
console.log(JSON.stringify({ ok: true, key, from, to: match.to, transition: match.name, url: `${base()}/browse/${key}` }, null, 2));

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
function base() {
  return need('JIRA_URL').replace(/\/$/, '');
}
function authHeader() {
  const token = need('JIRA_TOKEN');
  const user = process.env.JIRA_USER;
  return user ? `Basic ${Buffer.from(`${user}:${token}`).toString('base64')}` : `Bearer ${token}`;
}
async function api(method, path, body) {
  const res = await fetch(`${base()}/rest/api/${process.env.JIRA_API_VERSION || '2'}${path}`, {
    method,
    headers: { Authorization: authHeader(), Accept: 'application/json', 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  });
  const text = await res.text();
  if (!res.ok) fail(`Jira ${method} ${path} → HTTP ${res.status}: ${text.slice(0, 500)}`);
  return text ? JSON.parse(text) : {};
}
function fail(msg) {
  console.error(`jira-transition: ${msg}`);
  process.exit(1);
}
