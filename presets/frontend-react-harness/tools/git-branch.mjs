#!/usr/bin/env node
// tool: git-branch
// usage: git-branch (--create <name> | --create-for <JIRA-KEY> --slug <words> | --switch <name>) [--from <ref>] [--type feature|fix|chore] [--name-only]
// env: [GITLAB_DEFAULT_BRANCH] [GITLAB_PROTECTED_BRANCHES]
// description: Создаёт ветку от свежего origin/<default> или переключается на существующую. --create-for строит имя `<type>/<KEY>-<slug>` по правилу веток; требует чистого рабочего дерева. Печатает JSON {branch, created, from}.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';
import { execFileSync } from 'node:child_process';

loadEnv();
const { values: a } = parseArgs({
  options: {
    create: { type: 'string' },
    'create-for': { type: 'string' },
    slug: { type: 'string' },
    switch: { type: 'string' },
    from: { type: 'string' },
    type: { type: 'string', default: 'feature' },
    'name-only': { type: 'boolean', default: false },
  },
});

const defaultBranch = process.env.GITLAB_DEFAULT_BRANCH || 'main';
const protectedBranches = (process.env.GITLAB_PROTECTED_BRANCHES || 'main,dev,master').split(',').map(s => s.trim()).filter(Boolean);
const modes = [a.create, a['create-for'], a.switch].filter(Boolean).length;
if (modes !== 1) fail('укажите ровно один режим: --create, --create-for или --switch');

let name = a.create ?? a.switch;
if (a['create-for']) {
  const key = a['create-for'].trim().toUpperCase();
  if (!/^[A-Z][A-Z0-9]+-\d+$/.test(key)) fail(`ключ задачи должен быть вида ABC-123, получено ${key}`);
  if (!['feature', 'fix', 'chore'].includes(a.type)) fail('--type: feature | fix | chore');
  const slug = slugify(a.slug ?? '');
  if (!slug) fail('--slug <words> обязателен для --create-for');
  name = `${a.type}/${key}-${slug}`;
}
if (!/^[A-Za-z0-9._\/-]+$/.test(name) || name.includes('..')) fail(`недопустимое имя ветки: ${name}`);
if (a['name-only']) {
  console.log(JSON.stringify({ ok: true, branch: name }, null, 2));
  process.exit(0);
}

const current = git('rev-parse', '--abbrev-ref', 'HEAD');
if (git('status', '--porcelain').length) fail('рабочее дерево не чистое: закоммитьте или спрячьте изменения перед смены ветки');

if (a.switch) {
  git('switch', name);
  console.log(JSON.stringify({ ok: true, branch: name, created: false, previous: current }, null, 2));
} else {
  if (protectedBranches.includes(name)) fail(`нельзя создать ветку с защищённым именем ${name}`);
  const from = a.from ?? `origin/${defaultBranch}`;
  if (from.startsWith('origin/')) execFileSync('git', ['fetch', '--quiet', 'origin', from.slice('origin/'.length)], { stdio: 'ignore' });
  git('switch', '--create', name, from);
  console.log(JSON.stringify({ ok: true, branch: name, created: true, from, previous: current }, null, 2));
}

// --- helpers (self-contained by design: every tool is one file) ---
function slugify(s) {
  const map = { а: 'a', б: 'b', в: 'v', г: 'g', д: 'd', е: 'e', ё: 'e', ж: 'zh', з: 'z', и: 'i', й: 'y', к: 'k', л: 'l', м: 'm', н: 'n', о: 'o', п: 'p', р: 'r', с: 's', т: 't', у: 'u', ф: 'f', х: 'h', ц: 'c', ч: 'ch', ш: 'sh', щ: 'sch', ъ: '', ы: 'y', ь: '', э: 'e', ю: 'yu', я: 'ya' };
  return s.toLowerCase().split('').map(ch => map[ch] ?? ch).join('')
    .replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 48).replace(/-+$/, '');
}
function loadEnv() {
  const file = join(dirname(fileURLToPath(import.meta.url)), '.env');
  if (!existsSync(file)) return;
  for (const line of readFileSync(file, 'utf8').split('\n')) {
    const m = /^\s*(?:export\s+)?([A-Z_][A-Z0-9_]*)\s*=\s*(.*)\s*$/.exec(line);
    if (m && process.env[m[1]] === undefined) process.env[m[1]] = m[2].replace(/^(['"])(.*)\1$/, '$2');
  }
}
function git(...args) {
  return execFileSync('git', args, { encoding: 'utf8' }).trim();
}
function fail(msg) {
  console.error(`git-branch: ${msg}`);
  process.exit(1);
}
