/**
 * Функции для page.evaluate в снимаемой странице: геометрия видимых элементов,
 * их описание для отчёта, прямоугольники масок, цветовые токены темы
 * и веб-шрифты. Каждая функция самодостаточна — Playwright сериализует её
 * целиком, внешние переменные недоступны.
 */

/**
 * Видимые элементы в CSS px относительно начала снимка (страницы или элемента
 * `selector`). Каждому ставится `data-vp-el` — по нему потом находится
 * описание и шрифт. Вызывать после снимка: атрибуты не должны менять вёрстку.
 */
export function collectElementsInPage({ selector, limit }) {
  const scrollX = window.scrollX;
  const scrollY = window.scrollY;
  let origin = { x: 0, y: 0 };
  if (selector) {
    const target = document.querySelector(selector);
    if (target) {
      const rect = target.getBoundingClientRect();
      origin = { x: rect.left + scrollX, y: rect.top + scrollY };
    }
  }
  const elements = [];
  for (const element of document.body.querySelectorAll("*")) {
    if (elements.length >= limit) break;
    if (element.ownerSVGElement) continue;
    const rect = element.getBoundingClientRect();
    if (rect.width < 1 || rect.height < 1) continue;
    const style = getComputedStyle(element);
    if (style.visibility === "hidden" || style.opacity === "0") continue;
    const index = elements.length;
    element.setAttribute("data-vp-el", String(index));
    const hasText = [...element.childNodes].some(
      (node) => node.nodeType === Node.TEXT_NODE && node.textContent.trim() !== "",
    );
    elements.push({
      index,
      x: rect.left + scrollX - origin.x,
      y: rect.top + scrollY - origin.y,
      w: rect.width,
      h: rect.height,
      font: hasText ? style.fontFamily : null,
    });
  }
  return { origin, elements };
}

/** Описание элементов по `data-vp-el`: селектор, путь, текст, ключевые вычисленные стили. */
export function describeElementsInPage(indices) {
  const short = (value, max) => {
    const text = (value ?? "").replace(/\s+/g, " ").trim();
    return text.length > max ? `${text.slice(0, max - 1)}…` : text;
  };
  const label = (element) => {
    const classes = (element.getAttribute("class") ?? "")
      .trim()
      .split(/\s+/)
      // утилитарные классы вида `[font-family:var(--…)]` ничего не говорят о месте в коде
      .filter((name) => /^[A-Za-z_][\w-]*$/.test(name))
      .slice(0, 2)
      .map((name) => `.${name}`)
      .join("");
    return `${element.tagName.toLowerCase()}${element.id ? `#${element.id}` : ""}${classes}`;
  };
  return indices.map((index) => {
    const element = document.querySelector(`[data-vp-el="${index}"]`);
    if (!element) return null;
    const style = getComputedStyle(element);
    const rect = element.getBoundingClientRect();
    const path = [];
    for (
      let node = element.parentElement;
      node && node !== document.body && path.length < 3;
      node = node.parentElement
    ) {
      path.unshift(label(node));
    }
    return {
      index,
      selector: label(element),
      path: path.join(" > "),
      role: element.getAttribute("role"),
      name: element.getAttribute("aria-label"),
      testId: element.getAttribute("data-testid"),
      text: short(element.innerText ?? element.textContent, 60),
      size: `${Math.round(rect.width * 10) / 10}×${Math.round(rect.height * 10) / 10}`,
      style: {
        color: style.color,
        background: style.backgroundColor,
        font: `${style.fontWeight} ${style.fontSize}/${style.lineHeight} ${style.fontFamily}`,
        letterSpacing: style.letterSpacing,
        padding: style.padding,
        margin: style.margin,
        border: `${style.borderTopWidth} ${style.borderTopStyle} ${style.borderTopColor}`,
        radius: style.borderRadius,
        gap: style.gap,
        shadow: style.boxShadow,
      },
    };
  });
}

/** Прямоугольники элементов-масок в CSS px относительно начала снимка. */
export function maskRectsInPage({ selectors, selector }) {
  const scrollX = window.scrollX;
  const scrollY = window.scrollY;
  let origin = { x: 0, y: 0 };
  if (selector) {
    const target = document.querySelector(selector);
    if (target) {
      const rect = target.getBoundingClientRect();
      origin = { x: rect.left + scrollX, y: rect.top + scrollY };
    }
  }
  const rects = [];
  for (const mask of selectors) {
    for (const element of document.querySelectorAll(mask)) {
      const rect = element.getBoundingClientRect();
      if (rect.width < 1 || rect.height < 1) continue;
      rects.push({
        x: rect.left + scrollX - origin.x,
        y: rect.top + scrollY - origin.y,
        width: rect.width,
        height: rect.height,
      });
    }
  }
  return rects;
}

/**
 * Цветовые токены темы (пользовательские свойства с префиксом `prefix`)
 * в итоговых значениях — с учётом темы, подключённой поверх кита, — и
 * объявленные веб-шрифты со статусом загрузки.
 */
export async function collectThemeInPage(prefix) {
  const names = new Set();
  const visit = (rules) => {
    for (const rule of rules) {
      if (rule.style) {
        for (let i = 0; i < rule.style.length; i++) {
          if (rule.style[i].startsWith(prefix)) names.add(rule.style[i]);
        }
      }
      if (rule.cssRules) visit(rule.cssRules);
    }
  };
  for (const sheet of document.styleSheets) {
    try {
      visit(sheet.cssRules);
    } catch {
      // таблица стилей с чужого origin недоступна для чтения
    }
  }
  const probe = document.createElement("span");
  document.body.append(probe);
  const bodyStyle = getComputedStyle(document.body);
  const tokens = [];
  for (const name of names) {
    const value = bodyStyle.getPropertyValue(name).trim();
    if (!value) continue;
    probe.style.color = "";
    probe.style.color = value;
    if (!probe.style.color) continue;
    const match =
      /^rgba?\((\d+(?:\.\d+)?)[,\s]+(\d+(?:\.\d+)?)[,\s]+(\d+(?:\.\d+)?)(?:[,\s/]+([\d.]+))?\)$/.exec(
        getComputedStyle(probe).color,
      );
    if (!match || (match[4] !== undefined && Number(match[4]) < 1)) continue;
    tokens.push({ name, r: Number(match[1]), g: Number(match[2]), b: Number(match[3]) });
  }
  probe.remove();
  await document.fonts.ready;
  const faces = [...document.fonts].map((face) => ({
    family: face.family.replace(/^["']|["']$/g, ""),
    weight: face.weight,
    style: face.style,
    status: face.status,
  }));
  return { tokens, faces };
}
