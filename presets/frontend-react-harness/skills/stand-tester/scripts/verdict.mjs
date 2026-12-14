#!/usr/bin/env node
// results.json (Playwright json reporter) → result.json + report.md
// Вердикт: preflight упал → blocked; любой сценарий упал → fail;
// сценариев нет → blocked (прогон незавершён); иначе pass.
//
//   node verdict.mjs <run-dir>

import { readFileSync, writeFileSync, existsSync } from 'node:fs';
import { join, relative } from 'node:path';

const runDir = process.argv[2];
// Пути в results.json — из контейнера (working_dir /run/stand); на хосте это runDir.
const CONTAINER_DIR = '/run/stand';
const hostRelative = p => {
  if (!p) return '';
  if (p.startsWith(CONTAINER_DIR + '/')) return p.slice(CONTAINER_DIR.length + 1);
  return relative(runDir, p);
};
if (!runDir) {
  console.error('usage: verdict.mjs <run-dir>');
  process.exit(2);
}

const resultsPath = join(runDir, 'results.json');
if (!existsSync(resultsPath)) {
  write({ verdict: 'blocked', blocker: 'results.json отсутствует: контейнер не запустился или упал до репортера', scenarios: [], defects: [] });
  process.exit(0);
}

const data = JSON.parse(readFileSync(resultsPath, 'utf8'));
const tests = [];
walk(data.suites ?? [], []);

function walk(suites, path) {
  for (const s of suites) {
    const here = s.title ? [...path, s.title] : path;
    for (const spec of s.specs ?? []) {
      for (const t of spec.tests ?? []) {
        const last = t.results?.[t.results.length - 1] ?? {};
        const annotations = t.annotations ?? [];
        tests.push({
          id: [...here.slice(1), spec.title].join(' › '),
          file: hostRelative(spec.file ?? ''),
          project: t.projectName ?? '',
          preflight: t.projectName === 'preflight' || annotations.some(a => a.type === 'preflight'),
          ac: annotations.filter(a => a.type === 'ac').map(a => a.description),
          status: last.status ?? 'skipped',
          durationMs: last.duration ?? 0,
          error: firstLine(last.error?.message),
          attachments: (last.attachments ?? []).map(a => a.path && hostRelative(a.path)).filter(Boolean),
        });
      }
    }
    walk(s.suites ?? [], here);
  }
}

const preflight = tests.filter(t => t.preflight);
const scenarios = tests.filter(t => !t.preflight);
const failed = t => t.status === 'failed' || t.status === 'timedOut' || t.status === 'interrupted';

let verdict = 'pass';
let blocker = '';
if (preflight.some(failed)) {
  verdict = 'blocked';
  blocker = preflight.filter(failed).map(t => `${t.id}: ${t.error}`).join('; ');
} else if (scenarios.length === 0) {
  verdict = 'blocked';
  blocker = 'сценарии не написаны: scenarios/*.spec.ts пуст';
} else if (scenarios.some(failed)) {
  verdict = 'fail';
}

const defects = scenarios.filter(failed).map(t => ({
  scenario: t.id,
  ac: t.ac,
  error: t.error,
  evidence: t.attachments,
}));

write({ verdict, blocker, scenarios, preflight, defects });

function write(result) {
  const out = {
    verdict: result.verdict,
    next_owner: result.verdict === 'pass' ? 'none' : result.verdict === 'fail' ? 'developer' : 'user',
    stand: process.env.STAND_URL ?? '',
    generated_at: new Date().toISOString(),
    ...result,
  };
  writeFileSync(join(runDir, 'result.json'), JSON.stringify(out, null, 2));
  writeFileSync(join(runDir, 'report.md'), report(out));
  console.log(`verdict: ${out.verdict}${out.blocker ? ` — ${out.blocker}` : ''}`);
}

function report(r) {
  const rows = (r.scenarios ?? []).map(t =>
    `| ${t.id} | ${t.ac.join(', ') || '—'} | ${mark(t.status)} | ${(t.durationMs / 1000).toFixed(1)}s | ${t.attachments.join('<br>') || '—'} |`,
  );
  const lines = [
    `## Проверка стенда`,
    ``,
    `**Стенд:** ${r.stand || '(STAND_URL не задан)'}`,
    `**Вердикт:** ${r.verdict}`,
    r.blocker ? `**Блокер:** ${r.blocker}` : '',
    ``,
    `### Сценарии`,
    ``,
    `| Сценарий | AC | Результат | Время | Артефакты |`,
    `| --- | --- | --- | --- | --- |`,
    ...(rows.length ? rows : ['| — | — | — | — | — |']),
    ``,
  ];
  if (r.defects?.length) {
    lines.push(`### Дефекты`, ``);
    r.defects.forEach((d, i) => {
      lines.push(`${i + 1}. **${d.scenario}** (${d.ac.join(', ') || 'без AC'})`, `   ${d.error || 'без текста ошибки'}`);
      if (d.evidence.length) lines.push(`   Артефакты: ${d.evidence.join(', ')}`);
    });
    lines.push(``);
  }
  return lines.filter(l => l !== null).join('\n');
}

function mark(status) {
  return status === 'passed' ? 'pass' : status === 'skipped' ? 'skipped' : `FAIL (${status})`;
}

function firstLine(msg) {
  if (!msg) return '';
  return String(msg).replace(/\u001b\[[0-9;]*m/g, '').split('\n').find(l => l.trim()) ?? '';
}
