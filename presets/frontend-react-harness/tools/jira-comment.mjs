#!/usr/bin/env node
// tool: jira-comment
// usage: jira-comment --key <ABC-123> (--body <text> | --body-file <path>)
// env: JIRA_URL JIRA_TOKEN [JIRA_USER] [JIRA_API_VERSION]
// description: Добавляет комментарий к задаче Jira (wiki markup для API v2, plain text → ADF для v3). Печатает JSON {id, url}.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

loadEnv();
const { values: a } = parseArgs({
  options: {
    key: { type: 'string' },
    body: { type: 'string' },
    'body-file': { type: 'string' },
  },
});
const key = a.key?.trim().toUpperCase();
if (!key || !/^[A-Z][A-Z0-9]+-\d+$/.test(key)) fail('--key <ABC-123> обязателен');
const text = (a.body ?? (a['body-file'] ? readFileSync(a['body-file'], 'utf8') : '')).trim();
if (!text) fail('нужен --body или --body-file');

const v3 = (process.env.JIRA_API_VERSION || '2') === '3';
const body = v3
  ? { type: 'doc', version: 1, content: text.split(/\n{2,}/).map(p => ({ type: 'paragraph', content: [{ type: 'text', text: p }] })) }
  : text;
const c = await api('POST', `/issue/${key}/comment`, { body });
console.log(JSON.stringify({ ok: true, key, id: c.id, url: `${base()}/browse/${key}?focusedCommentId=${c.id}` }, null, 2));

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
  console.error(`jira-comment: ${msg}`);
  process.exit(1);
}
