import { defineConfig, devices } from '@playwright/test';

// Конфиг прогона на удалённом стенде. Копируется в artifacts/stand-tester/<KEY>/
// скриптом stand-tester.sh; в контейнере исполняется как есть.
// STAND_URL / STAND_USER / STAND_PASSWORD приходят из env-файла контейнера.

const baseURL = process.env.STAND_URL;
if (!baseURL) {
  throw new Error('STAND_URL is not set: fill STAND_URL in tools/.env');
}

export default defineConfig({
  testDir: '.',
  testMatch: ['preflight.spec.ts', 'scenarios/**/*.spec.ts'],
  outputDir: 'test-results',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: [
    ['line'],
    ['json', { outputFile: 'results.json' }],
    ['html', { outputFolder: 'html-report', open: 'never' }],
  ],
  use: {
    ...devices['Desktop Chrome'],
    baseURL,
    viewport: { width: 1366, height: 768 },
    locale: 'ru-RU',
    ignoreHTTPSErrors: process.env.STAND_IGNORE_TLS === '1',
    video: 'retain-on-failure',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    // preflight идёт первым: недоступный стенд = blocked, сценарии не запускаются.
    { name: 'preflight', testMatch: 'preflight.spec.ts' },
    { name: 'scenarios', testMatch: 'scenarios/**/*.spec.ts', dependencies: ['preflight'] },
  ],
});
