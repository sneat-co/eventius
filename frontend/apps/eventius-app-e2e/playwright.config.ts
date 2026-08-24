import { defineConfig, devices } from '@playwright/test';
import { nxE2EPreset } from '@nx/playwright/preset';
import { workspaceRoot } from '@nx/devkit';

// Eventius owns port 4300. Port 4200 is commonly occupied by another Sneat app,
// which would let this suite silently test the wrong page when a server is reused.
const baseURL = process.env['BASE_URL'] || 'http://localhost:4300';

// PROD_SMOKE_BASE_URL gates the prod-smoke project: when set, that project runs
// against the live site topology; when absent, the project emits zero tests so
// normal CI is completely unaffected.
const prodSmokeBaseURL = process.env['PROD_SMOKE_BASE_URL'] || '';

/**
 * See https://playwright.dev/docs/test-configuration.
 */
export default defineConfig({
  ...nxE2EPreset(__filename, { testDir: './src' }),
  /* Shared settings for all the projects below. See https://playwright.dev/docs/api/class-testoptions. */
  use: {
    baseURL,
    /* Collect trace when retrying the failed test. See https://playwright.dev/docs/trace-viewer */
    trace: 'on-first-retry',
  },
  // When PROD_SMOKE_BASE_URL is set the suite hits the live site; no local server
  // is needed (or wanted — starting one wastes minutes and masks issues). When the
  // variable is absent the regular dev-server webServer applies to the local suite.
  webServer: prodSmokeBaseURL
    ? undefined
    : {
        command: 'pnpm exec nx run eventius-app:serve --port 4300',
        url: 'http://localhost:4300',
        // CI must start Eventius itself: accepting an ambient server makes the
        // smoke precondition depend on another app's process and port choice.
        reuseExistingServer: !process.env['CI'],
        cwd: workspaceRoot,
        // Cold CI builds the app on first request; allow generous startup time.
        timeout: 180_000,
      },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },

    {
      name: 'firefox',
      use: { ...devices['Desktop Firefox'] },
    },

    {
      name: 'webkit',
      use: { ...devices['Desktop Safari'] },
    },

    // prod-smoke: runs ONLY when PROD_SMOKE_BASE_URL is set (post-deploy CI gate
    // and on-demand local verification). No webServer — tests hit the live edge
    // directly. When the env var is absent the spec skips all tests at runtime so
    // the project definition is always present without affecting normal CI.
    {
      name: 'prod-smoke',
      testMatch: '**/prod-smoke.spec.ts',
      // Generous per-test timeout: CDN load + Angular bootstrap + client routing.
      timeout: 90_000,
      use: {
        ...devices['Desktop Chrome'],
        baseURL: prodSmokeBaseURL || 'http://localhost:4300',
        // Generous timeouts: cold edge propagation + Angular bootstrap on real CDN.
        actionTimeout: 45_000,
        navigationTimeout: 60_000,
      },
    },
  ],
});
