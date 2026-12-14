/**
 * Сравнение эталона с текущим снимком. Выполняется в странице браузера:
 * декодирование, канвас и кодирование PNG там бесплатны и не требуют
 * зависимостей.
 *
 * Каждый пиксель получает класс:
 *   - совпадает — цветовая разница (YIQ) не выше порога;
 *   - сглаживание — пиксель антиалиасинга в одном из снимков;
 *   - сдвиг — тот же цвет есть рядом, в пределах `shiftRadius` пикселей
 *     (субпиксельное позиционирование, округление);
 *   - отличие — всё остальное;
 *   - вне пересечения — есть только в одном снимке (разные размеры);
 *   - исключён — маски и прямоугольники `ignore`.
 *
 * Отличия собираются в области. Для каждой области считаются признаки — фон,
 * «чернила» (всё, что не фон), их габарит и цвет, перекрытие форм и лучший
 * локальный сдвиг — и по ним ставится вид: цвет, сдвиг, габарит, начертание
 * текста, нет в текущем, лишнее, содержимое, вероятный рендеринг.
 *
 * Функция самодостаточна: Playwright сериализует её в page.evaluate, поэтому
 * все помощники объявлены внутри. Входы читаются, а результаты пишутся через
 * fetch на служебный адрес, который обслуживает раннер (page.route).
 */
export async function analyzeInPage(options) {
  const MAX_YIQ = 35215;
  const SAME = 0;
  const ANTIALIAS = 1;
  const SHIFT = 2;
  const DIFF = 3;
  const SIZE = 4;
  const IGNORED = 5;
  const EMPTY = 6;
  const NOISE_KINDS = new Set(["rendering"]);
  const MAX_DESCRIBED = 200;

  const {
    inputs,
    outBase,
    labels,
    kindLabels,
    offset,
    align,
    fit,
    threshold,
    shift,
    merge,
    minRegion,
    maxRegions,
    density,
    ignoreRef,
    ignoreCur,
  } = options;
  const maxDelta = MAX_YIQ * threshold ** 2;
  const inkDelta = MAX_YIQ * (threshold * 2) ** 2;
  // Цвет тонкого текста зависит от толщины штриха и сглаживания: разные
  // токены отличаются сильнее, чем один токен при разной растеризации.
  const inkColorDelta = MAX_YIQ * 0.08 ** 2;
  const shiftRadius = Math.round(shift * density);
  const blurRadius = Math.max(1, Math.round(density));
  const started = performance.now();

  const refSource = await loadBitmap(inputs.ref);
  const curBitmap = await loadBitmap(inputs.cur);
  // fit: "width" — эталон другой плотности (экспорт @2x против снимка @1x)
  // приводится к ширине текущего снимка сглаженным ресемплингом.
  const refBitmap =
    fit === "width" && refSource.width !== curBitmap.width
      ? await createImageBitmap(refSource, {
          resizeWidth: curBitmap.width,
          resizeHeight: Math.max(
            1,
            Math.round((refSource.height * curBitmap.width) / refSource.width),
          ),
          resizeQuality: "high",
        })
      : refSource;
  const fitFactor = refSource.width / refBitmap.width;
  // Допуск «массы чернил» для рендеринга: ресемплинг эталона сам по себе
  // меняет её на 10–25 %, при снимках одной плотности — на единицы процентов.
  const massTolerance = options.massTolerance ?? (fitFactor !== 1 ? 0.25 : 0.12);

  let dx = Math.round(offset.dx);
  let dy = Math.round(offset.dy);
  let aligned = null;
  if (align > 0) {
    aligned = findGlobalOffset(refBitmap, curBitmap, dx, dy, Math.round(align * density));
    dx = aligned.dx;
    dy = aligned.dy;
  }

  // Эталон и текущий снимок лежат на общем холсте; при смещении холст
  // расширяется, чтобы оба поместились целиком.
  const refOrigin = { x: Math.max(0, -dx), y: Math.max(0, -dy) };
  const curOrigin = { x: Math.max(0, dx), y: Math.max(0, dy) };
  const W = Math.max(refOrigin.x + refBitmap.width, curOrigin.x + curBitmap.width);
  const H = Math.max(refOrigin.y + refBitmap.height, curOrigin.y + curBitmap.height);
  const N = W * H;
  const refBox = boxOf(refOrigin, refBitmap);
  const curBox = boxOf(curOrigin, curBitmap);

  const refCanvas = paintCanvas(refBitmap, refOrigin);
  const curCanvas = paintCanvas(curBitmap, curOrigin);
  const A = readPixels(refCanvas);
  const B = readPixels(curCanvas);
  const A32 = new Uint32Array(A.buffer, A.byteOffset, N);
  const B32 = new Uint32Array(B.buffer, B.byteOffset, N);
  const YA = luminance(A);
  const YB = luminance(B);

  const ignored = new Uint8Array(N);
  for (const rect of ignoreRef) markIgnored(rect, 1 / fitFactor, refOrigin);
  for (const rect of ignoreCur) markIgnored(rect, 1, curOrigin);

  // ─── классы пикселей ─────────────────────────────────────────────────────

  const cls = new Uint8Array(N);
  const mag = new Float32Array(N);
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      const k = y * W + x;
      if (ignored[k]) {
        cls[k] = IGNORED;
        continue;
      }
      const inRef = inside(refBox, x, y);
      const inCur = inside(curBox, x, y);
      if (!(inRef && inCur)) {
        cls[k] = inRef || inCur ? SIZE : EMPTY;
        continue;
      }
      const delta = colorDelta(A, k * 4, B, k * 4);
      if (delta <= maxDelta) continue;
      mag[k] = Math.sqrt(delta / MAX_YIQ);
      if (isAntialiased(YA, A32, B32, x, y) || isAntialiased(YB, B32, A32, x, y)) {
        cls[k] = ANTIALIAS;
      } else if (
        shiftRadius > 0 &&
        hasNearMatch(A, B, curBox, k, x, y) &&
        hasNearMatch(B, A, refBox, k, x, y)
      ) {
        cls[k] = SHIFT;
      } else {
        cls[k] = DIFF;
      }
    }
  }

  const counts = [0, 0, 0, 0, 0, 0, 0];
  for (let k = 0; k < N; k++) counts[cls[k]]++;
  const stats = {
    total: N,
    compared: counts[SAME] + counts[ANTIALIAS] + counts[SHIFT] + counts[DIFF],
    same: counts[SAME],
    antialias: counts[ANTIALIAS],
    shift: counts[SHIFT],
    diff: counts[DIFF],
    size: counts[SIZE],
    ignored: counts[IGNORED],
  };

  // ─── области отличий ─────────────────────────────────────────────────────

  const regions = extractRegions();
  for (const region of regions.slice(0, MAX_DESCRIBED))
    Object.assign(region, describeRegion(region));
  for (const region of regions.slice(MAX_DESCRIBED))
    Object.assign(region, { kind: "content", evidence: {} });
  for (const region of regions) region.real = !NOISE_KINDS.has(region.kind);
  regions.sort((a, b) => Number(b.real) - Number(a.real) || b.score - a.score);
  regions.forEach((region, index) => {
    region.id = `R${index + 1}`;
    region.css = {
      x: round1((region.x - curOrigin.x) / density),
      y: round1((region.y - curOrigin.y) / density),
      w: round1(region.w / density),
      h: round1(region.h / density),
    };
  });

  // ─── изображения ─────────────────────────────────────────────────────────

  const invertedCanvas = newCanvas(W, H);
  const differenceCanvas = newCanvas(W, H);
  const marksCanvas = newCanvas(W, H);
  const heatCanvas = newCanvas(W, H);
  renderLayers();
  drawRegionBoxes(heatCanvas.getContext("2d"), regions.slice(0, maxRegions));

  const files = {
    reference: "reference.png",
    current: "current.png",
    inverted: "inverted-overlay.png",
    difference: "difference.png",
    heatmap: "heatmap.png",
    overview: "overview.png",
  };
  await upload(files.reference, refCanvas);
  await upload(files.current, curCanvas);
  await upload(files.inverted, invertedCanvas);
  await upload(files.difference, differenceCanvas);
  await upload(files.heatmap, heatCanvas);
  await upload(files.overview, renderOverview());
  for (const region of regions.slice(0, maxRegions)) {
    region.crop = `regions/${region.id.replace(/^R(\d)$/, "R0$1")}.png`;
    await upload(region.crop, renderCrop(region));
  }

  return {
    width: W,
    height: H,
    refSize: { width: refSource.width, height: refSource.height },
    refFit: fitFactor,
    massTolerance,
    curSize: { width: curBitmap.width, height: curBitmap.height },
    refOrigin,
    curOrigin,
    offset: { dx, dy },
    aligned: aligned !== null,
    stats,
    regions,
    files,
    durationMs: Math.round(performance.now() - started),
  };

  // ─── помощники ───────────────────────────────────────────────────────────

  async function loadBitmap(url) {
    const response = await fetch(url);
    if (!response.ok) throw new Error(`не удалось прочитать ${url}: ${response.status}`);
    return createImageBitmap(await response.blob());
  }

  function boxOf(origin, bitmap) {
    return {
      x0: origin.x,
      y0: origin.y,
      x1: origin.x + bitmap.width,
      y1: origin.y + bitmap.height,
    };
  }

  function inside(box, x, y) {
    return x >= box.x0 && x < box.x1 && y >= box.y0 && y < box.y1;
  }

  function newCanvas(width, height) {
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    return canvas;
  }

  function paintCanvas(bitmap, origin) {
    const canvas = newCanvas(W, H);
    canvas.getContext("2d").drawImage(bitmap, origin.x, origin.y);
    return canvas;
  }

  function readPixels(canvas) {
    return canvas.getContext("2d", { willReadFrequently: true }).getImageData(0, 0, W, H).data;
  }

  function clamp(value, min, max) {
    return value < min ? min : value > max ? max : value;
  }

  function round1(value) {
    return Math.round(value * 10) / 10;
  }

  function round2(value) {
    return Math.round(value * 100) / 100;
  }

  function markIgnored(rect, factor, origin) {
    const x0 = clamp(Math.floor(rect.x * factor + origin.x), 0, W);
    const x1 = clamp(Math.ceil((rect.x + rect.width) * factor + origin.x), 0, W);
    const y0 = clamp(Math.floor(rect.y * factor + origin.y), 0, H);
    const y1 = clamp(Math.ceil((rect.y + rect.height) * factor + origin.y), 0, H);
    for (let y = y0; y < y1; y++) ignored.fill(1, y * W + x0, y * W + x1);
  }

  /** Яркость с наложением прозрачности на белый — как у pixelmatch. */
  function luminance(data) {
    const out = new Float32Array(N);
    for (let k = 0, i = 0; k < N; k++, i += 4) {
      const a = data[i + 3] / 255;
      const r = 255 + (data[i] - 255) * a;
      const g = 255 + (data[i + 1] - 255) * a;
      const b = 255 + (data[i + 2] - 255) * a;
      out[k] = r * 0.29889531 + g * 0.58662247 + b * 0.11448223;
    }
    return out;
  }

  /** Квадрат перцептивной разницы цветов в YIQ (Kotsarenko, Ramos), 0…35215. */
  function yiq(dr, dg, db) {
    const y = dr * 0.29889531 + dg * 0.58662247 + db * 0.11448223;
    const i = dr * 0.59597799 - dg * 0.2741761 - db * 0.32180189;
    const q = dr * 0.21147017 - dg * 0.52261711 + db * 0.31114694;
    return 0.5053 * y * y + 0.299 * i * i + 0.1957 * q * q;
  }

  function colorDelta(P, i, Q, j) {
    if (P[i] === Q[j] && P[i + 1] === Q[j + 1] && P[i + 2] === Q[j + 2] && P[i + 3] === Q[j + 3])
      return 0;
    const a1 = P[i + 3] / 255;
    const a2 = Q[j + 3] / 255;
    return yiq(
      255 + (P[i] - 255) * a1 - (255 + (Q[j] - 255) * a2),
      255 + (P[i + 1] - 255) * a1 - (255 + (Q[j + 1] - 255) * a2),
      255 + (P[i + 2] - 255) * a1 - (255 + (Q[j + 2] - 255) * a2),
    );
  }

  function deltaToColor(P, i, color) {
    const a = P[i + 3] / 255;
    return yiq(
      255 + (P[i] - 255) * a - color.r,
      255 + (P[i + 1] - 255) * a - color.g,
      255 + (P[i + 2] - 255) * a - color.b,
    );
  }

  function colorDistance(c1, c2) {
    return yiq(c1.r - c2.r, c1.g - c2.g, c1.b - c2.b);
  }

  /**
   * Пиксель сглаживания: у него есть и более тёмный, и более светлый сосед,
   * не больше двух одинаковых соседей, а крайний по яркости сосед лежит в
   * сплошной заливке в обоих снимках (алгоритм Vysniauskas, как в pixelmatch).
   */
  function isAntialiased(Y, own32, other32, x1, y1) {
    const x0 = Math.max(x1 - 1, 0);
    const y0 = Math.max(y1 - 1, 0);
    const x2 = Math.min(x1 + 1, W - 1);
    const y2 = Math.min(y1 + 1, H - 1);
    const center = Y[y1 * W + x1];
    let zeroes = x1 === x0 || x1 === x2 || y1 === y0 || y1 === y2 ? 1 : 0;
    let min = 0;
    let max = 0;
    let minX = 0;
    let minY = 0;
    let maxX = 0;
    let maxY = 0;
    for (let x = x0; x <= x2; x++) {
      for (let y = y0; y <= y2; y++) {
        if (x === x1 && y === y1) continue;
        const delta = center - Y[y * W + x];
        if (delta === 0) {
          zeroes++;
          if (zeroes > 2) return false;
        } else if (delta < min) {
          min = delta;
          minX = x;
          minY = y;
        } else if (delta > max) {
          max = delta;
          maxX = x;
          maxY = y;
        }
      }
    }
    if (min === 0 || max === 0) return false;
    return (
      (hasManySiblings(own32, minX, minY) && hasManySiblings(other32, minX, minY)) ||
      (hasManySiblings(own32, maxX, maxY) && hasManySiblings(other32, maxX, maxY))
    );
  }

  function hasManySiblings(img32, x1, y1) {
    const x0 = Math.max(x1 - 1, 0);
    const y0 = Math.max(y1 - 1, 0);
    const x2 = Math.min(x1 + 1, W - 1);
    const y2 = Math.min(y1 + 1, H - 1);
    const value = img32[y1 * W + x1];
    let zeroes = x1 === x0 || x1 === x2 || y1 === y0 || y1 === y2 ? 1 : 0;
    for (let x = x0; x <= x2; x++) {
      for (let y = y0; y <= y2; y++) {
        if (x === x1 && y === y1) continue;
        if (img32[y * W + x] === value) {
          zeroes++;
          if (zeroes > 2) return true;
        }
      }
    }
    return false;
  }

  /** Цвет пикселя P[k] есть в Q в пределах shiftRadius. */
  function hasNearMatch(P, Q, qBox, k, x, y) {
    const i = k * 4;
    const xa = Math.max(x - shiftRadius, qBox.x0);
    const xb = Math.min(x + shiftRadius, qBox.x1 - 1);
    const ya = Math.max(y - shiftRadius, qBox.y0);
    const yb = Math.min(y + shiftRadius, qBox.y1 - 1);
    for (let yy = ya; yy <= yb; yy++) {
      for (let xx = xa; xx <= xb; xx++) {
        if (xx === x && yy === y) continue;
        if (colorDelta(P, i, Q, (yy * W + xx) * 4) <= maxDelta) return true;
      }
    }
    return false;
  }

  function findGlobalOffset(ref, cur, baseDx, baseDy, radius) {
    const factor = Math.max(1, Math.ceil(Math.max(ref.width, cur.width) / 400));
    const small1 = grayOf(ref, factor);
    const small2 = grayOf(cur, factor);
    const r = Math.max(1, Math.ceil(radius / factor));
    const cx = Math.round(baseDx / factor);
    const cy = Math.round(baseDy / factor);
    let best = { cost: Number.POSITIVE_INFINITY, x: cx, y: cy };
    for (let oy = cy - r; oy <= cy + r; oy++) {
      for (let ox = cx - r; ox <= cx + r; ox++) {
        const cost = alignCost(small1, small2, ox, oy, 1);
        if (cost < best.cost) best = { cost, x: ox, y: oy };
      }
    }
    if (factor === 1) return { dx: best.x, dy: best.y };
    const full1 = grayOf(ref, 1);
    const full2 = grayOf(cur, 1);
    const fx = best.x * factor;
    const fy = best.y * factor;
    let fine = { cost: Number.POSITIVE_INFINITY, x: fx, y: fy };
    for (let oy = fy - factor; oy <= fy + factor; oy++) {
      for (let ox = fx - factor; ox <= fx + factor; ox++) {
        const cost = alignCost(full1, full2, ox, oy, 2);
        if (cost < fine.cost) fine = { cost, x: ox, y: oy };
      }
    }
    return { dx: fine.x, dy: fine.y };
  }

  function grayOf(bitmap, factor) {
    const w = Math.max(1, Math.round(bitmap.width / factor));
    const h = Math.max(1, Math.round(bitmap.height / factor));
    const canvas = newCanvas(w, h);
    const ctx = canvas.getContext("2d", { willReadFrequently: true });
    ctx.drawImage(bitmap, 0, 0, w, h);
    const data = ctx.getImageData(0, 0, w, h).data;
    const g = new Float32Array(w * h);
    for (let k = 0, i = 0; k < g.length; k++, i += 4) {
      g[k] = data[i] * 0.299 + data[i + 1] * 0.587 + data[i + 2] * 0.114;
    }
    return { w, h, g };
  }

  /** Средняя разница яркости, когда `b` лежит в точке (ox, oy) изображения `a`. */
  function alignCost(a, b, ox, oy, step) {
    const x0 = Math.max(0, ox);
    const y0 = Math.max(0, oy);
    const x1 = Math.min(a.w, ox + b.w);
    const y1 = Math.min(a.h, oy + b.h);
    if (x1 - x0 < Math.min(a.w, b.w) * 0.5 || y1 - y0 < Math.min(a.h, b.h) * 0.5) {
      return Number.POSITIVE_INFINITY;
    }
    let sum = 0;
    let n = 0;
    for (let y = y0; y < y1; y += step) {
      for (let x = x0; x < x1; x += step) {
        sum += Math.abs(a.g[y * a.w + x] - b.g[(y - oy) * b.w + (x - ox)]);
        n++;
      }
    }
    return sum / n;
  }

  // ─── области ─────────────────────────────────────────────────────────────

  /**
   * Отличия группируются на сетке 4×4 px: занятые клетки расширяются на
   * радиус слияния, связные компоненты становятся областями. Габарит области —
   * по самим пикселям отличий, а не по клеткам.
   */
  function extractRegions() {
    const cell = 4;
    const gw = Math.ceil(W / cell);
    const gh = Math.ceil(H / cell);
    const hot = new Uint8Array(gw * gh);
    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const c = cls[y * W + x];
        if (c === DIFF || c === SIZE) hot[((y / cell) | 0) * gw + ((x / cell) | 0)] = 1;
      }
    }
    const grown = dilate(hot, gw, gh, Math.max(1, Math.ceil((merge * density) / cell)));
    const label = new Int32Array(gw * gh).fill(-1);
    const stack = new Int32Array(gw * gh);
    let components = 0;
    for (let start = 0; start < gw * gh; start++) {
      if (!grown[start] || label[start] >= 0) continue;
      let top = 0;
      stack[top++] = start;
      label[start] = components;
      while (top > 0) {
        const c = stack[--top];
        const cx = c % gw;
        const cy = (c / gw) | 0;
        for (let ny = Math.max(0, cy - 1); ny <= Math.min(gh - 1, cy + 1); ny++) {
          for (let nx = Math.max(0, cx - 1); nx <= Math.min(gw - 1, cx + 1); nx++) {
            const n = ny * gw + nx;
            if (grown[n] && label[n] < 0) {
              label[n] = components;
              stack[top++] = n;
            }
          }
        }
      }
      components++;
    }

    const acc = Array.from({ length: components }, () => ({
      x0: W,
      y0: H,
      x1: -1,
      y1: -1,
      pixels: 0,
      sizePixels: 0,
      refOnly: 0,
      curOnly: 0,
      score: 0,
      magSum: 0,
    }));
    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const k = y * W + x;
        const c = cls[k];
        if (c !== DIFF && c !== SIZE) continue;
        const a = acc[label[((y / cell) | 0) * gw + ((x / cell) | 0)]];
        if (x < a.x0) a.x0 = x;
        if (x > a.x1) a.x1 = x;
        if (y < a.y0) a.y0 = y;
        if (y > a.y1) a.y1 = y;
        if (c === DIFF) {
          a.pixels++;
          a.magSum += mag[k];
          a.score += 0.35 + mag[k];
        } else {
          a.sizePixels++;
          a.score += 0.6;
          if (inside(refBox, x, y)) a.refOnly++;
          else a.curOnly++;
        }
      }
    }

    const minPixels = Math.max(1, Math.round(minRegion * density * density));
    return acc
      .filter((a) => a.x1 >= 0 && a.pixels + a.sizePixels >= minPixels)
      .map((a) => ({
        x: a.x0,
        y: a.y0,
        w: a.x1 - a.x0 + 1,
        h: a.y1 - a.y0 + 1,
        pixels: a.pixels,
        sizePixels: a.sizePixels,
        refOnly: a.refOnly,
        curOnly: a.curOnly,
        meanDelta: a.pixels > 0 ? round2(a.magSum / a.pixels) : 0,
        density: round2((a.pixels + a.sizePixels) / ((a.x1 - a.x0 + 1) * (a.y1 - a.y0 + 1))),
        score: Math.round(a.score),
      }))
      .sort((a, b) => b.score - a.score);
  }

  /** Максимум-фильтр по квадрату радиуса r: сначала строки, затем столбцы. */
  function dilate(src, w, h, r) {
    const tmp = new Uint8Array(src.length);
    const out = new Uint8Array(src.length);
    for (let y = 0; y < h; y++) {
      let last = -1_000_000;
      for (let x = 0; x < Math.min(w, r); x++) if (src[y * w + x]) last = x;
      for (let x = 0; x < w; x++) {
        const ahead = x + r;
        if (ahead < w && src[y * w + ahead]) last = ahead;
        if (last >= x - r) tmp[y * w + x] = 1;
      }
    }
    for (let x = 0; x < w; x++) {
      let last = -1_000_000;
      for (let y = 0; y < Math.min(h, r); y++) if (tmp[y * w + x]) last = y;
      for (let y = 0; y < h; y++) {
        const ahead = y + r;
        if (ahead < h && tmp[ahead * w + x]) last = ahead;
        if (last >= y - r) out[y * w + x] = 1;
      }
    }
    return out;
  }

  function describeRegion(region) {
    if (region.sizePixels / (region.pixels + region.sizePixels) > 0.5) {
      return { kind: "size", evidence: { only: region.refOnly >= region.curOnly ? "ref" : "cur" } };
    }
    const pad = Math.max(2, Math.round(3 * density));
    const x0 = Math.max(0, region.x - pad);
    const y0 = Math.max(0, region.y - pad);
    const x1 = Math.min(W, region.x + region.w + pad);
    const y1 = Math.min(H, region.y + region.h + pad);
    const bw = x1 - x0;
    const bh = y1 - y0;

    const bgRef = dominantColor(A, refBox, x0, y0, x1, y1);
    const bgCur = dominantColor(B, curBox, x0, y0, x1, y1);
    const inkRef = inkLayer(A, refBox, bgRef, x0, y0, bw, bh);
    const inkCur = inkLayer(B, curBox, bgCur, x0, y0, bw, bh);
    const bgDiffers = colorDistance(bgRef, bgCur) > maxDelta;
    const inkDiffers =
      inkRef.color !== null &&
      inkCur.color !== null &&
      colorDistance(inkRef.color, inkCur.color) > inkColorDelta;
    const evidence = {
      bgChanged: bgDiffers,
      inkChanged: inkDiffers,
      bgRef: bgRef.hex,
      bgCur: bgCur.hex,
      inkRef: inkRef.color?.hex ?? null,
      inkCur: inkCur.color?.hex ?? null,
      inkRefPx: inkRef.count,
      inkCurPx: inkCur.count,
      inkBoxRef: inkRef.box,
      inkBoxCur: inkCur.box,
    };
    const minInk = Math.max(6, Math.round(3 * density * density));
    if (inkRef.count < minInk && inkCur.count < minInk) {
      return { kind: bgDiffers ? "color" : "rendering", evidence };
    }
    if (inkCur.count < minInk || inkCur.count < inkRef.count * 0.2)
      return { kind: "missing", evidence };
    if (inkRef.count < minInk || inkRef.count < inkCur.count * 0.2)
      return { kind: "extra", evidence };

    if (bgDiffers) {
      // фон сменился под теми же чернилами: кнопка другого цвета, подсветка строки
      const swap = backgroundSwapShare(bgRef, bgCur, x0, y0, x1, y1);
      evidence.bgSwap = round2(swap);
      if (swap >= 0.3) return { kind: "color", evidence };
    }

    const overlap = overlapMatcher(inkRef, inkCur, bw, bh);
    const base = overlap(0, 0);
    const best = bestOffset(overlap, Math.min(48, Math.max(4, Math.round(24 * density))));
    const ratio = inkCur.count / inkRef.count;
    evidence.overlap = round2(base);
    evidence.bestOffset = { dx: best.dx, dy: best.dy, overlap: round2(best.score) };
    evidence.inkRatio = round2(ratio);
    // сдвиг — если он убирает хотя бы половину несовпадения и формы почти сходятся
    const shifted = best.dx !== 0 || best.dy !== 0;
    if (shifted && best.score >= 0.9 && best.score - base >= Math.max(0.05, (1 - base) / 2)) {
      return { kind: "shift", evidence };
    }
    const tolerance = Math.max(1, Math.round(2 * density));
    const sameBox =
      Math.abs(inkRef.box.x - inkCur.box.x) <= tolerance &&
      Math.abs(inkRef.box.y - inkCur.box.y) <= tolerance &&
      Math.abs(inkRef.box.x + inkRef.box.w - (inkCur.box.x + inkCur.box.w)) <= tolerance &&
      Math.abs(inkRef.box.y + inkRef.box.h - (inkCur.box.y + inkCur.box.h)) <= tolerance;
    const sameShape = base >= 0.85 || sameBox;
    if (sameShape && (bgDiffers || inkDiffers) && ratio > 0.75 && ratio < 1.33) {
      return { kind: "color", evidence };
    }
    // Число пикселей «чернил» неустойчиво к сглаживанию; «масса» (сумма отличий
    // от фона) при уменьшении и хинтинге сохраняется, а невязка после размытия
    // на ~1 CSS px гасит субпиксельное положение. Жирность, кегль и другой глиф
    // меняют и то и другое.
    const massRef = inkMass(A, refBox, bgRef, x0, y0, bw, bh);
    const massCur = inkMass(B, curBox, bgCur, x0, y0, bw, bh);
    const massRatio = massCur.mass / Math.max(1e-6, massRef.mass);
    const residual = blurredResidual(massRef.field, massCur.field, bw, bh, blurRadius);
    evidence.massRatio = round2(massRatio);
    evidence.residual = round2(residual);
    const massChange = Math.max(massRatio, 1 / Math.max(1e-6, massRatio)) - 1;
    if (sameShape && massChange <= massTolerance && residual < 0.25) {
      return { kind: "rendering", evidence };
    }
    if (sameShape) return { kind: "typography", evidence };
    // то же содержимое, растянутое до чужого габарита: кегль, размер иконки или блока
    const scaled = scaledOverlap(inkRef, inkCur, bw);
    evidence.scale = {
      x: round2(inkCur.box.w / inkRef.box.w),
      y: round2(inkCur.box.h / inkRef.box.h),
      overlap: round2(scaled),
    };
    if (scaled >= 0.75 || (ratio > 0.5 && ratio < 2)) return { kind: "geometry", evidence };
    return { kind: "content", evidence };
  }

  /** Доля пикселей, где в эталоне фон эталона, а в текущем — фон текущего. */
  function backgroundSwapShare(bgRef, bgCur, x0, y0, x1, y1) {
    let total = 0;
    let swapped = 0;
    for (let y = y0; y < y1; y++) {
      for (let x = x0; x < x1; x++) {
        if (!inside(refBox, x, y) || !inside(curBox, x, y)) continue;
        const k = y * W + x;
        if (ignored[k]) continue;
        total++;
        if (
          deltaToColor(A, k * 4, bgRef) <= inkDelta &&
          deltaToColor(B, k * 4, bgCur) <= inkDelta
        ) {
          swapped++;
        }
      }
    }
    return total > 0 ? swapped / total : 0;
  }

  /** Перекрытие чернил, когда рамка текущих растянута на рамку эталонных и наоборот. */
  function scaledOverlap(inkA, inkB, bw) {
    const hits = (ink, target, from, to) => {
      const samples = samplePoints(ink.mask, ink.count);
      const fx = to.w / from.w;
      const fy = to.h / from.h;
      let hit = 0;
      for (const p of samples) {
        const x = Math.round(to.x + ((p % bw) - from.x + 0.5) * fx - 0.5);
        const y = Math.round(to.y + (((p / bw) | 0) - from.y + 0.5) * fy - 0.5);
        if (x >= to.x && x < to.x + to.w && y >= to.y && y < to.y + to.h && target[y * bw + x]) {
          hit++;
        }
      }
      return hit / samples.length;
    };
    return (
      (hits(inkA, inkB.grown, inkA.box, inkB.box) + hits(inkB, inkA.grown, inkB.box, inkA.box)) / 2
    );
  }

  /** Поле «чернил» 0…1 — расстояние цвета до фона — и его сумма. */
  function inkMass(P, box, bg, x0, y0, bw, bh) {
    const field = new Float32Array(bw * bh);
    let mass = 0;
    for (let y = 0; y < bh; y++) {
      for (let x = 0; x < bw; x++) {
        const gx = x0 + x;
        const gy = y0 + y;
        if (!inside(box, gx, gy)) continue;
        const k = gy * W + gx;
        if (ignored[k]) continue;
        const value = Math.min(1, Math.sqrt(deltaToColor(P, k * 4, bg) / MAX_YIQ) * 1.5);
        field[y * bw + x] = value;
        mass += value;
      }
    }
    return { field, mass };
  }

  /** Σ|размытое A − размытое B| / большая из масс: 0 — неразличимо после размытия. */
  function blurredResidual(a, b, bw, bh, r) {
    const blurredA = blurLocal(a, bw, bh, r);
    const blurredB = blurLocal(b, bw, bh, r);
    let diff = 0;
    let massA = 0;
    let massB = 0;
    for (let i = 0; i < blurredA.length; i++) {
      diff += Math.abs(blurredA[i] - blurredB[i]);
      massA += blurredA[i];
      massB += blurredB[i];
    }
    return diff / Math.max(1e-6, massA, massB);
  }

  function blurLocal(src, bw, bh, r) {
    const tmp = new Float32Array(src.length);
    const out = new Float32Array(src.length);
    for (let y = 0; y < bh; y++) {
      for (let x = 0; x < bw; x++) {
        let sum = 0;
        for (let d = -r; d <= r; d++) {
          const xx = x + d;
          if (xx >= 0 && xx < bw) sum += src[y * bw + xx];
        }
        tmp[y * bw + x] = sum / (2 * r + 1);
      }
    }
    for (let y = 0; y < bh; y++) {
      for (let x = 0; x < bw; x++) {
        let sum = 0;
        for (let d = -r; d <= r; d++) {
          const yy = y + d;
          if (yy >= 0 && yy < bh) sum += tmp[yy * bw + x];
        }
        out[y * bw + x] = sum / (2 * r + 1);
      }
    }
    return out;
  }

  /** Самый частый цвет прямоугольника: гистограмма по 4 бита на канал, затем среднее корзины. */
  function dominantColor(P, box, x0, y0, x1, y1) {
    const hist = new Uint32Array(4096);
    const sums = new Float64Array(4096 * 3);
    const step = Math.max(1, Math.floor(Math.sqrt(((x1 - x0) * (y1 - y0)) / 40_000)));
    for (let y = y0; y < y1; y += step) {
      for (let x = x0; x < x1; x += step) {
        if (!inside(box, x, y)) continue;
        const k = y * W + x;
        if (ignored[k]) continue;
        addToHistogram(hist, sums, P, k * 4);
      }
    }
    return histogramPeak(hist, sums) ?? { r: 255, g: 255, b: 255, hex: "#FFFFFF" };
  }

  function addToHistogram(hist, sums, P, i) {
    const a = P[i + 3] / 255;
    const r = 255 + (P[i] - 255) * a;
    const g = 255 + (P[i + 1] - 255) * a;
    const b = 255 + (P[i + 2] - 255) * a;
    const key = ((r >> 4) << 8) | ((g >> 4) << 4) | (b >> 4);
    hist[key]++;
    sums[key * 3] += r;
    sums[key * 3 + 1] += g;
    sums[key * 3 + 2] += b;
  }

  function histogramPeak(hist, sums) {
    let best = -1;
    for (let key = 0; key < 4096; key++)
      if (hist[key] > 0 && (best < 0 || hist[key] > hist[best])) best = key;
    if (best < 0) return null;
    const n = hist[best];
    return colorOf(sums[best * 3] / n, sums[best * 3 + 1] / n, sums[best * 3 + 2] / n);
  }

  function colorOf(r, g, b) {
    const hex = [r, g, b]
      .map((v) => Math.round(v).toString(16).padStart(2, "0"))
      .join("")
      .toUpperCase();
    return { r, g, b, hex: `#${hex}` };
  }

  /**
   * «Чернила» — пиксели, заметно отличные от фона области: текст, линии, иконки.
   * Цвет чернил оценивается по самым насыщенным пикселям, чтобы полутона
   * и цветная кайма субпиксельного сглаживания текста его не искажали.
   */
  function inkLayer(P, box, bg, x0, y0, bw, bh) {
    const mask = new Uint8Array(bw * bh);
    const deltas = new Float32Array(bw * bh);
    let count = 0;
    let strongest = 0;
    let minX = bw;
    let minY = bh;
    let maxX = -1;
    let maxY = -1;
    for (let y = 0; y < bh; y++) {
      for (let x = 0; x < bw; x++) {
        const gx = x0 + x;
        const gy = y0 + y;
        if (!inside(box, gx, gy)) continue;
        const k = gy * W + gx;
        if (ignored[k]) continue;
        const delta = deltaToColor(P, k * 4, bg);
        if (delta <= inkDelta) continue;
        mask[y * bw + x] = 1;
        deltas[y * bw + x] = delta;
        if (delta > strongest) strongest = delta;
        count++;
        if (x < minX) minX = x;
        if (x > maxX) maxX = x;
        if (y < minY) minY = y;
        if (y > maxY) maxY = y;
      }
    }
    // Пиксель чернил — фон + (цвет − фон) × покрытие канала, покрытие 0…1 и при
    // субпиксельном сглаживании у каналов разное. Поэтому цвет чернил — самое
    // далёкое от фона значение каждого канала (85-й перцентиль — против выбросов).
    const channels = [[], [], []];
    for (let p = 0; p < mask.length; p++) {
      // 0.4 от максимума в квадратичной метрике ≈ 0.63 по расстоянию
      if (!mask[p] || deltas[p] < strongest * 0.4) continue;
      const i = ((y0 + ((p / bw) | 0)) * W + x0 + (p % bw)) * 4;
      const a = P[i + 3] / 255;
      channels[0].push(255 + (P[i] - 255) * a - bg.r);
      channels[1].push(255 + (P[i + 1] - 255) * a - bg.g);
      channels[2].push(255 + (P[i + 2] - 255) * a - bg.b);
    }
    const extreme = (values, base) => {
      values.sort((u, v) => Math.abs(u) - Math.abs(v));
      return base + values[Math.min(values.length - 1, Math.floor(values.length * 0.85))];
    };
    return {
      mask,
      grown: count > 0 ? dilate(mask, bw, bh, 1) : mask,
      count,
      box: count > 0 ? { x: minX, y: minY, w: maxX - minX + 1, h: maxY - minY + 1 } : null,
      color:
        channels[0].length > 0
          ? colorOf(
              extreme(channels[0], bg.r),
              extreme(channels[1], bg.g),
              extreme(channels[2], bg.b),
            )
          : null,
    };
  }

  /**
   * Перекрытие форм «чернил» при сдвиге текущего на (ox, oy): доля пикселей
   * одного снимка, у которых в другом в пределах 1 px есть «чернила».
   * Симметрично по обоим снимкам, по выборке до 6000 точек.
   */
  function overlapMatcher(inkA, inkB, bw, bh) {
    const samplesA = samplePoints(inkA.mask, inkA.count);
    const samplesB = samplePoints(inkB.mask, inkB.count);
    const hits = (samples, target, ox, oy) => {
      let hit = 0;
      for (const p of samples) {
        const x = (p % bw) + ox;
        const y = ((p / bw) | 0) + oy;
        if (x >= 0 && x < bw && y >= 0 && y < bh && target[y * bw + x]) hit++;
      }
      return hit / samples.length;
    };
    return (ox, oy) =>
      (hits(samplesA, inkB.grown, ox, oy) + hits(samplesB, inkA.grown, -ox, -oy)) / 2;
  }

  function samplePoints(mask, count) {
    const step = Math.max(1, Math.floor(count / 6000));
    const out = [];
    let seen = 0;
    for (let p = 0; p < mask.length; p++) {
      if (!mask[p]) continue;
      if (seen++ % step === 0) out.push(p);
    }
    return out;
  }

  function bestOffset(overlap, radius) {
    let best = { dx: 0, dy: 0, score: overlap(0, 0) };
    for (let oy = -radius; oy <= radius; oy += 2) {
      for (let ox = -radius; ox <= radius; ox += 2) {
        const score = overlap(ox, oy);
        if (score > best.score + 1e-9) best = { dx: ox, dy: oy, score };
      }
    }
    const cx = best.dx;
    const cy = best.dy;
    for (let oy = cy - 1; oy <= cy + 1; oy++) {
      for (let ox = cx - 1; ox <= cx + 1; ox++) {
        const score = overlap(ox, oy);
        if (score > best.score + 1e-9) best = { dx: ox, dy: oy, score };
      }
    }
    return best;
  }

  // ─── отрисовка ───────────────────────────────────────────────────────────

  function heatColor(t) {
    // жёлтый → оранжевый → малиновый
    if (t < 0.5) {
      const u = t / 0.5;
      return [255, 230 - 90 * u, 0];
    }
    const u = (t - 0.5) / 0.5;
    return [255 - 35 * u, 140 - 120 * u, 60 * u];
  }

  function renderLayers() {
    const weight = new Float32Array(N);
    for (let k = 0; k < N; k++) {
      if (cls[k] === DIFF) weight[k] = Math.min(1, 0.35 + mag[k] * 1.5);
      else if (cls[k] === SIZE) weight[k] = 0.6;
    }
    const radius = Math.max(2, Math.round(6 * density));
    boxBlur(weight, radius);
    boxBlur(weight, radius);

    const inverted = new ImageData(W, H);
    const difference = new ImageData(W, H);
    const marks = new ImageData(W, H);
    const heat = new ImageData(W, H);
    const inv = inverted.data;
    const dif = difference.data;
    const mk = marks.data;
    const ht = heat.data;
    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const k = y * W + x;
        const i = k * 4;
        const inRef = inside(refBox, x, y);
        const inCur = inside(curBox, x, y);
        inv[i + 3] = 255;
        dif[i + 3] = 255;
        mk[i + 3] = 255;
        ht[i + 3] = 255;
        if (inRef && inCur) {
          for (let c = 0; c < 3; c++) {
            const a = 255 + (A[i + c] - 255) * (A[i + 3] / 255);
            const b = 255 + (B[i + c] - 255) * (B[i + 3] / 255);
            inv[i + c] = (a + 255 - b) / 2;
            dif[i + c] = Math.min(255, Math.abs(a - b) * 3);
          }
        } else if (inRef || inCur) {
          const source = inRef ? A : B;
          inv[i] = (source[i] + 255) / 2;
          inv[i + 1] = source[i + 1] / 2;
          inv[i + 2] = (source[i + 2] + 255) / 2;
          dif[i] = 255;
          dif[i + 1] = 0;
          dif[i + 2] = 255;
        } else {
          inv[i] = 255;
          inv[i + 1] = 255;
          inv[i + 2] = 255;
        }

        const gray = inCur ? YB[k] : inRef ? YA[k] : 255;
        const base = 255 - (255 - gray) * 0.4;
        let r = base;
        let g = base;
        let b = base;
        const t = Math.min(1, weight[k] / 0.5);
        let hr = base;
        let hg = base;
        let hb = base;
        if (t > 0.03) {
          const [cr, cg, cb] = heatColor(t);
          const alpha = 0.25 + 0.65 * t;
          hr = base + (cr - base) * alpha;
          hg = base + (cg - base) * alpha;
          hb = base + (cb - base) * alpha;
        }
        const c = cls[k];
        if (c === DIFF) {
          r = 225;
          g = 29;
          b = 72;
          hr = 200;
          hg = 0;
          hb = 60;
        } else if (c === SIZE) {
          r = 192;
          g = 38;
          b = 211;
        } else if (c === ANTIALIAS || c === SHIFT) {
          r = 14;
          g = 165;
          b = 233;
          hr = hr + (14 - hr) * 0.55;
          hg = hg + (165 - hg) * 0.55;
          hb = hb + (233 - hb) * 0.55;
        } else if (c === IGNORED && (x + y) % 8 < 4) {
          r = 203;
          g = 213;
          b = 225;
          hr = r;
          hg = g;
          hb = b;
        }
        mk[i] = r;
        mk[i + 1] = g;
        mk[i + 2] = b;
        ht[i] = hr;
        ht[i + 1] = hg;
        ht[i + 2] = hb;
      }
    }
    invertedCanvas.getContext("2d").putImageData(inverted, 0, 0);
    differenceCanvas.getContext("2d").putImageData(difference, 0, 0);
    marksCanvas.getContext("2d").putImageData(marks, 0, 0);
    heatCanvas.getContext("2d").putImageData(heat, 0, 0);
  }

  /** Скользящее среднее по строкам и столбцам; два прохода дают почти гауссиану. */
  function boxBlur(src, r) {
    const tmp = new Float32Array(src.length);
    const norm = 1 / (2 * r + 1);
    for (let y = 0; y < H; y++) {
      const row = y * W;
      let acc = 0;
      for (let x = -r; x <= r; x++) acc += src[row + clamp(x, 0, W - 1)];
      for (let x = 0; x < W; x++) {
        tmp[row + x] = acc * norm;
        acc += src[row + Math.min(x + r + 1, W - 1)] - src[row + Math.max(x - r, 0)];
      }
    }
    for (let x = 0; x < W; x++) {
      let acc = 0;
      for (let y = -r; y <= r; y++) acc += tmp[clamp(y, 0, H - 1) * W + x];
      for (let y = 0; y < H; y++) {
        src[y * W + x] = acc * norm;
        acc += tmp[Math.min(y + r + 1, H - 1) * W + x] - tmp[Math.max(y - r, 0) * W + x];
      }
    }
  }

  function drawRegionBoxes(ctx, list) {
    const lineWidth = Math.max(2, Math.round(2 * density));
    const fontSize = Math.max(12, Math.round(12 * density));
    ctx.font = `600 ${fontSize}px "Segoe UI", system-ui, sans-serif`;
    ctx.textBaseline = "top";
    for (const region of list) {
      const color = region.real ? "#E11D48" : "#64748B";
      ctx.lineWidth = lineWidth;
      ctx.strokeStyle = color;
      ctx.setLineDash(region.real ? [] : [6 * density, 4 * density]);
      ctx.strokeRect(
        region.x - lineWidth,
        region.y - lineWidth,
        region.w + lineWidth * 2,
        region.h + lineWidth * 2,
      );
      ctx.setLineDash([]);
      const text = region.id;
      const tw = ctx.measureText(text).width + 8 * density;
      const th = fontSize + 4 * density;
      const tx = Math.max(0, region.x - lineWidth);
      const ty =
        region.y - lineWidth - th >= 0
          ? region.y - lineWidth - th
          : region.y + region.h + lineWidth;
      ctx.fillStyle = color;
      ctx.fillRect(tx, ty, tw, th);
      ctx.fillStyle = "#FFFFFF";
      ctx.fillText(text, tx + 4 * density, ty + 2 * density);
    }
  }

  function renderOverview() {
    const panelWidth = Math.min(W, 520);
    let zoom = panelWidth / W;
    if (H * zoom > 1800) zoom = 1800 / H;
    const pw = Math.max(1, Math.round(W * zoom));
    const ph = Math.max(1, Math.round(H * zoom));
    const gap = 12;
    const bar = 24;
    const panels = [
      [refCanvas, labels.ref],
      [curCanvas, labels.cur],
      [invertedCanvas, labels.inverted],
      [heatCanvas, labels.heatmap],
    ];
    const canvas = newCanvas(gap + panels.length * (pw + gap), bar + ph + gap * 2);
    const ctx = canvas.getContext("2d");
    ctx.fillStyle = "#FFFFFF";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.font = '600 13px "Segoe UI", system-ui, sans-serif';
    ctx.textBaseline = "top";
    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = "high";
    panels.forEach(([source, label], index) => {
      const px = gap + index * (pw + gap);
      ctx.fillStyle = "#1F2937";
      ctx.fillText(label, px, gap, pw);
      ctx.drawImage(source, 0, 0, W, H, px, gap + bar, pw, ph);
      ctx.strokeStyle = "#D1D5DB";
      ctx.lineWidth = 1;
      ctx.strokeRect(px - 0.5, gap + bar - 0.5, pw + 1, ph + 1);
    });
    return canvas;
  }

  function renderCrop(region) {
    const context = Math.round(16 * density);
    const x0 = Math.max(0, region.x - context);
    const y0 = Math.max(0, region.y - context);
    const x1 = Math.min(W, region.x + region.w + context);
    const y1 = Math.min(H, region.y + region.h + context);
    const cw = x1 - x0;
    const ch = y1 - y0;
    const fitZoom = 560 / Math.max(cw, ch);
    const zoom = fitZoom >= 1 ? Math.min(4, Math.floor(fitZoom)) : fitZoom;
    const pw = Math.max(1, Math.round(cw * zoom));
    const ph = Math.max(1, Math.round(ch * zoom));
    const gap = 10;
    const header = 34;
    const bar = 22;
    const canvas = newCanvas(Math.max(gap * 3 + pw * 2, 420), header + (bar + ph + gap) * 2 + gap);
    const ctx = canvas.getContext("2d");
    ctx.fillStyle = "#FFFFFF";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.textBaseline = "top";
    ctx.fillStyle = "#111827";
    ctx.font = '700 15px "Segoe UI", system-ui, sans-serif';
    const title = `${region.id} · ${kindLabels[region.kind] ?? region.kind} · ${region.css.x}, ${region.css.y} · ${region.css.w}×${region.css.h} CSS px`;
    ctx.fillText(title, gap, 10, canvas.width - gap * 2);
    ctx.font = '600 12px "Segoe UI", system-ui, sans-serif';
    const panels = [
      [refCanvas, labels.ref],
      [curCanvas, labels.cur],
      [invertedCanvas, labels.inverted],
      [marksCanvas, labels.marks],
    ];
    panels.forEach(([source, label], index) => {
      const px = gap + (index % 2) * (pw + gap);
      const py = header + Math.floor(index / 2) * (bar + ph + gap);
      ctx.fillStyle = "#374151";
      ctx.fillText(label, px, py + 4, pw);
      ctx.imageSmoothingEnabled = zoom < 1;
      ctx.drawImage(source, x0, y0, cw, ch, px, py + bar, pw, ph);
      ctx.strokeStyle = "#D1D5DB";
      ctx.lineWidth = 1;
      ctx.setLineDash([]);
      ctx.strokeRect(px - 0.5, py + bar - 0.5, pw + 1, ph + 1);
      ctx.strokeStyle = region.real ? "rgba(225, 29, 72, 0.85)" : "rgba(100, 116, 139, 0.85)";
      ctx.setLineDash([4, 3]);
      ctx.strokeRect(
        px + (region.x - x0) * zoom - 1.5,
        py + bar + (region.y - y0) * zoom - 1.5,
        region.w * zoom + 3,
        region.h * zoom + 3,
      );
      ctx.setLineDash([]);
    });
    return canvas;
  }

  async function upload(name, canvas) {
    const blob = await new Promise((resolve) => canvas.toBlob(resolve, "image/png"));
    const response = await fetch(`${outBase}${name}`, { method: "POST", body: blob });
    if (!response.ok) throw new Error(`не удалось сохранить ${name}: ${response.status}`);
  }
}
