/**
 * Пример прогона навыка qa-video: экран «Заявки сервисного обслуживания» UX-02.
 * Запуск (dev-сервер UX-02 на :4102):
 *
 *   node skills/qa-video/scripts/qa-video.mjs run skills/qa-video/examples/ux-02-service-requests.mjs
 *
 * Как в e2e, импортируются только словарь feature и contract.ts сущности.
 * Мок dev-сервера хранит состояние до перезапуска (взятые в работу заявки),
 * поэтому кейсы не опираются на исходные статусы фикстур, а мутирующие
 * сценарии идут на подменённых через qa.mockApi ответах.
 */
import { serviceRequestPaths } from "../../../apps/ux-02-workforce-portal/src/entities/service-request/contract.ts";
import { manageServiceRequestsMessages as m } from "../../../apps/ux-02-workforce-portal/src/features/manage-service-requests/model/messages.ts";
import { sharedMessages as shared } from "../../../libs/shared-kit/src/messages.ts";

const API_BASE = "/bff";
const OPERATOR = "Оператор сервисного центра";
const TRACE_LABEL = "Идентификатор обращения";

const isList = (url) => url.pathname === API_BASE + serviceRequestPaths.list;
const isAssignment = (url) =>
  url.pathname.startsWith(`${API_BASE}${serviceRequestPaths.list}/`) &&
  url.pathname.endsWith("/assignments");
const pageOf = (items) => ({ items, total: items.length, page: 0, size: 20 });

const qaRequest = {
  id: "qa-1",
  number: "QA-0001",
  tenantName: "Балтика",
  siteName: "Площадка QA",
  subject: "Тестовая заявка для видеопротокола",
  status: "new",
  updatedAt: "2026-09-11T07:00:00.000Z",
  assigneeName: null,
};

const table = (page) => page.getByRole("table", { name: m.tableCaption });
const dataRows = (page) =>
  table(page)
    .getByRole("row")
    .filter({ has: page.getByRole("cell") });
const searchBox = (page) => page.getByRole("searchbox", { name: m.searchLabel });
const statusFilter = (page) => page.getByRole("combobox", { name: m.statusLabel });

async function chooseStatus(page, qa, label) {
  await qa.click(statusFilter(page), { label: m.statusLabel });
  await qa.click(page.getByRole("option", { name: label }), { label });
}

/** @type {import("../scripts/qa-video.mjs").QaSuite} */
export default {
  title: "UX-02 · Заявки сервисного обслуживания",
  app: "ux-02-workforce-portal",
  baseURL: "http://localhost:4102",
  cases: [
    {
      id: "TC-01",
      title: "Реестр показывает заявки с состоянием, временем изменения и исполнителем",
      kind: "позитивный",
      priority: "высокий",
      preconditions: "Оператор сервисного центра вошёл в UX-02; в канале 4 заявки",
      expected: "Таблица «Заявки» с 7 колонками, 4 строки, «Всего заявок: 4», время — по Москве",
      async run({ page, qa, expect }) {
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.check("Заголовок экрана и таблица «Заявки» на месте", async () => {
          await expect(page.getByRole("heading", { level: 1, name: m.title })).toBeVisible();
          await expect(table(page)).toBeVisible();
        });
        await qa.check(
          "Колонки: номер, тема, клиент, состояние, изменено, исполнитель, действие",
          () =>
            expect(table(page).getByRole("columnheader")).toHaveText([
              m.columnNumber,
              m.columnSubject,
              m.columnTenant,
              m.columnStatus,
              m.columnUpdatedAt,
              m.columnAssignee,
              m.columnAction,
            ]),
        );
        await qa.check("В реестре 4 заявки и счётчик «Всего заявок: 4»", async () => {
          await expect(dataRows(page)).toHaveCount(4);
          await expect(page.getByText(`${m.totalLabel}: 4`)).toBeVisible();
        });
        const closed = dataRows(page).filter({ hasText: "2026-0388" });
        await qa.highlight(closed, "2026-0388");
        await qa.check(
          "Заявка 2026-0388: «Закрыта», 02.03.2026 14:05 МСК (11:05 UTC)",
          async () => {
            await expect(closed).toContainText("Закрыта");
            await expect(closed).toContainText("02.03.2026, 14:05");
          },
        );
        await qa.check("У закрытой заявки нет кнопки «Взять в работу»", () =>
          expect(closed.getByRole("button", { name: m.takeToWork })).toHaveCount(0),
        );
      },
    },
    {
      id: "TC-02",
      title: "Поиск по номеру заявки оставляет одну строку и попадает в адрес",
      kind: "позитивный",
      priority: "высокий",
      expected: "Одна строка 2026-0418, «Всего заявок: 1», в адресе ?q=2026-0418",
      async run({ page, qa, expect }) {
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.step("Ввести в поиск номер «2026-0418»", () =>
          qa.type(searchBox(page), "2026-0418"),
        );
        await qa.check("В таблице одна заявка — 2026-0418", async () => {
          await expect(dataRows(page)).toHaveCount(1);
          await expect(dataRows(page).first()).toContainText("2026-0418");
          await expect(page.getByText(`${m.totalLabel}: 1`)).toBeVisible();
        });
        await qa.check("Строка поиска сохранена в адресе", () =>
          expect(page).toHaveURL(/[?&]q=2026-0418/),
        );
      },
    },
    {
      id: "TC-03",
      title: "Поиск по площадке не зависит от регистра",
      kind: "позитивный",
      priority: "средний",
      expected: "По запросу «тула» строчными найдена заявка площадки «Тула»",
      async run({ page, qa, expect }) {
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.step("Ввести в поиск «тула» строчными", () => qa.type(searchBox(page), "тула"));
        await qa.check("Найдена одна заявка площадки Тула — 2026-0418", async () => {
          await expect(dataRows(page)).toHaveCount(1);
          await expect(dataRows(page).first()).toContainText("Площадка Тула");
        });
      },
    },
    {
      id: "TC-04",
      title: "Поиск без результатов объясняет следующий шаг, отбор сбрасывается",
      kind: "негативный",
      priority: "высокий",
      expected: "«Ничего не найдено», подсказка и «Очистить отбор»; после сброса — все 4 заявки",
      async run({ page, qa, expect }) {
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.step("Ввести несуществующий номер", () =>
          qa.type(searchBox(page), "такой-заявки-нет"),
        );
        await qa.check("Пустое состояние с подсказкой", async () => {
          await expect(page.getByText(m.emptyFilteredTitle)).toBeVisible();
          await expect(page.getByText(m.emptyFilteredHint)).toBeVisible();
        });
        await qa.step("Нажать «Очистить отбор» в пустом состоянии", () =>
          qa.click(table(page).getByRole("button", { name: m.resetFilter })),
        );
        await qa.check("Вернулись все 4 заявки, поле поиска и адрес очищены", async () => {
          await expect(dataRows(page)).toHaveCount(4);
          await expect(searchBox(page)).toHaveValue("");
          await expect(page).not.toHaveURL(/[?&]q=/);
        });
      },
    },
    {
      id: "TC-05",
      title: "Отбор по состоянию «Закрыта» и его сброс",
      kind: "позитивный",
      priority: "высокий",
      expected: "Остаётся только 2026-0388, в адресе ?status=done; после сброса — 4 заявки",
      async run({ page, qa, expect }) {
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.step("Выбрать состояние «Закрыта»", () => chooseStatus(page, qa, "Закрыта"));
        await qa.check("В таблице одна закрытая заявка 2026-0388", async () => {
          await expect(dataRows(page)).toHaveCount(1);
          await expect(dataRows(page).first()).toContainText("2026-0388");
        });
        await qa.check("Отбор сохранён в адресе", () => expect(page).toHaveURL(/[?&]status=done/));
        await qa.step("Нажать «Очистить отбор» рядом с фильтром", () =>
          qa.click(page.getByRole("button", { name: m.resetFilter })),
        );
        await qa.check("Снова 4 заявки, отбора в адресе нет", async () => {
          await expect(dataRows(page)).toHaveCount(4);
          await expect(page).not.toHaveURL(/[?&]status=/);
        });
      },
    },
    {
      id: "TC-06",
      title: "Состояние и поиск работают вместе: пересечение без результатов",
      kind: "граничный",
      priority: "средний",
      expected: "«Закрыта» + «Тула» — пустое состояние «Ничего не найдено»",
      async run({ page, qa, expect }) {
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.step("Выбрать состояние «Закрыта»", () => chooseStatus(page, qa, "Закрыта"));
        await qa.step("Ввести в поиск «Тула»", () => qa.type(searchBox(page), "Тула"));
        await qa.check("Пересечение условий пустое — «Ничего не найдено»", async () => {
          await expect(page.getByText(m.emptyFilteredTitle)).toBeVisible();
          await expect(page).toHaveURL(/status=done/);
          await expect(page).toHaveURL(/q=%D0%A2|q=Тула/);
        });
      },
    },
    {
      id: "TC-07",
      title: "Отбор из адреса восстанавливается при открытии и после перезагрузки",
      kind: "позитивный",
      priority: "средний",
      preconditions: "Ссылка на реестр с параметром ?q=0417",
      expected: "Поле поиска содержит «0417», в таблице одна заявка 2026-0417 — до и после F5",
      async run({ page, qa, expect }) {
        await qa.step("Открыть ссылку /?q=0417", () => page.goto("/?q=0417"));
        const restored = async () => {
          await expect(searchBox(page)).toHaveValue("0417");
          await expect(dataRows(page)).toHaveCount(1);
          await expect(dataRows(page).first()).toContainText("2026-0417");
        };
        await qa.check("Поиск «0417» применён из адреса", restored);
        await qa.step("Перезагрузить страницу", () => page.reload());
        await qa.check("После перезагрузки отбор на месте", restored);
      },
    },
    {
      id: "TC-08",
      title: "Оператор берёт новую заявку в работу",
      kind: "позитивный",
      priority: "высокий",
      preconditions: "Канал отдаёт одну новую заявку QA-0001 без исполнителя (мок)",
      expected: "Состояние — «В работе», исполнитель — оператор, кнопка «Взять в работу» пропала",
      async run({ page, qa, expect }) {
        let taken = false;
        const current = () =>
          taken ? { ...qaRequest, status: "in_progress", assigneeName: OPERATOR } : qaRequest;
        await qa.mockApi(isList, () => ({ json: pageOf([current()]) }), {
          label: "реестр из одной новой заявки QA-0001",
        });
        await qa.mockApi(
          isAssignment,
          (request) => {
            if (request.method() !== "POST") return null;
            taken = true;
            return { json: current() };
          },
          { label: "POST …/assignments → 200" },
        );

        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        const row = dataRows(page).filter({ hasText: "QA-0001" });
        await qa.check("QA-0001 — «Новая», исполнитель не назначен", async () => {
          await expect(row).toContainText("Новая");
          await expect(row).toContainText(m.noAssignee);
        });
        await qa.step("Нажать «Взять в работу»", () =>
          qa.click(row.getByRole("button", { name: m.takeToWork })),
        );
        await qa.check("Состояние «В работе», исполнитель — текущий оператор", async () => {
          await expect(row).toContainText("В работе");
          await expect(row).toContainText(OPERATOR);
        });
        await qa.check("Кнопка «Взять в работу» больше не показывается", () =>
          expect(row.getByRole("button", { name: m.takeToWork })).toHaveCount(0),
        );
      },
    },
    {
      id: "TC-09",
      title: "Заявку закрыли раньше, чем оператор взял её: русский текст отказа 404",
      kind: "негативный",
      priority: "высокий",
      preconditions: "Канал отвечает на назначение 404 Problem Details (мок)",
      expected: "Показаны title и detail сервера; кнопки «Повторить» нет — повтор не поможет",
      async run({ page, qa, expect }) {
        await qa.mockApi(
          isList,
          { json: pageOf([qaRequest]) },
          { label: "реестр с заявкой QA-0001" },
        );
        await qa.mockApi(
          isAssignment,
          {
            problem: {
              type: "https://api.sfera.local/problems/service-request-not-found",
              title: "Заявка не найдена",
              status: 404,
              detail: "Заявка была закрыта или удалена. Обновите список.",
            },
          },
          { label: "POST …/assignments → 404" },
        );
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.step("Нажать «Взять в работу» у QA-0001", () =>
          qa.click(
            dataRows(page)
              .filter({ hasText: "QA-0001" })
              .getByRole("button", { name: m.takeToWork }),
          ),
        );
        await qa.check("Показаны title и detail из Problem Details", async () => {
          await expect(page.getByText("Заявка не найдена")).toBeVisible();
          await expect(
            page.getByText("Заявка была закрыта или удалена. Обновите список."),
          ).toBeVisible();
        });
        await qa.check("Кнопки «Повторить» нет: 404 не лечится повтором", () =>
          expect(page.getByRole("button", { name: shared.retry })).toHaveCount(0),
        );
      },
    },
    {
      id: "TC-10",
      title: "Пока реестр загружается, таблица остаётся на месте в состоянии ожидания",
      kind: "состояние экрана",
      priority: "средний",
      preconditions: "Ответ канала задержан на 3 с (мок)",
      expected: "Таблица с aria-busy и скелетоном, счётчика нет; затем — данные",
      async run({ page, qa, expect }) {
        await qa.mockApi(
          isList,
          { delayMs: 3000, passthrough: true },
          { label: "ответ задержан на 3 с" },
        );
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.check("Таблица в состоянии ожидания, счётчика ещё нет", async () => {
          await expect(page.locator('[aria-busy="true"]')).toBeVisible();
          await expect(page.getByText(`${m.totalLabel}:`)).toHaveCount(0);
        });
        await qa.check("После ответа — данные, ожидание снято", async () => {
          await expect(dataRows(page)).toHaveCount(4, { timeout: 10_000 });
          await expect(page.locator('[aria-busy="true"]')).toHaveCount(0);
        });
      },
    },
    {
      id: "TC-11",
      title: "Пустой реестр без отбора: своё сообщение, без кнопки сброса",
      kind: "состояние экрана",
      priority: "средний",
      preconditions: "Канал возвращает пустую страницу (мок)",
      expected: "«Заявок нет» и «На площадках нет открытых заявок.», кнопки «Очистить отбор» нет",
      async run({ page, qa, expect }) {
        await qa.mockApi(isList, { json: pageOf([]) }, { label: "пустой реестр" });
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.check("Сообщение пустого реестра", async () => {
          await expect(page.getByText(m.emptyTitle, { exact: true })).toBeVisible();
          await expect(page.getByText(m.emptyHint)).toBeVisible();
        });
        await qa.check("Сбрасывать нечего — кнопки «Очистить отбор» нет", () =>
          expect(page.getByRole("button", { name: m.resetFilter })).toHaveCount(0),
        );
      },
    },
    {
      id: "TC-12",
      title: "Канал недоступен (503): текст сервера, идентификатор обращения и повтор",
      kind: "отказ сервера",
      priority: "высокий",
      preconditions: "Канал отвечает 503 Problem Details с traceId (мок), затем восстанавливается",
      expected: "Alert с title, detail и traceId, кнопка «Повторить»; после повтора — данные",
      async run({ page, qa, expect }) {
        let outage = true;
        await qa.mockApi(
          isList,
          () =>
            outage
              ? {
                  problem: {
                    type: "https://api.sfera.local/problems/service-unavailable",
                    title: "Сервис заявок временно недоступен",
                    status: 503,
                    detail: "Идут регламентные работы. Повторите через несколько минут.",
                    traceId: "qa-trace-0503",
                  },
                }
              : null,
          { label: "GET /service-requests → 503" },
        );
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.check("Показаны title, detail и идентификатор обращения", async () => {
          // Клиент повторяет запрос дважды, прежде чем показать отказ.
          await expect(page.getByText("Сервис заявок временно недоступен")).toBeVisible({
            timeout: 10_000,
          });
          await expect(
            page.getByText("Идут регламентные работы. Повторите через несколько минут."),
          ).toBeVisible();
          await expect(page.getByText(`${TRACE_LABEL}: qa-trace-0503`)).toBeVisible();
        });
        await qa.check("Таблицы нет — пустой реестр не выдаётся за данные", () =>
          expect(table(page)).toHaveCount(0),
        );
        await qa.step("Канал восстановлен", () => {
          outage = false;
          return qa.note("Мок снят: канал снова отвечает");
        });
        await qa.step("Нажать «Повторить»", () =>
          qa.click(page.getByRole("button", { name: shared.retry })),
        );
        await qa.check("Реестр загрузился, сообщения об отказе нет", async () => {
          await expect(dataRows(page)).toHaveCount(4);
          await expect(page.getByText("Сервис заявок временно недоступен")).toHaveCount(0);
        });
      },
    },
    {
      id: "TC-13",
      title: "Отказ 500 без Problem Details: русский текст по умолчанию",
      kind: "отказ сервера",
      priority: "средний",
      preconditions: "Канал отвечает 500 с HTML-телом (мок)",
      expected: "«Непредвиденная ошибка…» и «Повторить»; технический текст ответа не показан",
      async run({ page, qa, expect }) {
        await qa.mockApi(
          isList,
          {
            status: 500,
            contentType: "text/html",
            body: "<html><body>Internal Server Error</body></html>",
          },
          { label: "GET /service-requests → 500 text/html" },
        );
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.check("Показан русский текст по умолчанию и «Повторить»", async () => {
          await expect(page.getByText(shared.unexpectedError)).toBeVisible({ timeout: 10_000 });
          await expect(page.getByRole("button", { name: shared.retry })).toBeVisible();
        });
        await qa.check("Технический текст ответа не просочился в интерфейс", () =>
          expect(page.getByText("Internal Server Error")).toHaveCount(0),
        );
      },
    },
    {
      id: "TC-14",
      title: "Ответ 200, нарушающий контракт, не рендерится как данные",
      kind: "негативный",
      priority: "высокий",
      preconditions: "Канал возвращает заявку с неизвестным состоянием «archived» (мок)",
      expected: "Сообщение об ошибке вместо таблицы; «archived» и «undefined» на экране нет",
      async run({ page, qa, expect }) {
        await qa.mockApi(
          isList,
          { json: pageOf([{ ...qaRequest, status: "archived" }]) },
          { label: "200, status: archived — вне контракта" },
        );
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.check("Показано сообщение об ошибке", () =>
          expect(page.getByText(shared.unexpectedError)).toBeVisible({ timeout: 10_000 }),
        );
        await qa.check("Невалидная строка не отрисована", async () => {
          await expect(page.getByText("QA-0001")).toHaveCount(0);
          await expect(page.getByText("archived")).toHaveCount(0);
          await expect(page.getByText("undefined")).toHaveCount(0);
        });
      },
    },
    {
      id: "TC-15",
      title: "Истёкшая сессия (401) уводит на вход канала",
      kind: "безопасность",
      priority: "высокий",
      preconditions: "Канал отвечает 401 на запрос реестра (мок)",
      expected: "Браузер переходит на /oauth2/authorization/sfera",
      async run({ page, qa, expect }) {
        await qa.mockApi(
          isList,
          { problem: { type: "about:blank", title: "Требуется вход", status: 401 } },
          // Без `times: 1`: в dev-режиме первый запрос списка обрывает гидратация,
          // и одноразовый мок уходит на него. Петли нет — dev-сервер отвечает
          // на адрес входа 404, приложение там не поднимается.
          { label: "GET /service-requests → 401" },
        );
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        await qa.check("Адрес — точка входа канала", () =>
          expect(page).toHaveURL(/\/oauth2\/authorization\/sfera$/),
        );
      },
    },
    {
      id: "TC-16",
      title: "Первая клавиша Tab ведёт на ссылку «Перейти к содержимому»",
      kind: "доступность",
      priority: "низкий",
      expected: "Ссылка получает фокус, Enter переводит к #main",
      async run({ page, qa, expect }) {
        await qa.step("Открыть реестр заявок", () => page.goto("/"));
        // Гидратация пересобирает документ и сбрасывает фокус: клавиатура —
        // только после того, как экран готов.
        await qa.check("Экран загружен", () => expect(table(page)).toBeVisible());
        await qa.step("Нажать Tab", () => qa.press("Tab"));
        const skipLink = page.getByRole("link", { name: "Перейти к содержимому" });
        await qa.check("Фокус на ссылке «Перейти к содержимому»", () =>
          expect(skipLink).toBeFocused(),
        );
        await qa.highlight(skipLink, "фокус");
        await qa.step("Нажать Enter", () => qa.press("Enter"));
        await qa.check("Переход к основному содержимому", () => expect(page).toHaveURL(/#main$/));
      },
    },
    {
      id: "TC-17",
      title: "Реестр на мобильной ширине (Spatial Mobile)",
      kind: "адаптивность",
      priority: "средний",
      expected: "Раскладка на токенах Spatial Mobile, горизонтальной прокрутки страницы нет",
      skip: "размер видео задаётся на весь прогон — нужен отдельный прогон с viewport 390×844",
    },
  ],
};
