#!/usr/bin/env node
// tool: jira-my-issues
// usage: jira-my-issues [--project KEY] [--status "In Progress"] [--type Sub-task] [--jql "<extra AND-clause>"] [--fields a,b] [--limit 50] [--all]
// env: JIRA_URL JIRA_TOKEN [JIRA_USER] [JIRA_PROJECT] [JIRA_FIELDS] [JIRA_API_VERSION]
// description: Список задач текущего пользователя (assignee = currentUser(), по умолчанию только нерешённые) с фильтрами по проекту, статусу, типу и дополнительным JQL. Печатает компактный JSON-массив.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

loadEnv();
const { values: a } = parseArgs({
  options: {
    project: { type: 'string' },
    status: { type: 'string' },
    type: { type: 'string' },
    jql: { type: 'string' },
    fields: { type: 'string' },
    limit: { type: 'string', default: '50' },
    all: { type: 'boolean', default: false },
  },
});

const clauses = ['assignee = currentUser()'];
if (!a.all) clauses.push('resolution = Unresolved');
const project = a.project || process.env.JIRA_PROJECT;
if (project) clauses.push(`project = ${jqlValue(project)}`);
if (a.status) clauses.push(`status = ${jqlValue(a.status)}`);
if (a.type) clauses.push(`issuetype = ${jqlValue(a.type)}`);
if (a.jql?.trim()) clauses.push(`(${a.jql.trim()})`);
const jql = `${clauses.join(' AND ')} ORDER BY updated DESC`;

const fields = (a.fields || 'summary,status,issuetype,priority,parent,updated').split(',').map(s => s.trim()).filter(Boolean);
const limit = Math.max(1, Math.min(200, Number(a.limit) || 50));
const query = `jql=${encodeURIComponent(jql)}&fields=${encodeURIComponent(fields.join(','))}&maxResults=${limit}`;
const page = (process.env.JIRA_API_VERSION || '2') === '3'
  ? await api('GET', `/search/jql?${query}`)
  : await api('GET', `/search?${query}`);

const issues = (page.issues ?? []).map(i => {
  const row = { key: i.key, url: `${base()}/browse/${i.key}` };
  for (const f of fields) if (i.fields[f] !== undefined) row[f] = compact(f, i.fields[f]);
  return row;
});
console.log(JSON.stringify({ jql, total: page.total ?? issues.length, issues }, null, 2));

// --- helpers (self-contained by design: every tool is one file) ---
function jqlValue(v) {
  return /^[A-Za-z0-9_-]+$/.test(v) ? v : `"${v.replace(/"/g, '\\"')}"`;
}
function compact(name, v) {
  if (v == null) return v;
  switch (name) {
    case 'status': case 'priority': case 'issuetype': case 'resolution': return v.name;
    case 'assignee': case 'reporter': return v.displayName ?? v.name;
    case 'parent': return { key: v.key, summary: v.fields?.summary };
    default:
      if (Array.isArray(v)) return v.map(x => (x && typeof x === 'object' ? x.name ?? x.key ?? x : x));
      if (typeof v === 'object') return v.name ?? v.value ?? v.displayName ?? v;
      return v;
  }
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
  console.error(`jira-my-issues: ${msg}`);
  process.exit(1);
}
