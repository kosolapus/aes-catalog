#!/usr/bin/env node
// tool: gitlab-mr-comment
// usage: gitlab-mr-comment --mr <iid> (--body <text> | --body-file <path>) [--path <file> --line <n> [--old-line <n>]] [--upload <file>]... [--resolve]
// env: GITLAB_URL GITLAB_TOKEN GITLAB_PROJECT
// description: Комментарий к merge request: общий (note) или привязанный к строке diff (discussion с position, для ревью). --upload загружает файлы (видео qa-video, скриншоты) в проект и вставляет их markdown в тело. Печатает JSON {id, url}.
import { existsSync, readFileSync } from 'node:fs';
import { basename, dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

loadEnv();
const { values: a } = parseArgs({
  options: {
    mr: { type: 'string' },
    body: { type: 'string' },
    'body-file': { type: 'string' },
    path: { type: 'string' },
    line: { type: 'string' },
    'old-line': { type: 'string' },
    upload: { type: 'string', multiple: true, default: [] },
    resolve: { type: 'boolean', default: false },
  },
});
const iid = Number(a.mr);
if (!Number.isInteger(iid) || iid <= 0) fail('--mr <iid> обязателен');
let body = a.body ?? (a['body-file'] ? readFileSync(a['body-file'], 'utf8') : '');
if (!body.trim() && !a.upload.length) fail('нужен --body, --body-file или --upload');

// Вложения: POST /projects/:id/uploads → { markdown }. GitLab покажет видео плеером.
const uploads = [];
for (const file of a.upload) {
  if (!existsSync(file)) fail(`файл не найден: ${file}`);
  const form = new FormData();
  form.append('file', new Blob([readFileSync(file)]), basename(file));
  const up = await api('POST', `/projects/${project()}/uploads`, form);
  uploads.push({ file, markdown: up.markdown, url: up.full_path ?? up.url });
  body = `${body.trimEnd()}\n\n${up.markdown}`.trim();
}

const base = `/projects/${project()}/merge_requests/${iid}`;
let out;
if (a.path) {
  // Комментарий к строке: discussion с position по diff_refs текущего HEAD MR.
  const newLine = Number(a.line);
  if (!Number.isInteger(newLine) || newLine <= 0) fail('--line <n> обязателен вместе с --path');
  const mr = await api('GET', base);
  const refs = mr.diff_refs;
  if (!refs?.head_sha) fail('у MR нет diff_refs (пустой diff?)');
  const position = {
    position_type: 'text',
    base_sha: refs.base_sha,
    start_sha: refs.start_sha,
    head_sha: refs.head_sha,
    new_path: a.path,
    old_path: a.path,
    new_line: newLine,
  };
  if (a['old-line']) position.old_line = Number(a['old-line']);
  const d = await api('POST', `${base}/discussions`, { body, position });
  out = { ok: true, kind: 'discussion', id: d.id, path: a.path, line: newLine, web_url: `${mr.web_url}#note_${d.notes?.[0]?.id ?? ''}` };
  if (a.resolve) await api('PUT', `${base}/discussions/${d.id}`, { resolved: true });
} else {
  const n = await api('POST', `${base}/notes`, { body });
  const mr = await api('GET', base);
  out = { ok: true, kind: 'note', id: n.id, web_url: `${mr.web_url}#note_${n.id}` };
}
if (uploads.length) out.uploads = uploads;
console.log(JSON.stringify(out, null, 2));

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
  const isForm = body instanceof FormData;
  const res = await fetch(`${need('GITLAB_URL').replace(/\/$/, '')}/api/v4${path}`, {
    method,
    headers: { 'PRIVATE-TOKEN': need('GITLAB_TOKEN'), ...(isForm ? {} : { 'Content-Type': 'application/json' }) },
    body: body ? (isForm ? body : JSON.stringify(body)) : undefined,
  });
  const text = await res.text();
  if (!res.ok) fail(`GitLab ${method} ${path} → HTTP ${res.status}: ${text.slice(0, 500)}`);
  return text ? JSON.parse(text) : {};
}
function fail(msg) {
  console.error(`gitlab-mr-comment: ${msg}`);
  process.exit(1);
}
