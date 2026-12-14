import { expect, test } from '@playwright/test';

// Доступность стенда. Падение здесь → verdict "blocked" (см. verdict.mjs),
// сценарии не запускаются, оркестратор идёт к пользователю.
test('стенд отвечает и отдаёт приложение', async ({ page, request }) => {
  test.info().annotations.push({ type: 'preflight', description: 'STAND_URL reachable' });

  const probe = await request.get('/', { failOnStatusCode: false, timeout: 20_000 });
  expect(probe.status(), `HTTP ${probe.status()} от ${process.env.STAND_URL}`).toBeLessThan(500);

  await page.goto('/', { waitUntil: 'domcontentloaded' });
  await expect(page.locator('body')).not.toBeEmpty();
  await expect(page).not.toHaveTitle(/error|ошибка|502|503/i);
});

test('учётные данные стенда заданы', async () => {
  test.info().annotations.push({ type: 'preflight', description: 'STAND_USER/STAND_PASSWORD present' });
  // Значения не выводятся — только факт наличия.
  expect(Boolean(process.env.STAND_USER), 'STAND_USER пуст').toBe(true);
  expect(Boolean(process.env.STAND_PASSWORD), 'STAND_PASSWORD пуст').toBe(true);
});
