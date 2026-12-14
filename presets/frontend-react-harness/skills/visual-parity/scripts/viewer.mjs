/**
 * viewer.html — интерактивное сравнение для человека: инверсия, шторка,
 * прозрачность, разница, тепловая карта и «рядом», рамки областей и их список.
 * Картинки берутся из того же каталога, данные встраиваются в страницу.
 */
export function renderViewer(data) {
  const json = JSON.stringify(data).replaceAll("<", "\\u003c");
  return `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>${escapeHtml(data.title)} — визуальная сверка</title>
<style>
  :root { color-scheme: light; font: 13px/1.45 "Segoe UI", system-ui, sans-serif; color: #1f2937; }
  body { margin: 0; background: #f3f4f6; }
  header { position: sticky; top: 0; z-index: 5; display: flex; flex-wrap: wrap; gap: 8px 16px; align-items: center;
    padding: 8px 16px; background: #fff; border-bottom: 1px solid #d1d5db; }
  header h1 { margin: 0 auto 0 0; font-size: 14px; }
  .modes { display: flex; }
  .modes button { font: inherit; padding: 4px 10px; border: 1px solid #cbd5e1; background: #fff; cursor: pointer; margin-left: -1px; }
  .modes button[aria-pressed="true"] { background: #1f2937; border-color: #1f2937; color: #fff; }
  label { display: inline-flex; gap: 6px; align-items: center; }
  .legend { flex-basis: 100%; color: #4b5563; }
  main { display: grid; grid-template-columns: 320px 1fr; }
  aside { position: sticky; top: 84px; align-self: start; max-height: calc(100vh - 84px); overflow: auto; background: #fff;
    border-right: 1px solid #d1d5db; }
  aside p { margin: 0; padding: 10px 12px; color: #4b5563; border-bottom: 1px solid #e5e7eb; }
  aside button { display: block; width: 100%; padding: 8px 12px; border: 0; border-bottom: 1px solid #f1f5f9; background: none;
    font: inherit; text-align: left; cursor: pointer; }
  aside button:hover, aside button:focus-visible { background: #eef2ff; }
  aside b { display: inline-block; min-width: 34px; }
  aside small { display: block; color: #6b7280; }
  .real b { color: #be123c; } .noise b { color: #64748b; }
  #wrap { padding: 16px; overflow: auto; }
  .stage { position: relative; isolation: isolate; background: repeating-conic-gradient(#e5e7eb 0 25%, #fff 0 50%) 0 0 / 16px 16px;
    box-shadow: 0 0 0 1px #d1d5db; }
  .stage img { position: absolute; inset: 0; width: 100%; height: 100%; }
  [data-pixelated="1"] .stage img { image-rendering: pixelated; }
  .box { position: absolute; border: 2px solid #e11d48; pointer-events: auto; }
  .box.noise { border: 1px dashed #64748b; }
  .box span { position: absolute; left: -2px; top: -18px; padding: 0 4px; background: #e11d48; color: #fff; font-size: 11px; line-height: 16px; }
  .box.noise span { background: #64748b; }
  .box.flash { outline: 6px solid rgb(225 29 72 / 0.35); }
  .handle { position: absolute; top: 0; bottom: 0; width: 2px; margin-left: -1px; background: #e11d48; pointer-events: none; }
  .side { display: flex; gap: 16px; align-items: flex-start; }
  figure { margin: 0; } figcaption { font-weight: 600; margin-bottom: 4px; }
</style>
</head>
<body>
<header>
  <h1 id="title"></h1>
  <div class="modes" role="group" aria-label="Режим"></div>
  <label>Непрозрачность <input id="opacity" type="range" min="0" max="100" value="50"></label>
  <label>Масштаб <select id="zoom">
    <option value="fit">по ширине</option><option value="0.5">50 %</option><option value="1">100 %</option>
    <option value="2">200 %</option><option value="4">400 %</option></select></label>
  <label><input id="boxes" type="checkbox" checked> Области</label>
  <div class="legend" id="legend"></div>
</header>
<main>
  <aside id="list"></aside>
  <div id="wrap"></div>
</main>
<script>
const DATA = ${json};
const MODES = [
  ["invert", "Инверсия", "Текущий снимок инвертирован и наложен на эталон с непрозрачностью 50 %: серое — совпадает; тёмное — тёмное содержимое есть только в эталоне, белое — только в текущем."],
  ["swipe", "Шторка", "Слева от линии — эталон, справа — текущий снимок. Ведите мышью по картинке."],
  ["onion", "Прозрачность", "Текущий снимок поверх эталона; непрозрачность — ползунком."],
  ["difference", "Разница", "Режим наложения difference: чёрное — совпадает, любое свечение — отличие."],
  ["heatmap", "Тепловая карта", "Жёлтое → малиновое — плотность реальных отличий, голубое — сглаживание и сдвиг до " + DATA.shift + " px, красные рамки — области, серые пунктирные — вероятный рендеринг."],
  ["side", "Рядом", "Эталон и текущий снимок рядом."],
];
const state = { mode: "invert", zoom: "fit", boxes: true, opacity: 50, split: 50 };
const byId = (id) => document.getElementById(id);

function el(tag, props, children) {
  const node = Object.assign(document.createElement(tag), props || {});
  for (const child of children || []) node.append(child);
  return node;
}

function image(src, style) {
  const node = el("img", { src, alt: "" });
  Object.assign(node.style, style || {});
  return node;
}

function zoomFactor() {
  if (state.zoom !== "fit") return Number(state.zoom);
  const available = byId("wrap").clientWidth - 32;
  const width = state.mode === "side" ? DATA.width * 2 + 16 : DATA.width;
  return Math.min(1, available / width);
}

function stage(layers, zoom) {
  const node = el("div", { className: "stage" }, layers);
  node.style.width = DATA.width * zoom + "px";
  node.style.height = DATA.height * zoom + "px";
  if (!state.boxes) return node;
  for (const region of DATA.regions) {
    const box = el("div", { className: region.real ? "box" : "box noise", title: region.label + ". " + region.hint });
    box.dataset.id = region.id;
    Object.assign(box.style, {
      left: region.x * zoom - 2 + "px", top: region.y * zoom - 2 + "px",
      width: region.w * zoom + 4 + "px", height: region.h * zoom + 4 + "px",
    });
    box.append(el("span", { textContent: region.id }));
    node.append(box);
  }
  return node;
}

function render() {
  const wrap = byId("wrap");
  wrap.textContent = "";
  const zoom = zoomFactor();
  document.body.dataset.pixelated = zoom > 1 ? "1" : "0";
  const files = DATA.files;
  const opacity = state.opacity / 100;
  if (state.mode === "invert") {
    wrap.append(stage([image(files.reference), image(files.current, { filter: "invert(1)", opacity })], zoom));
  } else if (state.mode === "onion") {
    wrap.append(stage([image(files.reference), image(files.current, { opacity })], zoom));
  } else if (state.mode === "difference") {
    wrap.append(stage([image(files.reference), image(files.current, { mixBlendMode: "difference" })], zoom));
  } else if (state.mode === "heatmap") {
    wrap.append(stage([image(files.heatmap)], zoom));
  } else if (state.mode === "swipe") {
    const top = image(files.current, { clipPath: "inset(0 0 0 " + state.split + "%)" });
    const handle = el("div", { className: "handle" });
    handle.style.left = state.split + "%";
    const node = stage([image(files.reference), top, handle], zoom);
    node.addEventListener("pointermove", (event) => {
      const rect = node.getBoundingClientRect();
      state.split = Math.max(0, Math.min(100, ((event.clientX - rect.left) / rect.width) * 100));
      top.style.clipPath = "inset(0 0 0 " + state.split + "%)";
      handle.style.left = state.split + "%";
    });
    wrap.append(node);
  } else {
    wrap.append(el("div", { className: "side" }, [
      el("figure", {}, [el("figcaption", { textContent: "Эталон" }), stage([image(files.reference)], zoom)]),
      el("figure", {}, [el("figcaption", { textContent: "Сейчас" }), stage([image(files.current)], zoom)]),
    ]));
  }
  byId("opacity").disabled = !(state.mode === "invert" || state.mode === "onion");
  byId("legend").textContent = MODES.find(([id]) => id === state.mode)[2];
  for (const button of document.querySelectorAll("[data-mode]")) {
    button.setAttribute("aria-pressed", String(button.dataset.mode === state.mode));
  }
}

function focusRegion(id) {
  const box = document.querySelector('.box[data-id="' + id + '"]');
  if (!box) return;
  box.scrollIntoView({ block: "center", inline: "center", behavior: "smooth" });
  box.classList.add("flash");
  setTimeout(() => box.classList.remove("flash"), 1200);
}

byId("title").textContent = DATA.title;
const modes = document.querySelector(".modes");
MODES.forEach(([id, label], index) => {
  const button = el("button", { type: "button", textContent: label, title: "Клавиша " + (index + 1) });
  button.dataset.mode = id;
  button.addEventListener("click", () => { state.mode = id; render(); });
  modes.append(button);
});
const list = byId("list");
list.append(el("p", { textContent: DATA.summary }));
for (const region of DATA.regions) {
  const button = el("button", { type: "button", className: region.real ? "real" : "noise" }, [
    el("b", { textContent: region.id }), region.label + " · " + region.where,
    el("small", { textContent: region.hint }),
  ]);
  button.addEventListener("click", () => focusRegion(region.id));
  list.append(button);
}
byId("opacity").addEventListener("input", (event) => { state.opacity = Number(event.target.value); render(); });
byId("zoom").addEventListener("change", (event) => { state.zoom = event.target.value; render(); });
byId("boxes").addEventListener("change", (event) => { state.boxes = event.target.checked; render(); });
document.addEventListener("keydown", (event) => {
  const index = Number(event.key) - 1;
  if (event.target instanceof HTMLInputElement || !(index >= 0 && index < MODES.length)) return;
  state.mode = MODES[index][0];
  render();
});
window.addEventListener("resize", () => { if (state.zoom === "fit") render(); });
render();
</script>
</body>
</html>
`;
}

function escapeHtml(text) {
  return String(text)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}
