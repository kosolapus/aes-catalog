#!/usr/bin/env node
// tool: gitlab-mr-create
// usage: gitlab-mr-create --title <text> (--description-file <path> | --description <text>) [--source <branch>] [--target <branch>] [--draft] [--keep-source-branch]
// env: GITLAB_URL GITLAB_TOKEN GITLAB_PROJECT [GITLAB_DEFAULT_BRANCH]
// description: Создаёт merge request в GitLab из текущей (или указанной) ветки; описание — по правилу rules/merge-request.mdc. Печатает JSON {iid, web_url}.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';
import { execFileSync } from 'node:child_process';

loadEnv();
const { values: a } = parseArgs({
  options: {
    title: { type: 'string' },
    description: { type: 'string' },
    'description-file': { type: 'string' },
    source: { type: 'string' },
    target: { type: 'string' },
    draft: { type: 'boolean', default: false },
    'keep-source-branch': { type: 'boolean', default: false },
  },
});

const title = a.title?.trim();
if (!title) fail('--title обязателен');
let description = a.description ?? (a['description-file'] ? readFileSync(a['description-file'], 'utf8') : '');
if (!description.trim()) fail('описание обязательно: --description-file <path> по шаблону rules/merge-request.mdc');
const source = a.source || git('rev-parse', '--abbrev-ref', 'HEAD');
const target = a.target || process.env.GITLAB_DEFAULT_BRANCH || 'main';
if (source === target) fail(`source и target совпадают (${source})`);

const mr = await api('POST', `/projects/${project()}/merge_requests`, {
  source_branch: source,
  target_branch: target,
  title: a.draft && !/^draft:/i.test(title) ? `Draft: ${title}` : title,
  description,
  remove_source_branch: !a['keep-source-branch'],
});
console.log(JSON.stringify({ ok: true, iid: mr.iid, web_url: mr.web_url, source, target, state: mr.state }, null, 2));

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
function git(...args) {
  return execFileSync('git', args, { encoding: 'utf8' }).trim();
}
function fail(msg) {
  console.error(`gitlab-mr-create: ${msg}`);
  process.exit(1);
}
