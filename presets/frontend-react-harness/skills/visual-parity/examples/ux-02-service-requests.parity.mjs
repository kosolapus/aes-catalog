/**
 * Пример описания навыка visual-parity: экран «Заявки сервисного обслуживания»
 * UX-02. Запуск (dev-сервер UX-02 на :4102):
 *
 *   node skills/visual-parity/scripts/visual-parity.mjs run skills/visual-parity/examples/ux-02-service-requests.parity.mjs
 *
 * Макета Figma для этого экрана в репозитории нет, поэтому эталон здесь —
 * та же страница, в которую `setup` вносит «правки дизайнера», не сдвигающие
 * вёрстку: крупнее заголовок, синяя кнопка, красные заголовки колонок,
 * сдвинутый поиск, жирное название клиента, бейдж, которого нет в реализации,
 * и скрытая строка итога. Сверка должна найти каждую правку и назвать её вид,
 * а сверка `renderer` — не найти ничего, кроме шума растеризации.
 * С настоящим макетом `ref` — путь к PNG-экспорту: `ref: "refs/list@2x.png", scale: 2`.
 */
import { serviceRequestPaths } from "../../../apps/ux-02-workforce-portal/src/entities/service-request/contract.ts";
import { manageServiceRequestsMessages as m } from "../../../apps/ux-02-workforce-portal/src/features/manage-service-requests/model/messages.ts";

const API_BASE = "/bff";
const ROWS = "tbody tr";

const isList = (url) => url.pathname === API_BASE + serviceRequestPaths.list;
const request = (id, number, subject) => ({
  id,
  number,
  tenantName: "Балтика",
  siteName: "Площадка Север",
  subject,
  status: "new",
  updatedAt: "2026-09-11T07:00:00.000Z",
  assigneeName: null,
});
const twoRequests = {
  items: [
    request("vp-1", "VP-0001", "Замена фильтров вентиляции"),
    request("vp-2", "VP-0002", "Поверка манометров"),
  ],
  total: 2,
  page: 0,
  size: 20,
};

/** Состояние, которого нет в моке dev-сервера: ровно две новые заявки. */
async function mockTwoRequests({ page }) {
  await page.route(isList, (route) => route.fulfill({ json: twoRequests }));
}

/** «Макет»: семь правок, которые сверка должна найти. Высота строк не меняется. */
async function designEdits({ page }) {
  await page.getByRole("heading", { level: 1, name: m.title }).evaluate((heading) => {
    heading.style.lineHeight = getComputedStyle(heading).lineHeight;
    heading.style.fontSize = "30px";
  });
  await page
    .getByRole("button", { name: m.takeToWork })
    .first()
    .evaluate((button) => {
      button.style.background = "rgb(37 99 235)";
      button.style.color = "#fff";
    });
  await page.getByRole("searchbox", { name: m.searchLabel }).evaluate((input) => {
    input.style.transform = "translateX(16px)";
  });
  await page.getByRole("columnheader").evaluateAll((cells) => {
    for (const cell of cells) cell.style.color = "rgb(199 60 59)";
  });
  await page
    .getByRole("cell")
    .getByText("Балтика", { exact: true })
    .first()
    .evaluate((name) => {
      name.style.fontWeight = "700";
    });
  await page.getByText(/^Всего заявок/).evaluate((total) => {
    total.style.visibility = "hidden";
  });
  await page.evaluate(() => {
    const badge = document.createElement("div");
    badge.textContent = "Новые: 2";
    Object.assign(badge.style, {
      position: "absolute",
      top: "112px",
      right: "40px",
      padding: "4px 12px",
      borderRadius: "12px",
      background: "rgb(255 226 223)",
      color: "rgb(199 60 59)",
      font: "600 14px/20px Rooftop, sans-serif",
    });
    document.body.append(badge);
  });
}

/** Компонент: фон шапки таблицы — соседний токен кита, разница в 16 уровней яркости. */
async function headerTint({ page }) {
  await page.locator("thead tr, thead th").evaluateAll((cells) => {
    for (const cell of cells) cell.style.background = "rgb(224 232 243)";
  });
}

/** @type {import("../scripts/visual-parity.mjs").ParitySuite} */
export default {
  title: "UX-02 · Заявки сервисного обслуживания",
  baseURL: "http://localhost:4102",
  viewport: { width: 1440, height: 900 },
  checks: [
    {
      id: "design",
      title: "Реестр против «макета» с семью правками",
      ref: { url: "/", waitFor: ROWS, mock: mockTwoRequests, setup: designEdits },
      url: "/",
      waitFor: ROWS,
      mock: mockTwoRequests,
    },
    {
      id: "renderer",
      title: "Эталон отрисован при 2× и уменьшен — только шум растеризации",
      ref: { url: "/", waitFor: ROWS, mock: mockTwoRequests, scale: 2 },
      url: "/",
      waitFor: ROWS,
      mock: mockTwoRequests,
      fit: "width",
    },
    {
      id: "table",
      title: "Таблица как компонент: фон шапки",
      ref: { url: "/", selector: "table", waitFor: ROWS, mock: mockTwoRequests, setup: headerTint },
      url: "/",
      selector: "table",
      waitFor: ROWS,
      mock: mockTwoRequests,
    },
  ],
};
