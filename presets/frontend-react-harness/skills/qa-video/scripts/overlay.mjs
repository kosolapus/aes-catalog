/**
 * Оверлей QA-видео: панель текущего кейса и шага, карточки кейсов, штамп
 * результата, отметки проверок, подсветка элемента, панель API и курсор.
 *
 * Функция исполняется в браузере — через `addInitScript` на каждом документе
 * и через `evaluate` там, где навигации нет (`setContent`), — поэтому
 * самодостаточна: всё, что ей нужно, объявлено внутри неё.
 *
 * Корень теней закрытый: локаторы Playwright пронизывают только открытые
 * shadow root, так что текст оверлея не находится `getByText` / `getByRole`
 * и не смешивается с текстом приложения. `pointer-events: none` пропускает
 * клики к странице.
 */
export function installOverlay() {
  if (window.__qaOverlay) {
    window.__qaOverlay.attach();
    return;
  }

  const css = `
    :host { all: initial; }
    [hidden] { display: none !important; }
    .stage {
      position: fixed; inset: 0; color: #f8fafc; font-size: 14px; line-height: 1.35;
      font-family: "Segoe UI", system-ui, -apple-system, "Helvetica Neue", Arial, sans-serif;
    }
    .bar {
      position: absolute; left: 12px; right: 12px; bottom: 12px; overflow: hidden;
      padding: 11px 16px 10px; border-radius: 12px; background: rgba(15, 23, 42, 0.9);
      border: 1px solid rgba(148, 163, 184, 0.28); box-shadow: 0 8px 24px rgba(2, 6, 23, 0.45);
    }
    .dock-top .bar { bottom: auto; top: 12px; }
    .bar-progress { position: absolute; left: 0; right: 0; top: 0; height: 3px; background: rgba(148, 163, 184, 0.2); }
    .bar-progress-fill { height: 100%; width: 0; background: #38bdf8; transition: width 0.4s ease; }
    .row { display: flex; align-items: baseline; gap: 10px; min-width: 0; }
    .badge {
      flex: none; padding: 2px 8px; border-radius: 6px; background: #38bdf8; color: #0f172a;
      font-size: 13px; font-weight: 700; letter-spacing: 0.02em;
    }
    .case-title {
      flex: 1 1 auto; min-width: 0; font-size: 16px; font-weight: 600;
      white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
    }
    .meta { flex: none; color: #94a3b8; font-size: 12px; }
    .counters { flex: none; display: flex; gap: 10px; font-size: 13px; font-variant-numeric: tabular-nums; }
    .num { color: #cbd5e1; }
    .ok { color: #4ade80; }
    .bad { color: #f87171; }
    .skip { color: #fbbf24; }
    .step { margin-top: 6px; font-size: 15px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .step::before { content: "▶"; margin-right: 8px; color: #38bdf8; font-size: 12px; }
    .step.check::before { content: "◎"; color: #fbbf24; font-size: 14px; }
    .expected { margin-top: 3px; color: #cbd5e1; font-size: 12.5px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .toasts {
      position: absolute; top: 14px; right: 14px; max-width: 46%;
      display: flex; flex-direction: column; align-items: flex-end; gap: 6px;
    }
    .dock-top .toasts { top: auto; bottom: 14px; }
    .toast {
      display: flex; gap: 8px; align-items: baseline; padding: 7px 12px; border-radius: 10px;
      background: rgba(15, 23, 42, 0.92); border-left: 4px solid #38bdf8; font-size: 14px;
      box-shadow: 0 6px 18px rgba(2, 6, 23, 0.4); animation: toast-in 0.25s ease-out;
      transition: opacity 0.35s, transform 0.35s;
    }
    .toast-icon { color: #38bdf8; font-weight: 700; }
    .toast.pass { border-left-color: #22c55e; }
    .toast.pass .toast-icon { color: #4ade80; }
    .toast.fail { border-left-color: #ef4444; }
    .toast.fail .toast-icon { color: #f87171; }
    .toast.action { border-left-color: #f59e0b; }
    .toast.action .toast-icon { color: #fbbf24; }
    .toast.leaving { opacity: 0; transform: translateX(12px); }
    .card-backdrop {
      position: absolute; inset: 0; display: flex; align-items: center; justify-content: center;
      background: rgba(2, 6, 23, 0.86); backdrop-filter: blur(3px); animation: fade-in 0.3s ease-out;
    }
    .card {
      width: min(900px, calc(100% - 64px)); max-height: calc(100% - 48px); overflow: hidden;
      padding: 28px 34px; border-radius: 16px; background: #0f172a;
      border: 1px solid rgba(148, 163, 184, 0.3); box-shadow: 0 24px 60px rgba(0, 0, 0, 0.5);
    }
    .card.wide { width: min(1180px, calc(100% - 48px)); }
    .card-eyebrow { color: #38bdf8; font-size: 14px; font-weight: 600; letter-spacing: 0.03em; }
    .card-title { margin-top: 8px; font-size: 30px; font-weight: 700; line-height: 1.2; }
    .card-section { margin-top: 16px; }
    .card-label { color: #94a3b8; font-size: 12px; letter-spacing: 0.06em; text-transform: uppercase; }
    .card-text { margin-top: 4px; color: #e2e8f0; font-size: 17px; white-space: pre-line; }
    .card-rows { margin-top: 18px; display: grid; gap: 5px 28px; font-size: 14px; }
    .card-rows.two-cols { grid-template-columns: 1fr 1fr; font-size: 13px; }
    .card-row { display: grid; grid-template-columns: 16px 58px 1fr auto; gap: 8px; align-items: baseline; white-space: nowrap; }
    .card-row-id { color: #94a3b8; font-variant-numeric: tabular-nums; }
    .card-row-text { overflow: hidden; text-overflow: ellipsis; }
    .card-row-note { color: #94a3b8; font-size: 12px; font-variant-numeric: tabular-nums; }
    .card-row.passed .card-row-mark { color: #4ade80; }
    .card-row.failed .card-row-mark, .card-row.failed .card-row-text { color: #f87171; }
    .card-row.skipped .card-row-mark { color: #fbbf24; }
    .card-footer { margin-top: 18px; color: #94a3b8; font-size: 13px; white-space: pre-line; }
    .stamp {
      position: absolute; top: 18px; left: 50%; transform: translateX(-50%);
      max-width: min(920px, calc(100% - 48px)); padding: 12px 22px; border-radius: 14px;
      background: rgba(15, 23, 42, 0.95); border: 2px solid #38bdf8; text-align: center;
      box-shadow: 0 12px 30px rgba(2, 6, 23, 0.5); animation: stamp-in 0.3s ease-out;
    }
    .dock-top .stamp { top: auto; bottom: 18px; }
    .stamp.pass { border-color: #22c55e; }
    .stamp.fail { border-color: #ef4444; }
    .stamp.skip { border-color: #f59e0b; }
    .stamp-title { font-size: 24px; font-weight: 800; letter-spacing: 0.04em; }
    .stamp.pass .stamp-title { color: #4ade80; }
    .stamp.fail .stamp-title { color: #f87171; }
    .stamp.skip .stamp-title { color: #fbbf24; }
    .stamp-note { margin-top: 6px; color: #fde68a; font-size: 14px; }
    .stamp-detail {
      margin: 8px 0 0; max-height: 160px; overflow: hidden; text-align: left; white-space: pre-wrap;
      color: #fecaca; font: 13px/1.4 Consolas, "Cascadia Mono", "SF Mono", monospace;
    }
    .highlight {
      position: absolute; border: 3px solid #f59e0b; border-radius: 8px;
      box-shadow: 0 0 0 4px rgba(245, 158, 11, 0.25), 0 0 18px rgba(245, 158, 11, 0.55);
    }
    .highlight-label {
      position: absolute; left: -3px; bottom: 100%; margin-bottom: 6px; padding: 2px 8px;
      border-radius: 6px; background: #f59e0b; color: #0f172a; font-size: 12px; font-weight: 700; white-space: nowrap;
    }
    .api {
      position: absolute; top: 12px; right: 12px; bottom: 132px; width: min(560px, 48%);
      padding: 14px 16px; border-radius: 12px; overflow: hidden; background: rgba(2, 6, 23, 0.95);
      border: 1px solid rgba(148, 163, 184, 0.3); box-shadow: 0 12px 30px rgba(2, 6, 23, 0.5);
    }
    .dock-top .api { top: 132px; bottom: 12px; }
    .api-head { display: flex; gap: 10px; align-items: baseline; font: 600 14px Consolas, "Cascadia Mono", monospace; }
    .api-method { color: #38bdf8; }
    .api-url { flex: 1; color: #e2e8f0; overflow-wrap: anywhere; }
    .api-status { padding: 1px 8px; border-radius: 6px; background: #334155; }
    .api-status.s2 { background: #166534; }
    .api-status.s4 { background: #92400e; }
    .api-status.s5 { background: #991b1b; }
    .api-label { margin-top: 10px; color: #94a3b8; font-size: 12px; letter-spacing: 0.06em; text-transform: uppercase; }
    .api-body {
      margin: 4px 0 0; max-height: 62%; overflow: hidden; white-space: pre-wrap; color: #e2e8f0;
      font: 12.5px/1.45 Consolas, "Cascadia Mono", "SF Mono", monospace;
    }
    .cursor { position: absolute; left: 0; top: 0; transition: transform 70ms linear; will-change: transform; }
    .ripple {
      position: absolute; width: 34px; height: 34px; margin: -17px 0 0 -17px; border-radius: 50%;
      border: 3px solid #f59e0b; animation: ripple 0.55s ease-out forwards;
    }
    @keyframes toast-in { from { opacity: 0; transform: translateY(-6px); } to { opacity: 1; transform: none; } }
    @keyframes fade-in { from { opacity: 0; } to { opacity: 1; } }
    @keyframes stamp-in { from { opacity: 0; transform: translate(-50%, -8px) scale(0.96); } to { opacity: 1; transform: translateX(-50%); } }
    @keyframes ripple { from { transform: scale(0.3); opacity: 1; } to { transform: scale(1.4); opacity: 0; } }
  `;

  const el = (tag, className, text) => {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  };

  const host = document.createElement("qa-video-overlay");
  host.setAttribute("aria-hidden", "true");
  host.style.cssText =
    "all: initial; display: block; position: fixed; inset: 0; z-index: 2147483647; pointer-events: none;";
  const root = host.attachShadow({ mode: "closed" });

  const style = el("style", null, css);
  const stage = el("div", "stage");

  const bar = el("div", "bar");
  bar.hidden = true;
  const barProgress = el("div", "bar-progress");
  const barProgressFill = el("div", "bar-progress-fill");
  barProgress.append(barProgressFill);
  const badge = el("span", "badge");
  const caseTitle = el("span", "case-title");
  const meta = el("span", "meta");
  const counters = el("span", "counters");
  const rowTop = el("div", "row");
  rowTop.append(badge, caseTitle, meta, counters);
  const stepLine = el("div", "step");
  const expectedLine = el("div", "expected");
  bar.append(barProgress, rowTop, stepLine, expectedLine);

  const toasts = el("div", "toasts");
  const cardBackdrop = el("div", "card-backdrop");
  cardBackdrop.hidden = true;
  const stamp = el("div", "stamp");
  stamp.hidden = true;
  const api = el("div", "api");
  api.hidden = true;
  const highlight = el("div", "highlight");
  highlight.hidden = true;
  const highlightLabel = el("div", "highlight-label");
  highlight.append(highlightLabel);

  const cursor = el("div", "cursor");
  cursor.hidden = true;
  const svgNs = "http://www.w3.org/2000/svg";
  const cursorSvg = document.createElementNS(svgNs, "svg");
  cursorSvg.setAttribute("width", "20");
  cursorSvg.setAttribute("height", "26");
  cursorSvg.setAttribute("viewBox", "0 0 20 26");
  const cursorPath = document.createElementNS(svgNs, "path");
  cursorPath.setAttribute(
    "d",
    "M1.5 1.5 L1.5 20 L6.2 15.6 L9.6 23.8 L13.2 22.3 L9.8 14.3 L16 14.3 Z",
  );
  cursorPath.setAttribute("fill", "#0f172a");
  cursorPath.setAttribute("stroke", "#ffffff");
  cursorPath.setAttribute("stroke-width", "1.6");
  cursorPath.setAttribute("stroke-linejoin", "round");
  cursorSvg.append(cursorPath);
  cursor.append(cursorSvg);

  stage.append(highlight, api, bar, toasts, stamp, cardBackdrop, cursor);
  root.append(style, stage);

  function attach() {
    const parent = document.documentElement;
    if (parent && !host.isConnected) parent.append(host);
  }

  function moveCursor(x, y) {
    cursor.hidden = false;
    cursor.style.transform = `translate(${x}px, ${y}px)`;
  }

  function showCursor(payload) {
    if (payload) moveCursor(payload.x, payload.y);
    else cursor.hidden = true;
  }

  function render(state) {
    if (!state) return;
    stage.classList.toggle("dock-top", state.dock === "top");
    if (state.cursor) moveCursor(state.cursor.x, state.cursor.y);

    const current = state.case;
    bar.hidden = !current;
    if (!current) return;

    badge.textContent = current.id;
    caseTitle.textContent = current.title;
    meta.textContent = [
      current.kind,
      current.priority ? `приоритет: ${current.priority}` : null,
      current.ac?.length ? current.ac.join(", ") : null,
    ]
      .filter(Boolean)
      .join(" · ");

    const progress = state.progress;
    const parts = [
      el("span", "num", `${progress.index} / ${progress.total}`),
      el("span", "ok", `✓ ${progress.passed}`),
      el("span", "bad", `✗ ${progress.failed}`),
    ];
    if (progress.skipped > 0) parts.push(el("span", "skip", `⊘ ${progress.skipped}`));
    counters.replaceChildren(...parts);
    const done = Math.max(progress.index - 1, 0);
    barProgressFill.style.width = `${(done / Math.max(progress.total, 1)) * 100}%`;

    const step = state.step;
    stepLine.classList.toggle("check", step?.kind === "check");
    stepLine.textContent = step
      ? `${step.kind === "check" ? "Проверка" : "Шаг"} ${step.n}. ${step.title}`
      : "Подготовка";
    expectedLine.hidden = !current.expected;
    expectedLine.textContent = current.expected ? `Ожидается: ${current.expected}` : "";
  }

  function toast(payload) {
    const icons = { pass: "✓", fail: "✗", info: "i", action: "⌨" };
    const node = el("div", `toast ${payload.kind}`);
    node.append(
      el("span", "toast-icon", icons[payload.kind] ?? "•"),
      el("span", null, payload.text),
    );
    toasts.append(node);
    while (toasts.children.length > 4) toasts.firstElementChild?.remove();
    const ms = payload.ms ?? 2600;
    setTimeout(() => node.classList.add("leaving"), ms);
    setTimeout(() => node.remove(), ms + 400);
  }

  function card(payload) {
    cardBackdrop.replaceChildren();
    cardBackdrop.hidden = !payload;
    if (!payload) return;
    const panel = el("div", payload.rows?.length > 12 ? "card wide" : "card");
    if (payload.eyebrow) panel.append(el("div", "card-eyebrow", payload.eyebrow));
    panel.append(el("div", "card-title", payload.title));
    for (const section of payload.sections ?? []) {
      if (!section?.text) continue;
      const block = el("div", "card-section");
      block.append(el("div", "card-label", section.label), el("div", "card-text", section.text));
      panel.append(block);
    }
    if (payload.rows?.length) {
      const list = el("div", payload.rows.length > 12 ? "card-rows two-cols" : "card-rows");
      for (const row of payload.rows) {
        const line = el("div", `card-row ${row.status ?? ""}`);
        line.append(
          el("span", "card-row-mark", row.mark ?? ""),
          el("span", "card-row-id", row.id ?? ""),
          el("span", "card-row-text", row.text ?? ""),
          el("span", "card-row-note", row.note ?? ""),
        );
        list.append(line);
      }
      panel.append(list);
    }
    if (payload.footer) panel.append(el("div", "card-footer", payload.footer));
    cardBackdrop.append(panel);
  }

  function showStamp(payload) {
    stamp.replaceChildren();
    stamp.hidden = !payload;
    if (!payload) return;
    stamp.className = `stamp ${payload.tone ?? ""}`;
    stamp.append(el("div", "stamp-title", payload.title));
    if (payload.note) stamp.append(el("div", "stamp-note", payload.note));
    if (payload.detail) stamp.append(el("pre", "stamp-detail", payload.detail));
  }

  let highlightTimer = 0;
  function showHighlight(payload) {
    clearTimeout(highlightTimer);
    highlight.hidden = !payload;
    if (!payload) return;
    const pad = 4;
    const { x, y, width, height } = payload.box;
    highlight.style.left = `${x - pad}px`;
    highlight.style.top = `${y - pad}px`;
    highlight.style.width = `${width + pad * 2}px`;
    highlight.style.height = `${height + pad * 2}px`;
    highlightLabel.hidden = !payload.label;
    highlightLabel.textContent = payload.label ?? "";
    highlightTimer = setTimeout(() => {
      highlight.hidden = true;
    }, payload.ms ?? 1200);
  }

  function showApi(payload) {
    api.replaceChildren();
    api.hidden = !payload;
    if (!payload) return;
    const head = el("div", "api-head");
    head.append(
      el("span", "api-method", payload.method),
      el("span", "api-url", payload.url),
      el("span", `api-status s${String(payload.status).charAt(0)}`, payload.status),
    );
    api.append(head);
    if (payload.request) {
      api.append(el("div", "api-label", "Запрос"), el("pre", "api-body", payload.request));
    }
    api.append(el("div", "api-label", "Ответ"), el("pre", "api-body", payload.response));
  }

  const listenerOptions = { capture: true, passive: true };
  window.addEventListener(
    "mousemove",
    (event) => moveCursor(event.clientX, event.clientY),
    listenerOptions,
  );
  window.addEventListener(
    "mousedown",
    (event) => {
      const ripple = el("div", "ripple");
      ripple.style.left = `${event.clientX}px`;
      ripple.style.top = `${event.clientY}px`;
      stage.append(ripple);
      setTimeout(() => ripple.remove(), 600);
    },
    listenerOptions,
  );

  // Приложение может перерисовать <html> целиком (гидратация документа
  // React Router) и выбросить чужой узел — возвращаем его на место.
  attach();
  document.addEventListener("DOMContentLoaded", attach);
  setInterval(attach, 250);

  window.__qaOverlay = {
    attach,
    render,
    toast,
    card,
    stamp: showStamp,
    highlight: showHighlight,
    api: showApi,
    cursor: showCursor,
  };

  // Новый документ после навигации забирает текущее состояние у раннера.
  // Отказ означает, что страница уже закрывается: рисовать некуда.
  if (typeof window.__qaPullState === "function") {
    window.__qaPullState().then(render, () => undefined);
  }
}
