#!/usr/bin/env node
/**
 * QA-прогон с записью видео. Тест-кейсы выполняются по очереди в одной
 * вкладке браузера, поверх страницы — оверлей с кейсом, шагом, ожидаемым
 * результатом и итогом каждой проверки. Одна вкладка — одно непрерывное видео.
 *
 * Результат в каталоге прогона: video.webm, report.md, results.json,
 * chapters.vtt (субтитры по шагам) и failures/<ID>.png для непройденных кейсов.
 * Процесс работы с навыком — skills/qa-video/SKILL.md.
 *
 *   node skills/qa-video/scripts/qa-video.mjs run <suite.mjs> [--only TC-01,TC-03]
 *        [--fast] [--no-video] [--headed] [--mp4] [--channel chrome|msedge|chromium] [--out <dir>]
 *   node skills/qa-video/scripts/qa-video.mjs probe <url> [--name <имя>] [--out <dir>]
 *   node skills/qa-video/scripts/qa-video.mjs frames <каталог прогона>
 *
 * Код выхода run: 0 — непройденных кейсов нет, 1 — есть непройденные,
 * 2 — прогон не состоялся (ошибка сценария, браузер не запустился).
 */
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { basename, dirname, isAbsolute, join, relative, resolve, sep } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { fileURLToPath, pathToFileURL } from "node:url";
import { parseArgs } from "node:util";
import { chromium, expect } from "@playwright/test";
import { installOverlay } from "./overlay.mjs";

/**
 * @typedef {object} QaCase
 * @property {string} id Идентификатор из test-cases.md, например `TC-03`.
 * @property {string} title Что проверяется — одной фразой.
 * @property {string} [kind] Тип: позитивный, негативный, граничный, отказ сервера…
 * @property {string} [priority] Приоритет: высокий, средний, низкий.
 * @property {string[]} [ac] Критерии приёмки, которые покрывает кейс.
 * @property {string} [preconditions] Предусловия — показываются на карточке кейса.
 * @property {string} [expected] Ожидаемый результат из критериев, а не из текущего поведения.
 * @property {string} [skip] Причина, по которой кейс не автоматизирован.
 * @property {string} [defect] Подтверждённый дефект продукта (ключ или суть) для непройденного кейса.
 * @property {(ctx: QaContext) => Promise<void>} [run] Сценарий кейса.
 */

/**
 * @typedef {object} QaSuite
 * @property {string} title Заголовок прогона: ключ задачи и суть.
 * @property {string} baseURL Адрес приложения, например `http://localhost:4102`.
 * @property {string} [app] Приложение: `ux-01-public-portal`, `ux-02-workforce-portal`.
 * @property {string} [environment] Строка окружения для заставки и отчёта — когда прогон идёт по нескольким приложениям.
 * @property {{ width: number, height: number }} [viewport] Размер окна и видео, по умолчанию 1280×720.
 * @property {string} [locale] По умолчанию `ru-RU`.
 * @property {string} [timezoneId] По умолчанию `Europe/Moscow`.
 * @property {number} [expectTimeout] Тайм-аут `expect`, мс; по умолчанию 5000.
 * @property {number} [actionTimeout] Тайм-аут действий Playwright, мс; по умолчанию 10000.
 * @property {Partial<typeof PACE_NORMAL>} [pace] Темп видео: паузы в мс.
 * @property {string} [channel] Браузер: `chrome`, `msedge`, `chromium`.
 * @property {import("@playwright/test").BrowserContextOptions} [contextOptions]
 * @property {(ctx: QaContext) => Promise<void>} [beforeEach] Общая подготовка каждого кейса.
 * @property {QaCase[]} cases
 */

/**
 * @typedef {object} QaContext
 * @property {import("@playwright/test").Page} page
 * @property {import("@playwright/test").BrowserContext} context
 * @property {typeof expect} expect
 * @property {ReturnType<typeof createQa>} qa
 */

/** Результаты навыков живут в artifacts/<навык>/ корня репозитория (каталог в .gitignore). */
const REPO_ROOT = fileURLToPath(new URL("../../../", import.meta.url));
const ARTIFACTS_DIR = join(REPO_ROOT, "artifacts", "qa-video");

const DEFAULT_VIEWPORT = { width: 1280, height: 720 };
const DEFAULT_LOCALE = "ru-RU";
const DEFAULT_TIME_ZONE = "Europe/Moscow";

/** Паузы, мс: видео должно читаться человеком, а не пролетать. */
const PACE_NORMAL = {
  slowMo: 60,
  intro: 3500,
  card: 2600,
  skipCard: 2400,
  step: 450,
  check: 650,
  note: 1100,
  highlight: 450,
  typeDelay: 55,
  api: 2800,
  stamp: 1500,
  stampFail: 3800,
  outro: 6000,
};
const PACE_FAST = Object.fromEntries(Object.keys(PACE_NORMAL).map((key) => [key, 0]));

const STATUS_MARK = { passed: "✓", failed: "✗", skipped: "⊘" };
const STATUS_TEXT = {
  passed: "✅ пройден",
  failed: "❌ не пройден",
  skipped: "⏭ вне автоматизации",
};
const ANSI_ESCAPE = new RegExp(`${String.fromCharCode(27)}\\[[0-9;]*m`, "g");

const log = (line = "") => process.stdout.write(`${line}\n`);
const pause = (ms) => (ms > 0 ? delay(ms) : Promise.resolve());
const firstLine = (error) =>
  (error instanceof Error ? error.message : String(error)).replace(ANSI_ESCAPE, "").split("\n")[0];

// ─── команды ────────────────────────────────────────────────────────────────

const COMMANDS = { run: runCommand, probe: probeCommand, frames: framesCommand };

const [commandName, ...commandArgs] = process.argv.slice(2);
const command = COMMANDS[commandName];

if (command === undefined) {
  process.stderr.write(
    [
      "Использование:",
      "  qa-video.mjs run <suite.mjs> [--only TC-01,TC-02] [--fast] [--no-video] [--headed] [--mp4]",
      "                               [--channel chrome|msedge|chromium] [--out <dir>]",
      "  qa-video.mjs probe <url> [--name <имя>] [--out <dir>]",
      "  qa-video.mjs frames <каталог прогона>",
      "",
    ].join("\n"),
  );
  process.exitCode = 2;
} else {
  try {
    process.exitCode = await command(commandArgs);
  } catch (error) {
    const text = error instanceof Error ? (error.stack ?? error.message) : String(error);
    process.stderr.write(`qa-video: ${text.replace(ANSI_ESCAPE, "")}\n`);
    process.exitCode = 2;
  }
}

async function runCommand(argv) {
  const { values, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: {
      only: { type: "string" },
      fast: { type: "boolean", default: false },
      "no-video": { type: "boolean", default: false },
      headed: { type: "boolean", default: false },
      mp4: { type: "boolean", default: false },
      channel: { type: "string" },
      out: { type: "string" },
    },
  });
  if (positionals.length === 0) throw new Error("не указан файл сценариев: run <suite.mjs>");

  const suiteFile = resolve(positionals[0]);
  const { default: suite } = await import(pathToFileURL(suiteFile).href);
  assertSuite(suite, suiteFile);

  let cases = suite.cases;
  if (values.only) {
    const only = new Set(values.only.split(",").map((id) => id.trim()));
    const unknown = [...only].filter((id) => !cases.some((testCase) => testCase.id === id));
    if (unknown.length > 0) throw new Error(`в сценариях нет кейсов: ${unknown.join(", ")}`);
    cases = cases.filter((testCase) => only.has(testCase.id));
  }

  const outDir = resolveOutDir(suiteFile, values.out);
  mkdirSync(outDir, { recursive: true });

  const run = await runSuite({
    suite,
    cases,
    outDir,
    fast: values.fast,
    video: !values["no-video"],
    headed: values.headed,
    channel: values.channel ?? suite.channel,
    partial: values.only ? cases.map((testCase) => testCase.id) : null,
  });

  if (values.mp4 && run.videoFile) {
    const converted = convertToMp4(run.videoFile);
    if (converted.ok) run.mp4File = converted.file;
    else log(`MP4 не собран: ${converted.reason}`);
  }

  writeReports(run, outDir);

  const counts = countStatuses(run.results);
  log();
  log(
    `Итог: пройдено ${counts.passed}, не пройдено ${counts.failed}, ` +
      `вне автоматизации ${counts.skipped} из ${run.results.length}`,
  );
  if (run.videoFile) log(`Видео:  ${run.videoFile}`);
  if (run.mp4File) log(`MP4:    ${run.mp4File}`);
  log(`Отчёт:  ${join(outDir, "report.md")}`);
  return counts.failed > 0 ? 1 : 0;
}

async function probeCommand(argv) {
  const { values, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: {
      name: { type: "string", default: "probe" },
      out: { type: "string" },
      channel: { type: "string" },
      headed: { type: "boolean", default: false },
    },
  });
  if (positionals.length === 0) throw new Error("не указан адрес: probe <url>");

  const outDir = resolve(values.out ?? join(ARTIFACTS_DIR, "_probe"));
  mkdirSync(outDir, { recursive: true });

  const { browser } = await launchBrowser({
    channel: values.channel,
    headed: values.headed,
    slowMo: 0,
  });
  try {
    const context = await browser.newContext({
      viewport: DEFAULT_VIEWPORT,
      locale: DEFAULT_LOCALE,
      timezoneId: DEFAULT_TIME_ZONE,
    });
    const page = await context.newPage();
    await page.goto(positionals[0]);
    await page.waitForLoadState("networkidle", { timeout: 10_000 }).catch((error) => {
      log(`networkidle не наступил за 10 с (${firstLine(error)}) — снимок как есть`);
    });

    const screenshot = join(outDir, `${values.name}.png`);
    const ariaFile = join(outDir, `${values.name}.aria.yml`);
    await page.screenshot({ path: screenshot, fullPage: true });
    const aria = await page.locator("body").ariaSnapshot();
    writeFileSync(ariaFile, `${aria}\n`);

    log(aria);
    log();
    log(`URL:       ${page.url()}`);
    log(`Скриншот:  ${screenshot}`);
    log(`ARIA:      ${ariaFile}`);
  } finally {
    await browser.close();
  }
  return 0;
}

async function framesCommand(argv) {
  if (argv.length === 0) throw new Error("не указан каталог прогона: frames <dir>");
  const dir = resolve(argv[0]);
  const results = JSON.parse(readFileSync(join(dir, "results.json"), "utf8"));
  if (!results.video) throw new Error("прогон записан без видео (--no-video)");

  const ffmpeg = findFfmpeg();
  const framesDir = join(dir, "frames");
  rmSync(framesDir, { recursive: true, force: true });
  mkdirSync(framesDir, { recursive: true });

  // Кадр кейса — сразу после его завершения: видны штамп результата,
  // последний шаг на панели и состояние страницы.
  const points = [
    { name: "00-intro", at: 1.5 },
    ...results.cases.map((testCase, index) => ({
      name: `${String(index + 1).padStart(2, "0")}-${testCase.id}`,
      at: testCase.status === "skipped" ? testCase.start + 1 : testCase.end + 0.7,
    })),
    { name: "99-summary", at: Math.max(results.duration - 1.5, 0) },
  ];

  for (const point of points) {
    const file = join(framesDir, `${point.name}.png`);
    const result = spawnSync(
      ffmpeg,
      [
        "-hide_banner",
        "-loglevel",
        "error",
        "-y",
        "-ss",
        point.at.toFixed(2),
        "-i",
        join(dir, results.video),
        "-frames:v",
        "1",
        file,
      ],
      { encoding: "utf8" },
    );
    if (result.status !== 0) throw new Error(`ffmpeg: ${result.stderr || result.error}`);
    log(`${timecode(point.at)}  ${file}`);
  }
  return 0;
}

// ─── прогон ─────────────────────────────────────────────────────────────────

async function runSuite({ suite, cases, outDir, fast, video, headed, channel, partial }) {
  const pace = fast ? PACE_FAST : { ...PACE_NORMAL, ...suite.pace };
  const viewport = suite.viewport ?? DEFAULT_VIEWPORT;
  const rawVideoDir = join(outDir, ".raw-video");
  rmSync(join(outDir, "failures"), { recursive: true, force: true });
  rmSync(join(outDir, "frames"), { recursive: true, force: true });

  const launched = await launchBrowser({ channel, headed, slowMo: pace.slowMo });
  const browser = launched.browser;
  const context = await browser.newContext({
    baseURL: suite.baseURL,
    viewport,
    locale: suite.locale ?? DEFAULT_LOCALE,
    timezoneId: suite.timezoneId ?? DEFAULT_TIME_ZONE,
    ...(video ? { recordVideo: { dir: rawVideoDir, size: viewport } } : {}),
    ...suite.contextOptions,
  });
  context.setDefaultTimeout(suite.actionTimeout ?? 10_000);

  const state = {
    dock: "bottom",
    case: null,
    step: null,
    cursor: null,
    progress: { index: 0, total: cases.length, passed: 0, failed: 0, skipped: 0 },
  };
  await context.exposeBinding("__qaPullState", () => state);
  await context.addInitScript(installOverlay);

  const page = await context.newPage();
  const startedAt = Date.now();
  const clock = () => (Date.now() - startedAt) / 1000;
  const overlay = createOverlay(page, state, viewport);
  const expectWithTimeout = expect.configure({ timeout: suite.expectTimeout ?? 5000 });

  const run = {
    suite,
    cases,
    outDir,
    partial,
    fast,
    viewport,
    browserName: `${launched.channel} ${browser.version()}`,
    startedAt: new Date(startedAt),
    results: [],
    duration: 0,
    videoFile: null,
    mp4File: null,
  };

  log(`${suite.title} — ${cases.length} кейс(ов), ${run.browserName}, ${suite.baseURL}`);

  await showBlankStage(page, overlay);
  await overlay.card(introCard(run));
  await pause(pace.intro);
  await overlay.card(null);

  for (const [index, testCase] of cases.entries()) {
    const record = {
      id: testCase.id,
      title: testCase.title,
      kind: testCase.kind ?? null,
      priority: testCase.priority ?? null,
      ac: testCase.ac ?? [],
      preconditions: testCase.preconditions ?? null,
      expected: testCase.expected ?? null,
      defect: testCase.defect ?? null,
      reason: null,
      status: "passed",
      start: clock(),
      end: 0,
      steps: [],
      softFailures: [],
      error: null,
      screenshot: null,
    };
    run.results.push(record);
    state.progress.index = index + 1;
    state.case = {
      id: testCase.id,
      title: testCase.title,
      kind: testCase.kind,
      priority: testCase.priority,
      ac: testCase.ac,
      expected: testCase.expected,
    };
    state.step = null;
    state.dock = "bottom";
    await overlay.render();
    log(`▶ ${testCase.id} ${testCase.title}`);

    if (testCase.skip) {
      record.status = "skipped";
      record.reason = testCase.skip;
      state.progress.skipped += 1;
      await overlay.card(caseCard(testCase, index, cases.length));
      await pause(pace.skipCard);
      await overlay.card(null);
      record.end = clock();
      log(`  ⊘ вне автоматизации: ${testCase.skip}`);
      continue;
    }

    await overlay.card(caseCard(testCase, index, cases.length));
    await pause(pace.card);
    await overlay.card(null);

    const qa = createQa({ page, context, overlay, state, pace, record, clock, fast });
    const ctx = { page, context, expect: expectWithTimeout, qa };
    try {
      if (suite.beforeEach) await suite.beforeEach(ctx);
      await testCase.run(ctx);
      qa.finish("passed");
      if (record.softFailures.length > 0) {
        record.status = "failed";
        record.error = record.softFailures.join("\n\n");
      }
    } catch (error) {
      qa.finish("failed", error);
      record.status = "failed";
      record.error = formatError(error);
    }

    if (record.status === "failed") {
      const file = join(outDir, "failures", `${testCase.id}.png`);
      mkdirSync(dirname(file), { recursive: true });
      await page
        .screenshot({ path: file })
        .then(() => {
          record.screenshot = relative(outDir, file).split(sep).join("/");
        })
        .catch((error) => log(`  скриншот отказа не снят: ${firstLine(error)}`));
    }
    await page.unrouteAll({ behavior: "ignoreErrors" });
    record.end = clock();
    state.progress[record.status] += 1;

    await overlay.api(null);
    await overlay.render();
    await overlay.stamp(stampFor(record));
    await pause(record.status === "passed" ? pace.stamp : pace.stampFail);
    await overlay.stamp(null);
    log(`  ${STATUS_MARK[record.status]} ${record.status === "passed" ? "пройден" : "НЕ ПРОЙДЕН"}`);
    if (record.error) log(indent(record.error, "    "));
  }

  state.case = null;
  state.step = null;
  await showBlankStage(page, overlay);
  await overlay.card(summaryCard(run));
  await pause(pace.outro);
  run.duration = clock();

  const recording = page.video();
  await context.close();
  if (recording) {
    run.videoFile = join(outDir, "video.webm");
    await recording.saveAs(run.videoFile);
    await recording.delete();
    rmSync(rawVideoDir, { recursive: true, force: true });
  }
  await browser.close();
  return run;
}

async function launchBrowser({ channel, headed, slowMo }) {
  // Браузеры Playwright в среде разработки не скачиваются (README), поэтому
  // сначала — установленные Chrome и Edge, затем — кэш Playwright.
  const candidates = channel ? [channel] : ["chrome", "msedge", "chromium"];
  const failures = [];
  for (const candidate of candidates) {
    try {
      const browser = await chromium.launch({
        channel: candidate === "chromium" ? undefined : candidate,
        headless: !headed,
        slowMo,
      });
      return { browser, channel: candidate };
    } catch (error) {
      failures.push(`  ${candidate}: ${firstLine(error)}`);
    }
  }
  throw new Error(`браузер не запустился:\n${failures.join("\n")}`);
}

async function showBlankStage(page, overlay) {
  await page.setContent(
    '<!doctype html><html lang="ru"><head><meta charset="utf-8"></head>' +
      '<body style="margin:0;background:#0b1120"></body></html>',
  );
  // setContent не навигация: init-скрипт не срабатывает, ставим оверлей сами.
  await overlay.install();
  await overlay.render();
  // На заставке и итоге курсору указывать не на что.
  await overlay.cursor(null);
}

// ─── оверлей ────────────────────────────────────────────────────────────────

function createOverlay(page, state, viewport) {
  const call = (method, payload) =>
    tolerate(
      page.evaluate(
        ([name, argument]) => window.__qaOverlay?.[name]?.(argument),
        [method, payload],
      ),
    );

  return {
    install: () => tolerate(page.evaluate(installOverlay)),
    render: () => call("render", state),
    toast: (kind, text) => call("toast", { kind, text }),
    card: (payload) => call("card", payload),
    stamp: (payload) => call("stamp", payload),
    api: (payload) => call("api", payload),
    highlight: (payload) => call("highlight", payload),
    cursor: (payload) => call("cursor", payload),
    /** Переносит панель к противоположному краю, если она закрывает элемент. */
    async avoid(box) {
      const zone = 150;
      let dock = state.dock;
      if (box.y + box.height > viewport.height - zone) dock = "top";
      else if (box.y < zone) dock = "bottom";
      if (dock !== state.dock) {
        state.dock = dock;
        await call("render", state);
      }
    },
  };
}

/**
 * Вызовы оверлея не должны ронять прогон: при навигации контекст страницы
 * исчезает, и новый документ сам заберёт состояние через `__qaPullState`.
 */
async function tolerate(promise) {
  try {
    return await promise;
  } catch (error) {
    if (process.env.QA_VIDEO_DEBUG) process.stderr.write(`[overlay] ${firstLine(error)}\n`);
    return undefined;
  }
}

function introCard(run) {
  const { suite, cases } = run;
  const automated = cases.filter((testCase) => !testCase.skip).length;
  const environment = describeEnvironment(suite);
  return {
    eyebrow: "QA-прогон · видеопротокол",
    title: suite.title,
    sections: [
      {
        label: "Окружение",
        text: `${environment}\n${run.browserName} · ${run.viewport.width}×${run.viewport.height}`,
      },
      { label: "Дата", text: formatDate(run.startedAt, suite.timezoneId) },
      {
        label: "Объём",
        text:
          `Тест-кейсов: ${cases.length}; автоматизировано: ${automated}, ` +
          `вне автоматизации: ${cases.length - automated}` +
          (run.partial ? " (частичный прогон)" : ""),
      },
    ],
    footer:
      "Панель внизу — текущий кейс, шаг и ожидаемый результат. " +
      "Справа вверху — отметки проверок.",
  };
}

function caseCard(testCase, index, total) {
  const eyebrow = [
    `Кейс ${index + 1} из ${total}`,
    testCase.id,
    testCase.kind,
    testCase.priority ? `приоритет: ${testCase.priority}` : null,
    testCase.ac?.length ? testCase.ac.join(", ") : null,
  ]
    .filter(Boolean)
    .join(" · ");
  return {
    eyebrow,
    title: testCase.title,
    sections: [
      { label: "Предусловия", text: testCase.preconditions },
      { label: "Ожидаемый результат", text: testCase.expected },
      { label: "Вне автоматизации", text: testCase.skip },
    ],
  };
}

function stampFor(record) {
  if (record.status === "passed") return { tone: "pass", title: `✓ ${record.id} пройден` };
  return {
    tone: "fail",
    title: `✗ ${record.id} не пройден`,
    note: record.defect ? `Дефект: ${record.defect}` : null,
    detail: record.error,
  };
}

function summaryCard(run) {
  const counts = countStatuses(run.results);
  const parts = [`не пройдено ${counts.failed}`];
  if (counts.skipped > 0) parts.push(`вне автоматизации ${counts.skipped}`);
  return {
    eyebrow: `Итог прогона · ${run.suite.title}`,
    title: `Пройдено ${counts.passed} из ${run.results.length} · ${parts.join(" · ")}`,
    rows: run.results.map((record) => ({
      status: record.status,
      mark: STATUS_MARK[record.status],
      id: record.id,
      text: record.title,
      note: timecode(record.start),
    })),
    footer:
      counts.failed > 0
        ? "Причины отказов, шаги и скриншоты — в report.md рядом с видео."
        : "Все автоматизированные кейсы пройдены. Подробности — в report.md.",
  };
}

// ─── API сценария ───────────────────────────────────────────────────────────

function createQa({ page, context, overlay, state, pace, record, clock, fast }) {
  let openStep = null;

  function finishStep(status, error) {
    if (openStep === null) return;
    openStep.status = status;
    openStep.end = clock();
    if (error !== undefined) openStep.error = formatError(error);
    openStep = null;
  }

  async function beginStep(kind, title) {
    finishStep("passed");
    const step = {
      n: record.steps.length + 1,
      kind,
      title,
      status: "running",
      start: clock(),
      end: null,
      error: null,
    };
    record.steps.push(step);
    openStep = step;
    state.step = { n: step.n, kind, title };
    await overlay.api(null);
    await overlay.render();
    log(`  ${kind === "check" ? "◎" : "·"} ${title}`);
    return step;
  }

  async function reveal(locator, label, { move }) {
    await locator.scrollIntoViewIfNeeded();
    const box = await locator.boundingBox();
    if (box === null) return;
    await overlay.avoid(box);
    await overlay.highlight({ box, label, ms: pace.highlight + 1000 });
    if (move) {
      const x = box.x + box.width / 2;
      const y = box.y + box.height / 2;
      await page.mouse.move(x, y, { steps: fast ? 1 : 14 });
      state.cursor = { x, y };
    }
    await pause(pace.highlight);
  }

  return {
    /** Шаг сценария. С функцией — выполняет её; без — только объявляет шаг на панели. */
    async step(title, action) {
      const step = await beginStep("step", title);
      if (action === undefined) return undefined;
      try {
        const value = await action();
        if (step.status === "running") finishStep("passed");
        await pause(pace.step);
        return value;
      } catch (error) {
        if (step.status === "running") finishStep("failed", error);
        throw error;
      }
    },

    /**
     * Проверка ожидаемого результата. Отказ завершает кейс; с `{ soft: true }`
     * кейс продолжается, но в итоге считается непройденным.
     */
    async check(title, assertion, { soft = false } = {}) {
      const step = await beginStep("check", title);
      try {
        await assertion();
        finishStep("passed");
        await overlay.toast("pass", title);
        await pause(pace.check);
      } catch (error) {
        if (step.status === "running") finishStep("failed", error);
        await overlay.toast("fail", title);
        if (!soft) throw error;
        record.softFailures.push(`${title}\n${formatError(error)}`);
        await pause(pace.check);
      }
    },

    /** Пояснение для зрителя: всплывает справа и попадает в лог. */
    async note(text) {
      log(`    i ${text}`);
      await overlay.toast("info", text);
      await pause(pace.note);
    },

    /** Клик с подсветкой элемента и видимым движением курсора. */
    async click(locator, { label, ...options } = {}) {
      await reveal(locator, label, { move: true });
      await locator.click(options);
    },

    /** Ввод «как человек»: посимвольно, чтобы на видео было видно набор. */
    async type(locator, text, { label } = {}) {
      await reveal(locator, label, { move: true });
      await locator.click();
      await locator.fill("");
      if (pace.typeDelay > 0) await locator.pressSequentially(text, { delay: pace.typeDelay });
      else await locator.fill(text);
    },

    async hover(locator, { label } = {}) {
      await reveal(locator, label, { move: true });
      await locator.hover();
    },

    /** Подсвечивает элемент без действия — показать зрителю, куда смотреть. */
    async highlight(locator, label) {
      await reveal(locator, label, { move: false });
    },

    async press(key) {
      await overlay.toast("action", `Клавиша ${key}`);
      await page.keyboard.press(key);
      await pause(pace.highlight);
    },

    /**
     * Подмена ответа API на время кейса (снимается автоматически).
     * `spec` — объект или функция `(request) => объект | null`; null пропускает
     * запрос дальше. Поля объекта: `status`, `json`, `problem` (Problem Details),
     * `body` + `contentType`, `headers`, `delayMs`, `abort`, `passthrough`.
     */
    async mockApi(url, spec, { label, times } = {}) {
      const respond = typeof spec === "function" ? spec : () => spec;
      await page.route(
        url,
        async (route) => {
          try {
            const reply = await respond(route.request());
            if (reply?.delayMs) await delay(reply.delayMs);
            if (!reply || reply.passthrough) {
              await route.fallback();
              return;
            }
            if (reply.abort) {
              await route.abort(typeof reply.abort === "string" ? reply.abort : "failed");
              return;
            }
            const isProblem = reply.problem !== undefined;
            const isJson = reply.body === undefined;
            await route.fulfill({
              status: reply.status ?? (isProblem ? (reply.problem.status ?? 500) : 200),
              headers: {
                "content-type":
                  reply.contentType ??
                  (isProblem
                    ? "application/problem+json"
                    : isJson
                      ? "application/json"
                      : "text/plain; charset=utf-8"),
                ...reply.headers,
              },
              body: isJson
                ? JSON.stringify(isProblem ? reply.problem : (reply.json ?? null))
                : reply.body,
            });
          } catch (error) {
            // Страница ушла, пока ответ ждал задержки: отвечать уже некому.
            log(`    мок не ответил: ${firstLine(error)}`);
          }
        },
        times === undefined ? undefined : { times },
      );
      await overlay.toast(
        "info",
        `Мок API: ${label ?? (typeof url === "string" ? url : "подмена ответа")}`,
      );
    },

    /** Прямой вызов API с показом запроса и ответа на панели. Cookie — общие со страницей. */
    async api(method, url, { data, headers, label } = {}) {
      const response = await page.request.fetch(url, {
        method,
        data,
        headers,
        failOnStatusCode: false,
      });
      const text = await response.text();
      const body = parseJson(text);
      await overlay.api({
        method,
        url: label ?? url,
        status: response.status(),
        request: data === undefined ? null : pretty(data),
        response: pretty(body).slice(0, 4000),
      });
      await pause(pace.api);
      return { status: response.status(), headers: response.headers(), body };
    },

    /** Чистый лист между кейсами: cookie, localStorage и sessionStorage. */
    async resetSession() {
      await context.clearCookies();
      await tolerate(
        page.evaluate(() => {
          localStorage.clear();
          sessionStorage.clear();
        }),
      );
    },

    /** Закрепить панель сверху или снизу, если она мешает увидеть результат. */
    async dock(position) {
      state.dock = position;
      await overlay.render();
    },

    /** Пауза для зрителя; в режиме --fast пропускается. */
    pause: (ms) => pause(fast ? 0 : ms),

    /** Для раннера: закрыть открытый шаг итогом кейса. */
    finish: (status, error) => finishStep(status, error),
  };
}

// ─── отчёты ─────────────────────────────────────────────────────────────────

function writeReports(run, outDir) {
  const results = {
    title: run.suite.title,
    app: run.suite.app ?? null,
    baseURL: run.suite.baseURL,
    browser: run.browserName,
    viewport: run.viewport,
    startedAt: run.startedAt.toISOString(),
    duration: run.duration,
    partial: run.partial,
    fast: run.fast,
    video: run.videoFile ? basename(run.videoFile) : null,
    mp4: run.mp4File ? basename(run.mp4File) : null,
    cases: run.results.map(({ softFailures, ...record }) => record),
  };
  writeFileSync(join(outDir, "results.json"), `${JSON.stringify(results, null, 2)}\n`);
  writeFileSync(join(outDir, "report.md"), renderReport(run));
  const subtitles = join(outDir, "chapters.vtt");
  if (run.videoFile) writeFileSync(subtitles, renderVtt(run));
  else rmSync(subtitles, { force: true });
}

function renderReport(run) {
  const { suite, results } = run;
  const counts = countStatuses(results);
  const lines = [
    `# QA-прогон: ${suite.title}`,
    "",
    `- Дата: ${formatDate(run.startedAt, suite.timezoneId)}`,
    `- Приложение: ${describeEnvironment(suite)}`,
    `- Браузер: ${run.browserName}, ${run.viewport.width}×${run.viewport.height}`,
  ];
  if (run.videoFile) {
    const extra = run.mp4File ? `, [${basename(run.mp4File)}](${basename(run.mp4File)})` : "";
    lines.push(
      `- Видео: [video.webm](video.webm)${extra}, ${timecode(run.duration)}; субтитры по шагам — [chapters.vtt](chapters.vtt)`,
    );
  } else {
    lines.push("- Видео: не записывалось (`--no-video`)");
  }
  if (run.partial) lines.push(`- Частичный прогон: ${run.partial.join(", ")}`);
  if (run.fast)
    lines.push("- Режим `--fast`: без пауз, тайм-коды не соответствуют чистовому видео");

  lines.push(
    "",
    "## Итог",
    "",
    "| Всего | ✅ Пройдено | ❌ Не пройдено | ⏭ Вне автоматизации |",
    "| --- | --- | --- | --- |",
    `| ${results.length} | ${counts.passed} | ${counts.failed} | ${counts.skipped} |`,
    "",
    "## Тест-кейсы",
    "",
    "| ID | Тайм-код | Кейс | Тип | Приоритет | AC | Результат |",
    "| --- | --- | --- | --- | --- | --- | --- |",
  );
  for (const record of results) {
    lines.push(
      `| ${[
        record.id,
        timecode(record.start),
        record.title,
        record.kind ?? "",
        record.priority ?? "",
        record.ac.join(", "),
        STATUS_TEXT[record.status],
      ]
        .map(cell)
        .join(" | ")} |`,
    );
  }

  const failed = results.filter((record) => record.status === "failed");
  if (failed.length > 0) {
    lines.push("", "## Не пройдено");
    for (const record of failed) {
      const failedStep = record.steps.find((step) => step.status === "failed");
      lines.push("", `### ${record.id} · ${record.title}`, "");
      lines.push(`- Тайм-код: ${timecode(record.start)}`);
      if (failedStep) lines.push(`- Шаг ${failedStep.n}: ${failedStep.title}`);
      if (record.expected) lines.push(`- Ожидалось: ${record.expected}`);
      if (record.defect) lines.push(`- Дефект: ${record.defect}`);
      if (record.screenshot) lines.push(`- Скриншот: [${record.screenshot}](${record.screenshot})`);
      lines.push("", "```text", record.error ?? "", "```");
    }
  }

  const skipped = results.filter((record) => record.status === "skipped");
  if (skipped.length > 0) {
    lines.push("", "## Вне автоматизации", "");
    for (const record of skipped)
      lines.push(`- **${record.id}** ${record.title} — ${record.reason}`);
  }

  lines.push("", "## Шаги");
  for (const record of results) {
    lines.push("", `### ${record.id} · ${record.title} — ${STATUS_TEXT[record.status]}`, "");
    if (record.preconditions) lines.push(`Предусловия: ${record.preconditions}`, "");
    if (record.expected) lines.push(`Ожидаемый результат: ${record.expected}`, "");
    if (record.status === "skipped") {
      lines.push(`Не автоматизирован: ${record.reason}`);
      continue;
    }
    for (const step of record.steps) {
      const mark = step.status === "failed" ? "❌" : step.status === "passed" ? "✅" : "▫️";
      const kind = step.kind === "check" ? "Проверка" : "Шаг";
      lines.push(`${step.n}. \`${timecode(step.start)}\` ${mark} ${kind}: ${step.title}`);
    }
  }
  return `${lines.join("\n")}\n`;
}

function renderVtt(run) {
  const cues = [];
  for (const record of run.results) {
    const firstStep = record.steps[0];
    cues.push({
      start: record.start,
      end: firstStep ? firstStep.start : record.end,
      text: `${record.id} · ${record.title}`,
    });
    record.steps.forEach((step, index) => {
      const next = record.steps[index + 1];
      const kind = step.kind === "check" ? "Проверка" : "Шаг";
      cues.push({
        start: step.start,
        end: step.end ?? (next ? next.start : record.end),
        text: `${record.id} · ${kind} ${step.n}. ${step.title}`,
      });
    });
  }
  const body = cues
    .filter((cue) => cue.end > cue.start)
    .map((cue, index) => `${index + 1}\n${vttTime(cue.start)} --> ${vttTime(cue.end)}\n${cue.text}`)
    .join("\n\n");
  return `WEBVTT\n\n${body}\n`;
}

function convertToMp4(webm) {
  const probe = spawnSync("ffmpeg", ["-hide_banner", "-encoders"], { encoding: "utf8" });
  if (probe.status !== 0) return { ok: false, reason: "в PATH нет ffmpeg" };
  if (!probe.stdout.includes("libx264")) return { ok: false, reason: "ffmpeg собран без libx264" };
  const file = webm.replace(/\.webm$/, ".mp4");
  const result = spawnSync(
    "ffmpeg",
    [
      "-hide_banner",
      "-loglevel",
      "error",
      "-y",
      "-i",
      webm,
      "-c:v",
      "libx264",
      "-pix_fmt",
      "yuv420p",
      "-crf",
      "23",
      "-movflags",
      "+faststart",
      file,
    ],
    { encoding: "utf8" },
  );
  return result.status === 0
    ? { ok: true, file }
    : { ok: false, reason: result.stderr || `код ${result.status}` };
}

function findFfmpeg() {
  if (spawnSync("ffmpeg", ["-version"], { stdio: "ignore" }).status === 0) return "ffmpeg";
  const cacheRoots = [
    process.env.PLAYWRIGHT_BROWSERS_PATH,
    process.platform === "win32"
      ? join(process.env.LOCALAPPDATA ?? join(homedir(), "AppData", "Local"), "ms-playwright")
      : process.platform === "darwin"
        ? join(homedir(), "Library", "Caches", "ms-playwright")
        : join(homedir(), ".cache", "ms-playwright"),
  ].filter(Boolean);
  for (const root of cacheRoots) {
    const builds = existsSync(root)
      ? readdirSync(root)
          .filter((name) => name.startsWith("ffmpeg"))
          .sort()
          .reverse()
      : [];
    for (const build of builds) {
      for (const binary of ["ffmpeg-win64.exe", "ffmpeg-mac", "ffmpeg-linux"]) {
        const candidate = join(root, build, binary);
        if (existsSync(candidate)) return candidate;
      }
    }
  }
  throw new Error("ffmpeg не найден ни в PATH, ни в кэше браузеров Playwright");
}

// ─── мелочи ─────────────────────────────────────────────────────────────────

function assertSuite(suite, file) {
  const problems = [];
  if (suite === null || typeof suite !== "object") {
    problems.push("нет export default с описанием прогона");
  } else {
    if (typeof suite.title !== "string") problems.push("title — строка");
    if (typeof suite.baseURL !== "string")
      problems.push("baseURL — строка, например http://localhost:4102");
    if (!Array.isArray(suite.cases) || suite.cases.length === 0) {
      problems.push("cases — непустой массив");
    } else {
      const seen = new Set();
      suite.cases.forEach((testCase, index) => {
        const name = testCase?.id ?? `cases[${index}]`;
        if (typeof testCase?.id !== "string") problems.push(`${name}: нет id`);
        else if (seen.has(testCase.id)) problems.push(`${name}: id повторяется`);
        seen.add(testCase?.id);
        if (typeof testCase?.title !== "string") problems.push(`${name}: нет title`);
        if (!testCase?.skip && typeof testCase?.run !== "function") {
          problems.push(`${name}: нужен run() или skip с причиной`);
        }
      });
    }
  }
  if (problems.length > 0) throw new Error(`${file}:\n  ${problems.join("\n  ")}`);
}

function resolveOutDir(suiteFile, out) {
  if (out) return resolve(out);
  const suiteDir = dirname(suiteFile);
  const inside = relative(ARTIFACTS_DIR, suiteDir);
  if (inside !== "" && !inside.startsWith("..") && !isAbsolute(inside)) return suiteDir;
  return join(ARTIFACTS_DIR, basename(suiteFile).replace(/\.[cm]?[jt]s$/, ""));
}

function describeEnvironment(suite) {
  return suite.environment ?? [suite.app, suite.baseURL].filter(Boolean).join(" · ");
}

function countStatuses(results) {
  const counts = { passed: 0, failed: 0, skipped: 0 };
  for (const record of results) counts[record.status] += 1;
  return counts;
}

function formatError(error) {
  const raw = (error instanceof Error ? error.message : String(error)).replace(ANSI_ESCAPE, "");
  const lines = raw.split("\n").map((line) => line.trimEnd());
  const callLog = lines.findIndex((line) => line.trim().startsWith("Call log:"));
  const kept = callLog === -1 ? lines : lines.slice(0, callLog);
  return kept
    .filter((line, index) => line !== "" || (index > 0 && kept[index - 1] !== ""))
    .join("\n")
    .trim()
    .slice(0, 1500);
}

function parseJson(text) {
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}

function pretty(value) {
  return typeof value === "string" ? value : JSON.stringify(value, null, 2);
}

function cell(value) {
  return String(value).replaceAll("|", "\\|").replaceAll("\n", " ");
}

function indent(text, prefix) {
  return text
    .split("\n")
    .map((line) => prefix + line)
    .join("\n");
}

function formatDate(date, timeZone) {
  return new Intl.DateTimeFormat(DEFAULT_LOCALE, {
    dateStyle: "long",
    timeStyle: "short",
    timeZone: timeZone ?? DEFAULT_TIME_ZONE,
  }).format(date);
}

function timecode(seconds) {
  const total = Math.max(0, Math.floor(seconds));
  const minutes = String(Math.floor(total / 60)).padStart(2, "0");
  return `${minutes}:${String(total % 60).padStart(2, "0")}`;
}

function vttTime(seconds) {
  const ms = Math.max(0, Math.round(seconds * 1000));
  const hours = String(Math.floor(ms / 3_600_000)).padStart(2, "0");
  const minutes = String(Math.floor((ms % 3_600_000) / 60_000)).padStart(2, "0");
  const secs = String(Math.floor((ms % 60_000) / 1000)).padStart(2, "0");
  return `${hours}:${minutes}:${secs}.${String(ms % 1000).padStart(3, "0")}`;
}
