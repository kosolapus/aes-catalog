#!/usr/bin/env node
// tool: git-push
// usage: git-push [--remote origin] [--dry-run]
// env: [GITLAB_PROTECTED_BRANCHES]
// description: Публикует текущую ветку в remote с установкой upstream. Отказывается пушить в защищённые ветки и никогда не делает force push. Печатает JSON {branch, remote, pushed}.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';
import { execFileSync } from 'node:child_process';

loadEnv();
const { values: a } = parseArgs({
  options: {
    remote: { type: 'string', default: 'origin' },
    'dry-run': { type: 'boolean', default: false },
  },
});

const branch = git('rev-parse', '--abbrev-ref', 'HEAD');
if (branch === 'HEAD') fail('detached HEAD: сначала создайте ветку (git-branch --create …)');
const protectedBranches = (process.env.GITLAB_PROTECTED_BRANCHES || 'main,dev,master').split(',').map(s => s.trim()).filter(Boolean);
if (protectedBranches.includes(branch)) fail(`ветка ${branch} защищена — изменения идут только через merge request`);
if (git('status', '--porcelain').length) console.error('git-push: внимание — есть незакоммиченные изменения, они не попадут в push');

const args = ['push', '--set-upstream', a.remote, `${branch}:${branch}`];
if (a['dry-run']) args.push('--dry-run');
const output = execFileSync('git', args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });
console.log(JSON.stringify({ ok: true, branch, remote: a.remote, pushed: !a['dry-run'], output: output.trim() }, null, 2));

// --- helpers (self-contained by design: every tool is one file) ---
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
  console.error(`git-push: ${msg}`);
  process.exit(1);
}
