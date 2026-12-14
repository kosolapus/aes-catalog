#!/usr/bin/env node
// tool: jira-issue
// usage: jira-issue --key <ABC-123> [--fields a,b,c] [--comments] [--links] [--raw]
// env: JIRA_URL JIRA_TOKEN [JIRA_USER] [JIRA_FIELDS] [JIRA_API_VERSION]
// description: Возвращает задачу Jira по ключу в компактном виде: только запрошенные поля (по умолчанию JIRA_FIELDS), подзадачи, связи, вложения; --comments добавляет комментарии, --links — внешние ссылки (MR). --raw печатает ответ API без сжатия.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

loadEnv();
const { values: a } = parseArgs({
  options: {
    key: { type: 'string' },
    fields: { type: 'string' },
    comments: { type: 'boolean', default: false },
    links: { type: 'boolean', default: false },
    raw: { type: 'boolean', default: false },
  },
});
const key = a.key?.trim().toUpperCase();
if (!key || !/^[A-Z][A-Z0-9]+-\d+$/.test(key)) fail('--key <ABC-123> обязателен');

const fields = (a.fields || process.env.JIRA_FIELDS || 'summary,status,issuetype,assignee,description').split(',').map(s => s.trim()).filter(Boolean);
if (a.comments && !fields.includes('comment')) fields.push('comment');
const issue = await api('GET', `/issue/${key}?fields=${encodeURIComponent(fields.join(','))}`);
const remoteLinks = a.links ? await api('GET', `/issue/${key}/remotelink`) : undefined;

if (a.raw) {
  console.log(JSON.stringify({ issue, remoteLinks }, null, 2));
  process.exit(0);
}
const out = { key: issue.key, url: `${base()}/browse/${issue.key}`, fields: {} };
for (const f of fields) {
  if (issue.fields[f] !== undefined) out.fields[f] = compact(f, issue.fields[f]);
}
if (remoteLinks) out.remoteLinks = remoteLinks.map(l => ({ title: l.object?.title, url: l.object?.url, relationship: l.relationship }));
console.log(JSON.stringify(out, null, 2));

// --- helpers (self-contained by design: every tool is one file) ---
function compact(name, v) {
  if (v == null) return v;
  switch (name) {
    case 'status': case 'priority': case 'issuetype': case 'resolution': return v.name;
    case 'assignee': case 'reporter': case 'creator': return v.displayName ?? v.name;
    case 'parent': return { key: v.key, summary: v.fields?.summary, status: v.fields?.status?.name };
    case 'subtasks': return v.map(s => ({ key: s.key, summary: s.fields?.summary, status: s.fields?.status?.name }));
    case 'issuelinks': return v.map(l => {
      const other = l.outwardIssue ?? l.inwardIssue;
      return { type: l.outwardIssue ? l.type?.outward : l.type?.inward, key: other?.key, summary: other?.fields?.summary, status: other?.fields?.status?.name };
    });
    case 'attachment': return v.map(x => ({ filename: x.filename, size: x.size, mimeType: x.mimeType, url: x.content }));
    case 'fixVersions': case 'versions': case 'components': return v.map(x => x.name);
    case 'comment': return (v.comments ?? []).map(c => ({ id: c.id, author: c.author?.displayName, created: c.created, body: adfToText(c.body) }));
    case 'description': return adfToText(v);
    default:
      if (Array.isArray(v)) return v.map(x => (x && typeof x === 'object' ? x.name ?? x.value ?? x.displayName ?? x : x));
      if (typeof v === 'object') return v.name ?? v.value ?? v.displayName ?? v;
      return v;
  }
}
// Jira Cloud v3 отдаёт описание в ADF; v2 и Server — строкой (wiki markup).
function adfToText(node) {
  if (node == null || typeof node === 'string') return node;
  if (Array.isArray(node)) return node.map(adfToText).join('');
  if (node.type === 'text') return node.text ?? '';
  if (node.type === 'hardBreak') return '\n';
  const inner = adfToText(node.content ?? []);
  return ['paragraph', 'heading', 'listItem', 'codeBlock', 'blockquote'].includes(node.type) ? `${inner}\n` : inner;
}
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
  console.error(`jira-issue: ${msg}`);
  process.exit(1);
}
