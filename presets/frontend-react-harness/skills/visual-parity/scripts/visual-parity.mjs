#!/usr/bin/env node
/**
 * Визуальная сверка с эталоном: макетом Figma, прототипом, скриншотом или
 * снимком «до» рефакторинга. Эталон и текущий экран накладываются инверсией,
 * разница собирается в тепловую карту и в области с подсказкой, что это —
 * особенность рендеринга или расхождение реализации. Для каждой области —
 * элемент DOM, его стили, отрисованный шрифт и ближайшие токены кита.
 * Процесс работы с навыком — skills/visual-parity/SKILL.md.
 *
 * Результат в каталоге сверки: overview.png, heatmap.png, inverted-overlay.png,
 * difference.png, reference.png, current.png, regions/R01.png…, report.md,
 * results.json и viewer.html (интерактивное сравнение).
 *
 *   node skills/visual-parity/scripts/visual-parity.mjs compare --ref <png|url> --cur <png|url> [ключи]
 *   node skills/visual-parity/scripts/visual-parity.mjs run <suite.mjs> [--only id1,id2] [--channel …] [--out <dir>]
 *   node skills/visual-parity/scripts/visual-parity.mjs capture <url> [--name <имя>] [ключи снимка]
 *
 * Ключи снимка: --viewport 1440x900, --scale 2, --selector <css>, --full-page | --no-full-page,
 *   --wait-for <css>, --channel chrome|msedge|chromium, --headed.
 * Ключи сравнения: --name <slug>, --title <текст>, --mask <css,css>, --ignore x,y,w,h;x,y,w,h,
 *   --offset dx,dy, --align <px>, --fit width, --threshold 0.03, --shift 1, --merge 8,
 *   --min-region 24, --max-regions 30, --mass-tolerance 0.12, --ref-selector <css>, --out <dir>.
 *
 * Код выхода compare и run: 0 — реальных отличий нет, 1 — есть,
 * 2 — сверка не состоялась (нет файла, страница не открылась, браузер не запустился).
 */
import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { basename, dirname, extname, isAbsolute, join, relative, resolve, sep } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { parseArgs } from "node:util";
import { chromium } from "@playwright/test";
import { analyzeInPage } from "./analyzer.mjs";
import {
  collectElementsInPage,
  collectThemeInPage,
  describeElementsInPage,
  maskRectsInPage,
} from "./dom.mjs";
import { renderViewer } from "./viewer.mjs";

/**
 * @typedef {object} ParityTarget Снимаемая страница.
 * @property {string} url Адрес; относительный — от `baseURL` описания.
 * @property {string} [selector] Снимать только этот элемент (сверка компонента).
 * @property {boolean} [fullPage] Вся страница, а не окно. По умолчанию — если эталон выше окна.
 * @property {string} [waitFor] CSS-селектор, видимости которого ждать перед снимком.
 * @property {string[]} [mask] Селекторы динамики (даты, счётчики) — исключаются из сравнения.
 * @property {{ width: number, height: number }} [viewport]
 * @property {number} [scale] deviceScaleFactor снимка.
 * @property {(ctx: { page: import("@playwright/test").Page, context: import("@playwright/test").BrowserContext }) => Promise<void>} [mock]
 *   До перехода на страницу: `page.route` для состояний, которых нет в моке.
 * @property {(ctx: { page: import("@playwright/test").Page, context: import("@playwright/test").BrowserContext }) => Promise<void>} [setup]
 *   После загрузки: открыть диалог, раскрыть список, навести курсор.
 */

/**
 * @typedef {object} ParityCheck
 * @property {string} id Латиница, имя каталога сверки: `list`, `empty-state`.
 * @property {string} [title] Что сверяется — одной фразой.
 * @property {string | ParityTarget | { file: string }} ref Эталон: PNG/JPEG (путь — от файла описания) или страница.
 * @property {string | ParityTarget | { file: string }} [cur] Текущее; по умолчанию — страница из полей `url`, `selector`… самой сверки.
 * @property {string} [url] Сокращение для `cur.url`; так же `selector`, `fullPage`, `waitFor`, `mask`, `mock`, `setup`.
 * @property {string} [selector]
 * @property {boolean} [fullPage]
 * @property {string} [waitFor]
 * @property {string[]} [mask]
 * @property {ParityTarget["mock"]} [mock]
 * @property {ParityTarget["setup"]} [setup]
 * @property {{ x: number, y: number, width: number, height: number }[]} [ignore] Прямоугольники в пикселях эталона.
 * @property {{ width: number, height: number }} [viewport] Окно в CSS px; по умолчанию — ширина эталона / `scale`.
 * @property {number} [scale] Плотность эталона: пикселей на CSS px (экспорт Figma @2x — 2).
 * @property {"none" | "width"} [fit] `width` — привести эталон к ширине текущего снимка ресемплингом.
 * @property {number} [captureScale] Плотность текущего снимка при `fit: "width"`, по умолчанию 1.
 * @property {{ dx: number, dy: number }} [offset] Сдвиг текущего относительно эталона, px.
 * @property {number} [align] Подобрать общий сдвиг в пределах ± CSS px.
 * @property {number} [threshold] Порог цветовой разницы 0…1, по умолчанию 0.03.
 * @property {number} [shift] Допуск сдвига пикселя, CSS px, по умолчанию 1.
 * @property {number} [merge] Радиус слияния отличий в область, CSS px, по умолчанию 8.
 * @property {number} [minRegion] Минимум пикселей отличия в области, CSS px², по умолчанию 24.
 * @property {number} [maxRegions] Сколько областей описать с кропами, по умолчанию 30.
 * @property {number} [massTolerance] На сколько (доля) может отличаться «масса чернил» при тех же
 *   очертаниях, чтобы область считалась рендерингом: по умолчанию 0.12, при ресемплинге эталона 0.25.
 */

/**
 * @typedef {object} ParitySuite
 * @property {string} title Заголовок: ключ задачи и суть.
 * @property {string} [baseURL] Адрес приложения, например `http://localhost:4102`.
 * @property {{ width: number, height: number }} [viewport]
 * @property {number} [scale]
 * @property {string} [locale] По умолчанию `ru-RU`.
 * @property {string} [timezoneId] По умолчанию `Europe/Moscow`.
 * @property {string} [channel] Браузер: `chrome`, `msedge`, `chromium`.
 * @property {string} [tokenPrefix] Префикс цветовых токенов, по умолчанию `--color-`.
 * @property {import("@playwright/test").BrowserContextOptions} [contextOptions]
 * @property {ParityCheck[]} checks
 */

/** Результаты навыков живут в artifacts/<навык>/ корня репозитория (каталог в .gitignore). */
const REPO_ROOT = fileURLToPath(new URL("../../../", import.meta.url));
const ARTIFACTS_DIR = join(REPO_ROOT, "artifacts", "visual-parity");

const DEFAULT_VIEWPORT = { width: 1440, height: 900 };
const DEFAULTS = {
  threshold: 0.03,
  shift: 1,
  merge: 8,
  minRegion: 24,
  maxRegions: 30,
  align: 0,
  fit: "none",
  locale: "ru-RU",
  timezoneId: "Europe/Moscow",
  tokenPrefix: "--color-",
};
const ANALYZER_ORIGIN = "http://visual-parity.local";
const IMAGE_EXTENSIONS = new Set([".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp"]);
const OUTPUT_FILES = [
  "reference.png",
  "current.png",
  "inverted-overlay.png",
  "difference.png",
  "heatmap.png",
  "overview.png",
  "report.md",
  "results.json",
  "viewer.html",
];

/** Виды областей. `real: false` — вероятная особенность рендеринга, а не расхождение. */
const KINDS = {
  size: { label: "Размер", real: true },
  missing: { label: "Нет в текущем", real: true },
  extra: { label: "Лишнее в текущем", real: true },
  color: { label: "Цвет", real: true },
  shift: { label: "Сдвиг", real: true },
  geometry: { label: "Габарит", real: true },
  typography: { label: "Начертание", real: true },
  content: { label: "Содержимое", real: true },
  rendering: { label: "Рендеринг", real: false },
};
const KIND_LABELS = Object.fromEntries(
  Object.entries(KINDS).map(([kind, { label }]) => [kind, label]),
);
const LABELS = {
  ref: "Эталон",
  cur: "Сейчас",
  inverted: "Инверсия: серое — совпадает",
  marks: "Отличия: красное — реальные, голубое — сглаживание и сдвиг",
  heatmap: "Тепловая карта отличий",
};

/** Стили на время снимка: полосы прокрутки и каретка не должны попадать в сравнение. */
const CAPTURE_CSS =
  "html { scrollbar-width: none !important; } ::-webkit-scrollbar { display: none !important; } " +
  "* { caret-color: transparent !important; }";

const ANSI_ESCAPE = new RegExp(`${String.fromCharCode(27)}\\[[0-9;]*m`, "g");

const log = (line = "") => process.stdout.write(`${line}\n`);
const firstLine = (error) =>
  (error instanceof Error ? error.message : String(error)).replace(ANSI_ESCAPE, "").split("\n")[0];
const round1 = (value) => Math.round(value * 10) / 10;

// ─── команды ────────────────────────────────────────────────────────────────

const CAPTURE_OPTIONS = {
  viewport: { type: "string" },
  scale: { type: "string" },
  selector: { type: "string" },
  "full-page": { type: "boolean" },
  "no-full-page": { type: "boolean" },
  "wait-for": { type: "string" },
  channel: { type: "string" },
  headed: { type: "boolean" },
  out: { type: "string" },
};
const COMPARE_OPTIONS = {
  ...CAPTURE_OPTIONS,
  ref: { type: "string" },
  cur: { type: "string" },
  name: { type: "string" },
  title: { type: "string" },
  mask: { type: "string" },
  ignore: { type: "string" },
  offset: { type: "string" },
  align: { type: "string" },
  fit: { type: "string" },
  threshold: { type: "string" },
  shift: { type: "string" },
  merge: { type: "string" },
  "min-region": { type: "string" },
  "max-regions": { type: "string" },
  "mass-tolerance": { type: "string" },
  "ref-selector": { type: "string" },
};

const COMMANDS = { compare: compareCommand, run: runCommand, capture: captureCommand };

const [commandName, ...commandArgs] = process.argv.slice(2);
const command = COMMANDS[commandName];

if (command === undefined) {
  process.stderr.write(
    [
      "Использование:",
      "  visual-parity.mjs compare --ref <png|url> --cur <png|url> [--name <slug>] [--viewport 1440x900]",
      "                            [--scale 2] [--selector <css>] [--full-page] [--wait-for <css>]",
      "                            [--mask <css,css>] [--ignore x,y,w,h;…] [--offset dx,dy] [--align 24]",
      "                            [--fit width] [--threshold 0.03] [--shift 1] [--merge 8]",
      "                            [--min-region 24] [--max-regions 30] [--mass-tolerance 0.12]",
      "                            [--channel …] [--out <dir>]",
      "  visual-parity.mjs run <suite.mjs> [--only id1,id2] [--channel …] [--headed] [--out <dir>]",
      "  visual-parity.mjs capture <url> [--name <имя>] [--viewport 1440x900] [--scale 1]",
      "                            [--selector <css>] [--full-page] [--wait-for <css>] [--out <file.png>]",
      "",
    ].join("\n"),
  );
  process.exitCode = 2;
} else {
  try {
    process.exitCode = await command(commandArgs);
  } catch (error) {
    const text = error instanceof Error ? (error.stack ?? error.message) : String(error);
    process.stderr.write(`visual-parity: ${text.replace(ANSI_ESCAPE, "")}\n`);
    process.exitCode = 2;
  }
}

async function compareCommand(argv) {
  const { values } = parseArgs({ args: argv, options: COMPARE_OPTIONS });
  if (!values.ref || !values.cur) throw new Error("нужны --ref и --cur: путь к картинке или адрес");
  const name = values.name ?? "compare";
  const outDir = values.out ? resolve(values.out) : join(ARTIFACTS_DIR, name);
  const check = {
    id: name,
    title: values.title ?? name,
    ref: targetFromString(values.ref, process.cwd(), { selector: values["ref-selector"] }),
    cur: targetFromString(values.cur, process.cwd(), {
      selector: values.selector,
      waitFor: values["wait-for"],
      fullPage: fullPageFlag(values),
      mask: splitList(values.mask),
    }),
    ignore: parseRects(values.ignore),
    offset: parsePair(values.offset, "--offset"),
    viewport: parseViewport(values.viewport),
    scale: parseNumber(values.scale, "--scale"),
    align: parseNumber(values.align, "--align"),
    fit: values.fit,
    threshold: parseNumber(values.threshold, "--threshold"),
    shift: parseNumber(values.shift, "--shift"),
    merge: parseNumber(values.merge, "--merge"),
    minRegion: parseNumber(values["min-region"], "--min-region"),
    maxRegions: parseNumber(values["max-regions"], "--max-regions"),
    massTolerance: parseNumber(values["mass-tolerance"], "--mass-tolerance"),
  };
  const suite = { title: check.title, channel: values.channel };
  const launched = await launchBrowser({ channel: values.channel, headed: values.headed });
  try {
    const result = await runCheck({ launched, suite, check, outDir });
    printCheck(result, outDir);
    return exitCodeFor([result]);
  } finally {
    await launched.browser.close();
  }
}

async function runCommand(argv) {
  const { values, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: {
      only: { type: "string" },
      channel: { type: "string" },
      headed: { type: "boolean" },
      out: { type: "string" },
    },
  });
  const suiteFile = positionals[0];
  if (!suiteFile) throw new Error("не указан файл описания сверки (suite.mjs)");
  const suitePath = resolve(suiteFile);
  if (!existsSync(suitePath)) throw new Error(`файл не найден: ${suitePath}`);
  const suite = (await import(pathToFileURL(suitePath).href)).default;
  assertSuite(suite, suitePath);

  const only = splitList(values.only);
  const checks =
    only.length > 0 ? suite.checks.filter((check) => only.includes(check.id)) : suite.checks;
  if (checks.length === 0) throw new Error(`нет сверок с id: ${only.join(", ")}`);
  const suiteDir = resolveSuiteDir(suitePath, values.out);
  const channel = values.channel ?? suite.channel;
  const launched = await launchBrowser({ channel, headed: values.headed });
  const results = [];
  try {
    log(
      `▶ ${suite.title} — ${checks.length} сверк${checks.length === 1 ? "а" : "и"} (${launched.label})`,
    );
    for (const check of checks) {
      const outDir = join(suiteDir, check.id);
      const result = await runCheck({
        launched,
        suite,
        check,
        outDir,
        baseDir: dirname(suitePath),
      });
      results.push(result);
      printCheck(result, outDir);
    }
  } finally {
    await launched.browser.close();
  }
  const summary = renderSuiteReport(suite, results, suiteDir);
  writeFileSync(join(suiteDir, "report.md"), summary);
  writeFileSync(
    join(suiteDir, "results.json"),
    `${JSON.stringify({ title: suite.title, checks: results.map(briefResult) }, null, 2)}\n`,
  );
  log(`\nСводка: ${join(suiteDir, "report.md")}`);
  return exitCodeFor(results);
}

async function captureCommand(argv) {
  const { values, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: { ...CAPTURE_OPTIONS, name: { type: "string" } },
  });
  const url = positionals[0];
  if (!url || !/^https?:\/\//.test(url)) throw new Error("нужен абсолютный адрес страницы");
  const name =
    values.name ?? (new URL(url).pathname.replace(/[^\w-]+/g, "-").replace(/^-|-$/g, "") || "page");
  const file = values.out ? resolve(values.out) : join(ARTIFACTS_DIR, "_captures", `${name}.png`);
  const launched = await launchBrowser({ channel: values.channel, headed: values.headed });
  try {
    const shot = await capture(launched.browser, {
      url,
      selector: values.selector,
      waitFor: values["wait-for"],
      fullPage: fullPageFlag(values) ?? false,
      viewport: parseViewport(values.viewport) ?? DEFAULT_VIEWPORT,
      scale: parseNumber(values.scale, "--scale") ?? 1,
    });
    mkdirSync(dirname(file), { recursive: true });
    writeFileSync(file, shot.png);
    await shot.context.close();
    log(`Снимок: ${file}`);
    return 0;
  } finally {
    await launched.browser.close();
  }
}

// ─── сверка ─────────────────────────────────────────────────────────────────

async function runCheck({ launched, suite, check, outDir, baseDir = process.cwd() }) {
  const started = Date.now();
  mkdirSync(outDir, { recursive: true });
  for (const file of OUTPUT_FILES) rmSync(join(outDir, file), { force: true });
  rmSync(join(outDir, "regions"), { recursive: true, force: true });

  const settings = resolveSettings(suite, check);
  const refTarget = normalizeTarget(check.ref, baseDir, "ref");
  const curTarget = normalizeTarget(check.cur ?? currentShorthand(check), baseDir, "cur");
  const analyzer = await openAnalyzer(launched.browser, outDir);
  const shots = [];
  try {
    let refImage = refTarget.file ? readFileSync(refTarget.file) : null;
    const refInfo = refImage ? await analyzer.probe(refImage) : null;
    const plan = planCapture({ check, suite, refTarget, curTarget, refInfo, settings });

    let refShot = null;
    if (!refImage) {
      refShot = await capture(launched.browser, { ...refTarget, ...plan.ref }, suite);
      shots.push(refShot);
      refImage = refShot.png;
    }
    let curShot = null;
    let curImage = curTarget.file ? readFileSync(curTarget.file) : null;
    if (!curImage) {
      curShot = await capture(
        launched.browser,
        { ...curTarget, ...plan.cur, collect: true },
        suite,
      );
      shots.push(curShot);
      curImage = curShot.png;
    }

    const analysis = await analyzer.page.evaluate(analyzeInPage, {
      inputs: { ref: analyzer.input("ref", refImage), cur: analyzer.input("cur", curImage) },
      outBase: `${ANALYZER_ORIGIN}/out/`,
      labels: LABELS,
      kindLabels: KIND_LABELS,
      offset: settings.offset,
      align: settings.align,
      fit: settings.fit,
      threshold: settings.threshold,
      shift: settings.shift,
      merge: settings.merge,
      minRegion: settings.minRegion,
      maxRegions: settings.maxRegions,
      massTolerance: settings.massTolerance,
      density: plan.density,
      ignoreRef: [
        ...(check.ignore ?? []),
        ...(refShot?.maskRects ?? []).map((rect) => scaleRect(rect, plan.ref.scale)),
      ],
      ignoreCur: (curShot?.maskRects ?? []).map((rect) => scaleRect(rect, plan.cur.scale)),
    });

    const described = analysis.regions.slice(0, settings.maxRegions);
    const page = curShot ? await describeFromPage(curShot, described, suite) : null;
    const result = buildResult({
      check,
      suite,
      settings,
      plan,
      refTarget,
      curTarget,
      refShot,
      curShot,
      analysis,
      page,
      browser: launched.label,
      durationMs: Date.now() - started,
    });
    writeCheckOutputs(result, outDir);
    return result;
  } catch (error) {
    const result = {
      id: check.id,
      title: check.title ?? check.id,
      status: "error",
      error: firstLine(error),
      stack: error instanceof Error ? error.stack?.replace(ANSI_ESCAPE, "") : undefined,
      realCount: 0,
      noiseCount: 0,
    };
    writeFileSync(join(outDir, "results.json"), `${JSON.stringify(result, null, 2)}\n`);
    writeFileSync(
      join(outDir, "report.md"),
      `# Визуальная сверка · ${result.title}\n\n**Сверка не состоялась:** ${result.error}\n`,
    );
    return result;
  } finally {
    for (const shot of shots) await shot.context.close().catch(() => {});
    await analyzer.context.close().catch(() => {});
  }
}

function resolveSettings(suite, check) {
  const pick = (key) => check[key] ?? suite[key] ?? DEFAULTS[key];
  const fit = pick("fit");
  if (fit !== "none" && fit !== "width")
    throw new Error(`fit: "none" или "width", получено ${fit}`);
  const threshold = pick("threshold");
  if (!(threshold > 0 && threshold < 1))
    throw new Error(`threshold: число от 0 до 1, получено ${threshold}`);
  return {
    threshold,
    shift: pick("shift"),
    merge: pick("merge"),
    minRegion: pick("minRegion"),
    maxRegions: pick("maxRegions"),
    massTolerance: pick("massTolerance"),
    align: pick("align"),
    fit,
    offset: check.offset ?? { dx: 0, dy: 0 },
    tokenPrefix: suite.tokenPrefix ?? DEFAULTS.tokenPrefix,
  };
}

/**
 * Окно, плотность и режим снимка. Плотность эталона (`scale`) — пикселей
 * эталона на CSS px: экспорт Figma @2x — 2. По умолчанию текущий экран
 * снимается с той же плотностью, и пиксели сравниваются один к одному.
 */
function planCapture({ check, suite, refTarget, curTarget, refInfo, settings }) {
  const selector = curTarget.selector;
  let viewport = check.viewport ?? suite.viewport ?? null;
  let scale = check.scale ?? suite.scale ?? null;
  if (refInfo) {
    if (scale === null) scale = viewport && !selector ? refInfo.width / viewport.width : 1;
    if (!viewport) {
      viewport = selector
        ? DEFAULT_VIEWPORT
        : {
            width: Math.round(refInfo.width / scale),
            height: Math.min(Math.round(refInfo.height / scale), DEFAULT_VIEWPORT.height),
          };
    }
  }
  scale ??= 1;
  viewport ??= DEFAULT_VIEWPORT;
  const density = settings.fit === "width" ? (check.captureScale ?? 1) : scale;
  const fullPage =
    curTarget.fullPage ??
    (refInfo ? !selector && refInfo.height / scale > viewport.height + 1 : false);
  return {
    viewport,
    scale,
    density,
    fullPage,
    cur: {
      viewport: curTarget.viewport ?? viewport,
      scale: curTarget.scale ?? density,
      fullPage,
    },
    ref: {
      viewport: refTarget.viewport ?? viewport,
      scale: refTarget.scale ?? scale,
      fullPage: refTarget.fullPage ?? fullPage,
    },
  };
}

async function capture(browser, target, suite = {}) {
  const context = await browser.newContext({
    viewport: target.viewport,
    deviceScaleFactor: target.scale,
    locale: suite.locale ?? DEFAULTS.locale,
    timezoneId: suite.timezoneId ?? DEFAULTS.timezoneId,
    colorScheme: "light",
    reducedMotion: "reduce",
    baseURL: suite.baseURL,
    ...suite.contextOptions,
  });
  const page = await context.newPage();
  try {
    if (target.mock) await target.mock({ page, context });
    await page.goto(target.url, { waitUntil: "load" });
    await page.waitForLoadState("networkidle", { timeout: 5000 }).catch(() => {});
    if (target.waitFor) {
      await page.locator(target.waitFor).first().waitFor({ state: "visible", timeout: 15_000 });
    }
    if (target.setup) await target.setup({ page, context });
    await page.addStyleTag({ content: CAPTURE_CSS });
    await settle(page);
    const shotOptions = { animations: "disabled", caret: "hide" };
    const png = target.selector
      ? await page.locator(target.selector).first().screenshot(shotOptions)
      : await page.screenshot({ ...shotOptions, fullPage: Boolean(target.fullPage) });
    const maskRects =
      target.mask?.length > 0
        ? await page.evaluate(maskRectsInPage, {
            selectors: target.mask,
            selector: target.selector ?? null,
          })
        : [];
    const dom = target.collect
      ? await page.evaluate(collectElementsInPage, {
          selector: target.selector ?? null,
          limit: 6000,
        })
      : null;
    return { png, page, context, dom, maskRects, url: page.url(), target };
  } catch (error) {
    await context.close().catch(() => {});
    throw error;
  }
}

async function settle(page) {
  await page.evaluate(async () => {
    await document.fonts.ready;
    const pending = [...document.images].filter((image) => !image.complete);
    await Promise.all(
      pending.map(
        (image) =>
          new Promise((done) => {
            image.addEventListener("load", done, { once: true });
            image.addEventListener("error", done, { once: true });
          }),
      ),
    );
    await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
  });
  await page.waitForTimeout(200);
}

/**
 * Страница анализа на служебном адресе: входы отдаются из памяти, PNG
 * результата принимаются POST-запросом и пишутся в каталог сверки.
 */
async function openAnalyzer(browser, outDir) {
  const root = resolve(outDir);
  const context = await browser.newContext({ viewport: { width: 400, height: 300 } });
  const page = await context.newPage();
  const inputs = new Map();
  await page.route(`${ANALYZER_ORIGIN}/**`, async (route) => {
    const request = route.request();
    const path = decodeURIComponent(new URL(request.url()).pathname);
    if (request.method() === "POST" && path.startsWith("/out/")) {
      const target = resolve(root, path.slice("/out/".length));
      if (!target.startsWith(`${root}${sep}`)) return route.fulfill({ status: 400 });
      mkdirSync(dirname(target), { recursive: true });
      writeFileSync(target, request.postDataBuffer() ?? Buffer.alloc(0));
      return route.fulfill({ status: 204 });
    }
    if (path.startsWith("/in/")) {
      const body = inputs.get(path.slice("/in/".length));
      return body
        ? route.fulfill({ status: 200, contentType: "application/octet-stream", body })
        : route.fulfill({ status: 404 });
    }
    return route.fulfill({
      status: 200,
      contentType: "text/html",
      body: "<!doctype html><title>visual-parity</title>",
    });
  });
  await page.goto(`${ANALYZER_ORIGIN}/`);
  return {
    page,
    context,
    input(name, buffer) {
      inputs.set(name, buffer);
      return `${ANALYZER_ORIGIN}/in/${name}`;
    },
    async probe(buffer) {
      inputs.set("probe", buffer);
      return page.evaluate(async (url) => {
        const response = await fetch(url);
        const bitmap = await createImageBitmap(await response.blob());
        return { width: bitmap.width, height: bitmap.height };
      }, `${ANALYZER_ORIGIN}/in/probe`);
    },
  };
}

// ─── DOM, шрифты, токены ────────────────────────────────────────────────────

/** Элемент под каждой областью, его стили и шрифт; токены и веб-шрифты страницы. */
async function describeFromPage(shot, regions, suite) {
  const elements = shot.dom?.elements ?? [];
  const picks = new Map();
  for (const region of regions) {
    const index = matchElement(elements, region.css);
    if (index !== null) picks.set(region.id, index);
  }
  const fontSamples = new Map();
  for (const element of elements) {
    if (element.font && !fontSamples.has(element.font))
      fontSamples.set(element.font, element.index);
  }
  const fontCounts = new Map();
  for (const element of elements) {
    if (element.font) fontCounts.set(element.font, (fontCounts.get(element.font) ?? 0) + 1);
  }
  const indices = [...new Set(picks.values())];
  const samples = [...fontSamples.values()].slice(0, 8);
  const described = await shot.page.evaluate(describeElementsInPage, indices);
  const theme = await shot.page.evaluate(
    collectThemeInPage,
    suite.tokenPrefix ?? DEFAULTS.tokenPrefix,
  );
  const fonts = await platformFonts(shot.page, [...new Set([...indices, ...samples])]);
  const byIndex = new Map(described.filter(Boolean).map((item) => [item.index, item]));
  return {
    elements: Object.fromEntries(
      [...picks].map(([regionId, index]) => [
        regionId,
        byIndex.has(index) ? { ...byIndex.get(index), rendered: fonts.get(index) ?? null } : null,
      ]),
    ),
    tokens: theme.tokens,
    faces: theme.faces,
    stacks: [...fontSamples].slice(0, 8).map(([stack, index]) => ({
      stack,
      elements: fontCounts.get(stack),
      rendered: fonts.get(index) ?? null,
    })),
  };
}

/** Наименьший элемент, накрывающий область; если такого нет — наименьший под её центром. */
function matchElement(elements, rect) {
  const area = Math.max(1, rect.w * rect.h);
  let best = null;
  for (const element of elements) {
    const ix = Math.min(element.x + element.w, rect.x + rect.w) - Math.max(element.x, rect.x);
    const iy = Math.min(element.y + element.h, rect.y + rect.h) - Math.max(element.y, rect.y);
    if (ix <= 0 || iy <= 0 || (ix * iy) / area < 0.9) continue;
    const size = element.w * element.h;
    if (best === null || size < best.size) best = { index: element.index, size };
  }
  if (best !== null) return best.index;
  const cx = rect.x + rect.w / 2;
  const cy = rect.y + rect.h / 2;
  for (const element of elements) {
    if (
      cx < element.x ||
      cx > element.x + element.w ||
      cy < element.y ||
      cy > element.y + element.h
    ) {
      continue;
    }
    const size = element.w * element.h;
    if (best === null || size < best.size) best = { index: element.index, size };
  }
  return best?.index ?? null;
}

/** Шрифты, которыми Chromium на самом деле отрисовал текст элемента (CDP). */
async function platformFonts(page, indices) {
  const result = new Map();
  if (indices.length === 0) return result;
  let cdp = null;
  try {
    cdp = await page.context().newCDPSession(page);
    await cdp.send("DOM.enable");
    await cdp.send("CSS.enable");
    const { root } = await cdp.send("DOM.getDocument", { depth: 0 });
    for (const index of indices) {
      const { nodeId } = await cdp.send("DOM.querySelector", {
        nodeId: root.nodeId,
        selector: `[data-vp-el="${index}"]`,
      });
      if (!nodeId) continue;
      const { fonts } = await cdp.send("CSS.getPlatformFontsForNode", { nodeId });
      if (fonts.length > 0) {
        result.set(
          index,
          fonts.map((font) => ({
            family: font.familyName,
            custom: font.isCustomFont,
            glyphs: font.glyphCount,
          })),
        );
      }
    }
  } catch {
    // CDP недоступен (не Chromium) — отчёт обойдётся без отрисованных шрифтов
  } finally {
    await cdp?.detach().catch(() => {});
  }
  return result;
}

function nearestTokens(hex, tokens) {
  if (!hex || !tokens?.length) return null;
  const r = Number.parseInt(hex.slice(1, 3), 16);
  const g = Number.parseInt(hex.slice(3, 5), 16);
  const b = Number.parseInt(hex.slice(5, 7), 16);
  let distance = Number.POSITIVE_INFINITY;
  let names = [];
  for (const token of tokens) {
    const d = Math.hypot(token.r - r, token.g - g, token.b - b);
    if (d < distance - 0.5) {
      distance = d;
      names = [token.name];
    } else if (Math.abs(d - distance) <= 0.5 && !names.includes(token.name)) {
      names.push(token.name);
    }
  }
  if (distance > 12) return null;
  return { exact: distance <= 2.5, distance: round1(distance), names };
}

// ─── результат и отчёты ─────────────────────────────────────────────────────

function buildResult(input) {
  const { check, settings, plan, refTarget, curTarget, refShot, curShot, analysis, page } = input;
  const tokens = page?.tokens ?? [];
  const regions = analysis.regions.map((region) => {
    const evidence = { ...region.evidence };
    for (const key of ["bgRef", "bgCur", "inkRef", "inkCur"]) {
      if (evidence[key]) evidence[`${key}Token`] = nearestTokens(evidence[key], tokens);
    }
    return {
      ...region,
      evidence,
      label: KINDS[region.kind]?.label ?? region.kind,
      hint: explainRegion(region, evidence, plan.density),
      element: page?.elements[region.id] ?? null,
    };
  });
  const realCount = regions.filter((region) => region.real).length;
  return {
    id: check.id,
    title: check.title ?? check.id,
    status: realCount > 0 ? "diff" : "match",
    realCount,
    noiseCount: regions.length - realCount,
    groups: groupRegions(regions, plan.density),
    reference: describeSource(refTarget, refShot, analysis.refSize),
    current: describeSource(curTarget, curShot, analysis.curSize),
    viewport: plan.viewport,
    fullPage: plan.fullPage,
    selector: curTarget.selector ?? null,
    scale: plan.scale,
    density: plan.density,
    fit: settings.fit,
    refFit: analysis.refFit,
    offset: analysis.offset,
    aligned: analysis.aligned,
    settings: {
      threshold: settings.threshold,
      shift: settings.shift,
      merge: settings.merge,
      minRegion: settings.minRegion,
      maxRegions: settings.maxRegions,
      massTolerance: analysis.massTolerance,
    },
    canvas: { width: analysis.width, height: analysis.height },
    refOrigin: analysis.refOrigin,
    curOrigin: analysis.curOrigin,
    stats: analysis.stats,
    regions,
    fonts: page ? { faces: page.faces, stacks: page.stacks } : null,
    tokensFound: tokens.length,
    files: analysis.files,
    browser: input.browser,
    durationMs: input.durationMs,
    analysisMs: analysis.durationMs,
    createdAt: new Date().toISOString(),
  };
}

/**
 * Реальные области с одной и той же заменой цвета или одинаковым сдвигом:
 * скорее всего, у них одна причина — токен, общий стиль, отступ выше.
 */
function groupRegions(regions, density) {
  const rgb = (hex) =>
    hex ? [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16)) : null;
  const near = (a, b) => {
    if (!a || !b) return a === b;
    const [x, y] = [rgb(a), rgb(b)];
    return Math.hypot(x[0] - y[0], x[1] - y[1], x[2] - y[2]) <= 24;
  };
  const sameColorChange = (a, b) =>
    a.bgChanged === b.bgChanged &&
    a.inkChanged === b.inkChanged &&
    (!a.bgChanged || (near(a.bgRef, b.bgRef) && near(a.bgCur, b.bgCur))) &&
    (!a.inkChanged || (near(a.inkRef, b.inkRef) && near(a.inkCur, b.inkCur)));
  const groups = [];
  for (const region of regions) {
    if (!region.real || (region.kind !== "color" && region.kind !== "shift")) continue;
    const ev = region.evidence ?? {};
    const group = groups.find(
      (candidate) =>
        candidate.kind === region.kind &&
        (region.kind === "color"
          ? sameColorChange(candidate.evidence, ev)
          : candidate.evidence.bestOffset.dx === ev.bestOffset.dx &&
            candidate.evidence.bestOffset.dy === ev.bestOffset.dy),
    );
    if (group) {
      group.ids.push(region.id);
      continue;
    }
    const { dx, dy } = ev.bestOffset ?? { dx: 0, dy: 0 };
    groups.push({
      kind: region.kind,
      label: region.label,
      text:
        region.kind === "color"
          ? colorChange(ev)
          : `одинаковый сдвиг ${signedPx(dx, density)}, ${signedPx(dy, density)} px — общая причина выше или левее`,
      evidence: ev,
      ids: [region.id],
    });
  }
  return groups
    .filter((group) => group.ids.length > 1)
    .map(({ kind, label, text, ids }) => ({ kind, label, text, ids }));
}

function describeSource(target, shot, size) {
  if (target.file) return { file: target.file, width: size.width, height: size.height };
  return { url: shot?.url ?? target.url, width: size.width, height: size.height };
}

function colorText(hex, token) {
  if (!hex) return "—";
  if (!token) return hex;
  return `${hex} (${token.exact ? "=" : "≈"} ${token.names.slice(0, 2).join(", ")}${token.names.length > 2 ? ", …" : ""})`;
}

function colorChange(ev) {
  const parts = [];
  if (ev.bgChanged) {
    parts.push(`фон ${colorText(ev.bgRef, ev.bgRefToken)} → ${colorText(ev.bgCur, ev.bgCurToken)}`);
  }
  if (ev.inkChanged) {
    parts.push(
      `текст и линии ${colorText(ev.inkRef, ev.inkRefToken)} → ${colorText(ev.inkCur, ev.inkCurToken)}`,
    );
  }
  return parts.join("; ") || "оттенок отличается при тех же формах";
}

function signedPx(value, density) {
  return `${value > 0 ? "+" : value < 0 ? "−" : "±"}${round1(Math.abs(value) / density)}`;
}

function explainRegion(region, ev, density) {
  const px = (value) => `${round1(value / density)} px`;
  const signed = (value) => signedPx(value, density);
  const color = colorText;
  switch (region.kind) {
    case "size":
      return ev.only === "ref"
        ? "Эта часть есть только в эталоне: текущий снимок меньше эталона."
        : "Эта часть есть только в текущем снимке: он больше эталона.";
    case "missing":
      return `В эталоне здесь содержимое цвета ${color(ev.inkRef, ev.inkRefToken)}, в текущем — только фон ${color(ev.bgCur, ev.bgCurToken)}.`;
    case "extra":
      return `В текущем здесь содержимое цвета ${color(ev.inkCur, ev.inkCurToken)}, в эталоне — только фон ${color(ev.bgRef, ev.bgRefToken)}.`;
    case "color":
      return `Цвет (эталон → сейчас): ${colorChange(ev)}.`;
    case "shift": {
      const { dx, dy, overlap } = ev.bestOffset;
      const parts = [];
      if (dx !== 0) parts.push(`${dx > 0 ? "правее" : "левее"} на ${px(Math.abs(dx))}`);
      if (dy !== 0) parts.push(`${dy > 0 ? "ниже" : "выше"} на ${px(Math.abs(dy))}`);
      return `В текущем содержимое ${parts.join(" и ")}: после сдвига формы совпадают (перекрытие ${ev.overlap} → ${overlap}). Ищите отступ, выравнивание или размер соседа выше/левее.`;
    }
    case "geometry": {
      const a = ev.inkBoxRef;
      const b = ev.inkBoxCur;
      if (ev.scale && ev.scale.overlap >= 0.75) {
        return `То же содержимое в другом масштабе: ×${ev.scale.x} по ширине, ×${ev.scale.y} по высоте (эталон ${px(a.w)}×${px(a.h)}, сейчас ${px(b.w)}×${px(b.h)}). Проверьте кегль шрифта, размер иконки или блока.`;
      }
      return `Габарит содержимого: эталон ${px(a.w)}×${px(a.h)}, сейчас ${px(b.w)}×${px(b.h)} (${signed(b.w - a.w)} × ${signed(b.h - a.h)}); левый верхний угол ${signed(b.x - a.x)}, ${signed(b.y - a.y)}. Проверьте размер, отступы, кегль, межстрочный интервал.`;
    }
    case "typography": {
      const ratio = ev.massRatio ?? ev.inkRatio;
      const percent = Math.round(Math.abs(ratio - 1) * 100);
      return `Место и очертания те же, но «чернил» в текущем ${ratio > 1 ? "больше" : "меньше"} на ${percent} %: вес или кегль шрифта, межбуквенный интервал, толщина линии, другая иконка. Сверьте шрифт элемента с макетом.`;
    }
    case "rendering":
      return `Формы и цвета совпадают (перекрытие ${ev.overlap ?? "—"}${ev.massRatio === undefined ? "" : `, масса чернил ×${ev.massRatio}`}), отличается растеризация: сглаживание, хинтинг шрифта, субпиксельное положение. Обычно исправлять нечего.`;
    default:
      return "Содержимое различается: другой текст, иконка, картинка или порядок элементов — смотрите кроп.";
  }
}

function writeCheckOutputs(result, outDir) {
  writeFileSync(join(outDir, "results.json"), `${JSON.stringify(result, null, 2)}\n`);
  writeFileSync(join(outDir, "report.md"), renderCheckReport(result));
  const density = result.density;
  writeFileSync(
    join(outDir, "viewer.html"),
    renderViewer({
      title: result.title,
      summary: summaryLine(result),
      width: result.canvas.width / density,
      height: result.canvas.height / density,
      shift: result.settings.shift,
      files: {
        reference: result.files.reference,
        current: result.files.current,
        heatmap: result.files.heatmap,
      },
      regions: result.regions.slice(0, result.settings.maxRegions).map((region) => ({
        id: region.id,
        real: region.real,
        label: region.label,
        hint: region.hint,
        where: `${region.css.x}, ${region.css.y} · ${region.css.w}×${region.css.h}`,
        x: region.x / density,
        y: region.y / density,
        w: region.w / density,
        h: region.h / density,
      })),
    }),
  );
}

function summaryLine(result) {
  if (result.status === "error") return `Сверка не состоялась: ${result.error}`;
  const diffShare = percent(result.stats.diff + result.stats.size, result.stats.total);
  if (result.realCount === 0) {
    return `Реальных отличий нет · рендеринг: ${result.noiseCount} · отличаются ${diffShare} пикселей`;
  }
  return `Реальных отличий: ${result.realCount} · рендеринг: ${result.noiseCount} · отличаются ${diffShare} пикселей`;
}

function percent(part, total) {
  if (total === 0) return "0 %";
  const value = (part / total) * 100;
  return `${value > 0 && value < 0.01 ? "<0.01" : value.toFixed(2).replace(/\.?0+$/, "")} %`;
}

function renderCheckReport(result) {
  const lines = [];
  const s = result.stats;
  const source = (item) => (item.file ? `\`${displayPath(item.file)}\`` : `<${item.url}>`);
  lines.push(`# Визуальная сверка · ${result.title}`, "");
  lines.push("| | |", "| --- | --- |");
  lines.push(
    `| Эталон | ${source(result.reference)} · ${result.reference.width}×${result.reference.height} px |`,
  );
  lines.push(
    `| Сейчас | ${source(result.current)} · ${result.current.width}×${result.current.height} px |`,
  );
  const densityText =
    result.fit === "width"
      ? `эталон приведён к ширине текущего (×${round1(1 / result.refFit)}), сравнение при ${result.density} px на CSS px`
      : `${result.density} px на CSS px в обоих снимках`;
  lines.push(`| Плотность | ${densityText} |`);
  const frame = result.selector
    ? `элемент \`${result.selector}\``
    : result.fullPage
      ? "вся страница"
      : "окно";
  lines.push(`| Окно | ${result.viewport.width}×${result.viewport.height} CSS px, ${frame} |`);
  lines.push(
    `| Смещение текущего | ${result.offset.dx}, ${result.offset.dy} px${result.aligned ? " (подобрано --align)" : ""} |`,
  );
  lines.push(
    `| Параметры | порог ${result.settings.threshold} · сдвиг до ${result.settings.shift} px · слияние ${result.settings.merge} px · область от ${result.settings.minRegion} px² · допуск массы чернил ${Math.round(result.settings.massTolerance * 100)} % |`,
  );
  lines.push(`| Браузер | ${result.browser} |`);
  lines.push(
    `| Время | ${formatDate(new Date(result.createdAt))}, ${round1(result.durationMs / 1000)} с |`,
    "",
  );

  lines.push("## Итог", "");
  lines.push(
    result.realCount === 0
      ? `**✅ Реальных отличий нет.** Вероятный рендеринг: ${result.noiseCount}.`
      : `**❌ Реальных отличий: ${result.realCount}.** Вероятный рендеринг: ${result.noiseCount}.`,
    "",
  );
  if (result.groups.length > 0) {
    lines.push("Повторяющиеся отличия — у каждой группы, скорее всего, одна причина:", "");
    for (const group of result.groups) {
      lines.push(`- ${group.ids.join(", ")} — ${group.label}: ${group.text}.`);
    }
    lines.push("");
  }
  lines.push("| Пиксели | Доля |", "| --- | --- |");
  lines.push(`| Совпадают | ${percent(s.same, s.total)} |`);
  lines.push(`| Сглаживание | ${percent(s.antialias, s.total)} |`);
  lines.push(`| Сдвиг до ${result.settings.shift} px | ${percent(s.shift, s.total)} |`);
  lines.push(`| Отличия | ${percent(s.diff, s.total)} |`);
  lines.push(`| Вне пересечения | ${percent(s.size, s.total)} |`);
  lines.push(`| Исключены | ${percent(s.ignored, s.total)} |`, "");
  const sizeNote = sizeDifference(result);
  if (sizeNote) lines.push(sizeNote, "");
  lines.push(
    "Картинки: [обзор](overview.png) · [тепловая карта](heatmap.png) · [инверсия](inverted-overlay.png) · " +
      "[разница](difference.png) · [эталон](reference.png) · [сейчас](current.png) · " +
      "[просмотрщик](viewer.html)",
    "",
  );
  lines.push("![Обзор](overview.png)", "");

  if (result.fonts) {
    lines.push("## Шрифты", "");
    const faces = result.fonts.faces.filter((face) => face.status !== "unloaded");
    if (faces.length > 0) {
      const list = faces.map(
        (face) =>
          `${face.family} ${face.weight}${face.status === "error" ? " — ошибка загрузки" : ""}`,
      );
      lines.push(`Загруженные веб-шрифты: ${[...new Set(list)].join(", ")}.`, "");
    }
    for (const stack of result.fonts.stacks) {
      lines.push(
        `- \`${stack.stack}\` — элементов с текстом: ${stack.elements}; отрисован: ${renderedFonts(stack.stack, stack.rendered)}`,
      );
    }
    lines.push("");
  }

  lines.push("## Области", "");
  if (result.regions.length === 0) {
    lines.push("Областей отличий нет.", "");
  } else {
    lines.push(
      "| # | Вид | Где, CSS px | Размер | Пикселей | Элемент | Суть |",
      "| --- | --- | --- | --- | --- | --- | --- |",
    );
    for (const region of result.regions.slice(0, result.settings.maxRegions)) {
      lines.push(
        `| ${region.crop ? `[${region.id}](${region.crop})` : region.id} | ${region.real ? "" : "⚪ "}${region.label} | ${region.css.x}, ${region.css.y} | ${region.css.w}×${region.css.h} | ${(region.pixels + region.sizePixels).toLocaleString("ru-RU")} | ${cell(elementName(region.element))} | ${cell(region.hint)} |`,
      );
    }
    const rest = result.regions.length - result.settings.maxRegions;
    if (rest > 0)
      lines.push("", `Ещё ${rest} областей — в \`results.json\` (увеличьте \`maxRegions\`).`);
    lines.push("");
    for (const region of result.regions.slice(0, result.settings.maxRegions)) {
      lines.push(...regionDetails(region, result.density), "");
    }
  }
  return `${lines.join("\n").trimEnd()}\n`;
}

function regionDetails(region, density) {
  const lines = [
    `### ${region.id} · ${region.label}${region.real ? "" : " (вероятно, не дефект)"}`,
    "",
  ];
  if (region.crop) lines.push(`![${region.id}](${region.crop})`, "");
  lines.push(`- **Суть:** ${region.hint}`);
  lines.push(
    `- **Где:** ${region.css.x}, ${region.css.y} CSS px, ${region.css.w}×${region.css.h}; пикселей отличия ${region.pixels + region.sizePixels} (${Math.round(region.density * 100)} % рамки)`,
  );
  const element = region.element;
  if (element) {
    const where = element.path ? `${element.path} > ${element.selector}` : element.selector;
    lines.push(
      `- **Элемент:** \`${where}\`${element.text ? ` «${element.text}»` : ""} · ${element.size} CSS px`,
    );
    const st = element.style;
    lines.push(
      `- **Стили:** font ${st.font}; color ${st.color}; background ${st.background}; padding ${st.padding}; margin ${st.margin}; border ${st.border}; radius ${st.radius}${st.gap && st.gap !== "normal" ? `; gap ${st.gap}` : ""}${st.letterSpacing !== "normal" ? `; letter-spacing ${st.letterSpacing}` : ""}`,
    );
    if (element.rendered) {
      lines.push(`- **Отрисован шрифтом:** ${renderedFonts(st.font, element.rendered)}`);
    }
  }
  const ev = region.evidence ?? {};
  const facts = [];
  if (ev.overlap !== undefined) facts.push(`перекрытие форм ${ev.overlap}`);
  if (ev.bestOffset && (ev.bestOffset.dx !== 0 || ev.bestOffset.dy !== 0)) {
    facts.push(
      `лучший сдвиг ${round1(ev.bestOffset.dx / density)}, ${round1(ev.bestOffset.dy / density)} px → ${ev.bestOffset.overlap}`,
    );
  }
  if (ev.inkRatio !== undefined) facts.push(`пикселей «чернил» сейчас/эталон ${ev.inkRatio}`);
  if (ev.massRatio !== undefined) {
    facts.push(`масса «чернил» ${ev.massRatio}, невязка после размытия ${ev.residual}`);
  }
  if (ev.bgSwap !== undefined)
    facts.push(`фон сменился на ${Math.round(ev.bgSwap * 100)} % области`);
  if (ev.scale) {
    facts.push(
      `масштаб ×${ev.scale.x} × ×${ev.scale.y}, перекрытие после масштабирования ${ev.scale.overlap}`,
    );
  }
  if (ev.bgRef) facts.push(`фон ${ev.bgRef} → ${ev.bgCur}`);
  if (ev.inkRef || ev.inkCur)
    facts.push(`цвет содержимого ${ev.inkRef ?? "—"} → ${ev.inkCur ?? "—"}`);
  if (facts.length > 0) lines.push(`- **Признаки:** ${facts.join("; ")}`);
  return lines;
}

function renderedFonts(stack, rendered) {
  if (!rendered?.length) return "нет сведений";
  const declared = (stack.match(/(?:\d+px\/\S+\s+)?["']?([^,"']+)["']?/)?.[1] ?? "")
    .trim()
    .toLowerCase();
  const text = rendered
    .map((font) => `${font.family}${font.custom ? " (веб-шрифт)" : ""}`)
    .join(", ");
  const primary = rendered.reduce((a, b) => (b.glyphs > a.glyphs ? b : a));
  const substituted =
    declared &&
    !primary.custom &&
    !primary.family.toLowerCase().includes(declared.split(" ").pop());
  return substituted ? `${text} — ⚠ объявлен «${declared}», отрисован системный шрифт` : text;
}

function elementName(element) {
  if (!element) return "—";
  return `\`${element.selector}\`${element.text ? ` «${element.text.slice(0, 30)}»` : ""}`;
}

function sizeDifference(result) {
  const ref = result.reference;
  const cur = result.current;
  const refW = ref.width / result.refFit;
  const refH = ref.height / result.refFit;
  if (Math.abs(refW - cur.width) < 1 && Math.abs(refH - cur.height) < 1) return null;
  const d = result.density;
  return `⚠ Размеры различаются: эталон ${round1(refW / d)}×${round1(refH / d)} CSS px, текущий ${round1(cur.width / d)}×${round1(cur.height / d)} CSS px. Проверьте окно (\`viewport\`), плотность (\`scale\`) и режим снимка (\`fullPage\`, \`selector\`), прежде чем разбирать области.`;
}

function renderSuiteReport(suite, results, suiteDir) {
  const lines = [`# Визуальная сверка · ${suite.title}`, ""];
  const real = results.reduce((sum, result) => sum + result.realCount, 0);
  const failed = results.filter((result) => result.status === "error").length;
  lines.push(
    `Сверок: ${results.length} · с реальными отличиями: ${results.filter((result) => result.status === "diff").length} · совпали: ${results.filter((result) => result.status === "match").length}${failed ? ` · не состоялись: ${failed}` : ""} · реальных отличий всего: ${real}`,
    "",
  );
  lines.push(
    "| Сверка | Итог | Реальные | Рендеринг | Отличаются | Отчёт |",
    "| --- | --- | --- | --- | --- | --- |",
  );
  for (const result of results) {
    const status =
      result.status === "error"
        ? "⚠ не состоялась"
        : result.status === "diff"
          ? "❌ есть отличия"
          : "✅ совпадает";
    const share = result.stats
      ? percent(result.stats.diff + result.stats.size, result.stats.total)
      : "—";
    const link = relative(suiteDir, join(suiteDir, result.id, "report.md"))
      .split(sep)
      .join("/");
    lines.push(
      `| ${cell(`${result.id} · ${result.title}`)} | ${status}${result.error ? `: ${cell(result.error)}` : ""} | ${result.realCount} | ${result.noiseCount} | ${share} | [report.md](${link}) · [тепловая карта](${result.id}/heatmap.png) |`,
    );
  }
  return `${lines.join("\n")}\n`;
}

function briefResult(result) {
  return {
    id: result.id,
    title: result.title,
    status: result.status,
    error: result.error,
    realCount: result.realCount,
    noiseCount: result.noiseCount,
    regions: result.regions?.map((region) => ({
      id: region.id,
      kind: region.kind,
      real: region.real,
      css: region.css,
      hint: region.hint,
      element: region.element?.selector ?? null,
    })),
  };
}

function printCheck(result, outDir) {
  if (result.status === "error") {
    log(`⚠ ${result.id} · ${result.title}: сверка не состоялась — ${result.error}`);
    return;
  }
  log(`${result.realCount > 0 ? "✗" : "✓"} ${result.id} · ${result.title}: ${summaryLine(result)}`);
  for (const region of result.regions.slice(0, 12)) {
    const where = `${region.css.x},${region.css.y} ${region.css.w}×${region.css.h}`;
    log(
      `   ${region.id.padEnd(4)} ${(region.real ? "" : "⚪ ") + region.label}`.padEnd(24) +
        ` ${where.padEnd(24)} ${region.element ? elementName(region.element).replaceAll("`", "") : ""}`,
    );
  }
  if (result.regions.length > 12) log(`   … ещё ${result.regions.length - 12}`);
  for (const group of result.groups) {
    log(`   ↳ одна причина? ${group.ids.join(", ")} — ${group.label}: ${group.text}`);
  }
  log(`   отчёт: ${join(outDir, "report.md")}`);
}

function exitCodeFor(results) {
  if (results.some((result) => result.status === "error")) return 2;
  return results.some((result) => result.realCount > 0) ? 1 : 0;
}

// ─── разбор аргументов и описаний ───────────────────────────────────────────

async function launchBrowser({ channel, headed }) {
  // Браузеры Playwright в среде разработки не скачиваются (README), поэтому
  // сначала — установленные Chrome и Edge, затем — кэш Playwright.
  const candidates = channel ? [channel] : ["chrome", "msedge", "chromium"];
  const failures = [];
  for (const candidate of candidates) {
    try {
      const browser = await chromium.launch({
        channel: candidate === "chromium" ? undefined : candidate,
        headless: !headed,
      });
      return { browser, channel: candidate, label: `${candidate} ${browser.version()}` };
    } catch (error) {
      failures.push(`  ${candidate}: ${firstLine(error)}`);
    }
  }
  throw new Error(`браузер не запустился:\n${failures.join("\n")}`);
}

function assertSuite(suite, file) {
  if (!suite || typeof suite !== "object")
    throw new Error(`${file}: нет export default с описанием сверки`);
  if (!suite.title) throw new Error(`${file}: нет title`);
  if (!Array.isArray(suite.checks) || suite.checks.length === 0)
    throw new Error(`${file}: нет checks`);
  const ids = new Set();
  for (const check of suite.checks) {
    if (!check.id || !/^[\w-]+$/.test(check.id)) {
      throw new Error(`${file}: id сверки — латиница, цифры, дефис: ${check.id}`);
    }
    if (ids.has(check.id)) throw new Error(`${file}: повторяется id ${check.id}`);
    ids.add(check.id);
    if (!check.ref) throw new Error(`${file}: у ${check.id} нет ref`);
    if (!check.cur && !check.url) throw new Error(`${file}: у ${check.id} нет url или cur`);
  }
}

function resolveSuiteDir(suitePath, out) {
  if (out) return resolve(out);
  const dir = dirname(suitePath);
  const inside = relative(ARTIFACTS_DIR, dir);
  if (inside && !inside.startsWith("..") && !isAbsolute(inside)) return dir;
  return join(ARTIFACTS_DIR, basename(suitePath, extname(suitePath)).replace(/\.parity$/, ""));
}

function currentShorthand(check) {
  const { url, selector, fullPage, waitFor, mask, mock, setup } = check;
  return { url, selector, fullPage, waitFor, mask, mock, setup };
}

function normalizeTarget(value, baseDir, role) {
  if (typeof value === "string") return targetFromString(value, baseDir, {});
  if (value?.file) return { ...value, file: resolveFile(value.file, baseDir) };
  if (value?.url) return { ...value };
  throw new Error(`${role === "ref" ? "эталон" : "текущее"}: нужен путь к картинке или адрес`);
}

function targetFromString(value, baseDir, extra) {
  const isImage = IMAGE_EXTENSIONS.has(extname(value.split("?")[0]).toLowerCase());
  if (!/^https?:\/\//.test(value) && isImage) return { file: resolveFile(value, baseDir) };
  return { url: value, ...dropUndefined(extra) };
}

function resolveFile(file, baseDir) {
  const path = isAbsolute(file) ? file : resolve(baseDir, file);
  if (!existsSync(path)) throw new Error(`файл не найден: ${path}`);
  return path;
}

function dropUndefined(object) {
  return Object.fromEntries(
    Object.entries(object).filter(
      ([, value]) => value !== undefined && !(Array.isArray(value) && value.length === 0),
    ),
  );
}

function fullPageFlag(values) {
  if (values["full-page"]) return true;
  if (values["no-full-page"]) return false;
  return undefined;
}

function splitList(value) {
  return (value ?? "")
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

function parseNumber(value, flag) {
  if (value === undefined) return undefined;
  const number = Number(value);
  if (!Number.isFinite(number)) throw new Error(`${flag}: ожидалось число, получено ${value}`);
  return number;
}

function parsePair(value, flag) {
  if (value === undefined) return undefined;
  const [dx, dy] = value.split(",").map(Number);
  if (!Number.isFinite(dx) || !Number.isFinite(dy)) throw new Error(`${flag}: ожидалось dx,dy`);
  return { dx, dy };
}

function parseViewport(value) {
  if (value === undefined) return undefined;
  const match = /^(\d+)[x×](\d+)$/.exec(value);
  if (!match) throw new Error(`--viewport: ожидалось 1440x900, получено ${value}`);
  return { width: Number(match[1]), height: Number(match[2]) };
}

function parseRects(value) {
  if (value === undefined) return undefined;
  return value.split(";").map((part) => {
    const [x, y, width, height] = part.split(",").map(Number);
    if (![x, y, width, height].every(Number.isFinite))
      throw new Error(`--ignore: ожидалось x,y,w,h — ${part}`);
    return { x, y, width, height };
  });
}

function scaleRect(rect, factor) {
  return {
    x: rect.x * factor,
    y: rect.y * factor,
    width: rect.width * factor,
    height: rect.height * factor,
  };
}

function displayPath(file) {
  const inside = relative(REPO_ROOT, file);
  return inside && !inside.startsWith("..") && !isAbsolute(inside)
    ? inside.split(sep).join("/")
    : file;
}

function cell(value) {
  return String(value ?? "")
    .replaceAll("|", "\\|")
    .replaceAll("\n", " ");
}

function formatDate(date) {
  return new Intl.DateTimeFormat("ru-RU", {
    dateStyle: "short",
    timeStyle: "short",
    timeZone: DEFAULTS.timezoneId,
  }).format(date);
}
