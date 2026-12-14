#!/usr/bin/env node
// tool: gitlab-mr-close
// usage: gitlab-mr-close --mr <iid> [--reopen] [--comment <text>]
// env: GITLAB_URL GITLAB_TOKEN GITLAB_PROJECT
// description: Закрывает (или переоткрывает) merge request без merge; опционально оставляет комментарий с причиной. Печатает JSON {iid, state, web_url}.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

loadEnv();
const { values: a } = parseArgs({
  options: {
    mr: { type: 'string' },
    reopen: { type: 'boolean', default: false },
    comment: { type: 'string' },
  },
});
const iid = Number(a.mr);
if (!Number.isInteger(iid) || iid <= 0) fail('--mr <iid> обязателен');

if (a.comment?.trim()) {
  await api('POST', `/projects/${project()}/merge_requests/${iid}/notes`, { body: a.comment.trim() });
}
const mr = await api('PUT', `/projects/${project()}/merge_requests/${iid}`, {
  state_event: a.reopen ? 'reopen' : 'close',
});
console.log(JSON.stringify({ ok: true, iid: mr.iid, state: mr.state, web_url: mr.web_url }, null, 2));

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
function project() {
  return encodeURIComponent(need('GITLAB_PROJECT'));
}
async function api(method, path, body) {
  const res = await fetch(`${need('GITLAB_URL').replace(/\/$/, '')}/api/v4${path}`, {
    method,
    headers: { 'PRIVATE-TOKEN': need('GITLAB_TOKEN'), 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  });
  const text = await res.text();
  if (!res.ok) fail(`GitLab ${method} ${path} → HTTP ${res.status}: ${text.slice(0, 500)}`);
  return text ? JSON.parse(text) : {};
}
function fail(msg) {
  console.error(`gitlab-mr-close: ${msg}`);
  process.exit(1);
}
