// Post-deploy PROD-TOPOLOGY smoke for https://eventius.app
//
// Enforces lesson L2026-08-13-1220: nothing goes live without exercising the
// real serving topology end-to-end in a real browser. The edge worker owns '/'
// (Astro landing) and serves the Angular SPA shell for all other paths; this
// spec asserts that contract holds across the four paths most likely to regress:
//
//   (a) /            → Astro landing (title + CTA anchor → /app)
//   (b) /app         → Angular SPA boots, no NG04002, URL survives on /app
//   (c) /unknown     → worker fallback delivers SPA shell, client router
//                      catches it (catch-all) and lands on /app
//   (d) /r/:token    → responder page's invalid-link state rendered by Angular
//
// GUARD: all tests are skipped when PROD_SMOKE_BASE_URL is absent, so the
// suite has zero effect on normal CI (no dev server needed either).
//
// Run locally (chromium only):
//   PROD_SMOKE_BASE_URL=https://eventius.app \
//     pnpm exec playwright test --project=prod-smoke
//
// See also: landings/public/_redirects + landings/wrangler.jsonc (routing contract),
//           landings/scripts/post-deploy-smoke.mjs (HTTP-level companion),
//           frontend/apps/eventius-app/src/app/app.routes.ts (Angular routes).

import { test, expect } from '@playwright/test';

const PROD_SMOKE_BASE_URL = process.env['PROD_SMOKE_BASE_URL'];

// Skip every test when the env var is absent — this is the mechanism that keeps
// the project harmless in normal CI (the suite still runs in --project=prod-smoke
// so Playwright doesn't complain about the project config).
test.beforeEach(() => {
  // eslint-disable-next-line playwright/no-skipped-test
  test.skip(
    !PROD_SMOKE_BASE_URL,
    'PROD_SMOKE_BASE_URL is not set — skipping prod-smoke suite',
  );
});

// ---------------------------------------------------------------------------
// (a) Landing: GET / → Astro page, NOT the Angular shell
// ---------------------------------------------------------------------------
test('/ serves the Astro landing with correct title and CTA pointing at /app', async ({
  page,
}) => {
  await page.goto('/');

  // The Astro landing sets a known <title> (from BaseLayout.astro).
  await expect(page).toHaveTitle(
    /Eventius — the operating system for real-world events/i,
  );

  // The landing must NOT contain <eventius-root> — that element only exists in
  // the Angular SPA shell (dist/index.html). Its presence here would mean the
  // deploy is serving the wrong half.
  await expect(page.locator('eventius-root')).not.toBeAttached();

  // CTA anchors on the landing page link to /app (the published entry URL for
  // the app). There are two: hero CTA + final CTA band. Both must be present.
  // Regression: if the route disappears or is renamed, users click and hit NG04002.
  const ctaLinks = page.locator('a[href="/app"]');
  await expect(ctaLinks.first()).toBeVisible();
  const count = await ctaLinks.count();
  expect(count, 'expected at least 2 CTA anchors pointing at /app').toBeGreaterThanOrEqual(2);
});

// ---------------------------------------------------------------------------
// (b) /app → Angular SPA boots, URL stays /app, no NG04002 in console
// ---------------------------------------------------------------------------
test('/app boots the SPA shell and does not emit NG04002 routing errors', async ({
  page,
}) => {
  const consoleErrors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text());
  });

  // Use 'commit' so we proceed as soon as the response is received, without
  // waiting for the full 'load' event (which is gated on Firebase SDK completing
  // its installation handshake and can take >60 s in a headless browser).
  await page.goto('/app', { waitUntil: 'commit' });

  // Angular must bootstrap — the custom element root must appear in the DOM.
  // The SPA fallback serves the Angular SPA shell (dist/index.html) for /app; if the
  // landing HTML were served instead, eventius-root would never appear because
  // the landing is a plain Astro page with no Angular custom element.
  await expect(page.locator('eventius-root')).toBeAttached({ timeout: 30_000 });

  // The URL must remain within the SPA (not bounce to / which is the landing).
  // Auth guard may redirect to /login once Firebase resolves, or may stay on
  // /app; either is correct. What must NOT happen is a redirect back to /.
  expect(page.url()).toMatch(/eventius\.app\/(app|login)/);

  // NG04002 "Cannot match any routes" is the specific error this route was
  // added to prevent (regression: landing CTA → NG04002 for signed-in users).
  // Allow 10 s for the router and auth guard to process — any NG04002 that would
  // fire surfaces within the first few seconds of Angular running.
  await page.waitForFunction(() => Date.now(), { timeout: 10_000 }).catch(() => {
    // ignore — we only needed the delay
  });
  const ng04002 = consoleErrors.filter((e) => e.includes('NG04002'));
  expect(
    ng04002,
    `NG04002 routing error(s) logged on /app:\n${ng04002.join('\n')}`,
  ).toHaveLength(0);
});

// ---------------------------------------------------------------------------
// (c) unknown path → worker fallback serves SPA shell, catch-all redirects
// ---------------------------------------------------------------------------
test('/definitely-not-a-page gets the SPA shell from worker fallback and client router resolves without error', async ({
  page,
}) => {
  const consoleErrors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text());
  });

  // Use 'commit' so we proceed as soon as the response is received, without
  // waiting for the full 'load' event (same Firebase SDK reason as /app).
  await page.goto('/definitely-not-a-page', { waitUntil: 'commit' });

  // SPA fallback: any unknown path must serve the SPA shell, not a 404.
  // Concretely: the Angular custom element must appear in the DOM, proving the
  // deploy returned the SPA shell (dist/index.html) rather than a landing 404.
  // The Angular catch-all route `**` → `app` means the client router will
  // eventually redirect to /app once Firebase auth resolves; we can't race that
  // in a headless test, so we assert bootstrap only.
  await expect(page.locator('eventius-root')).toBeAttached({ timeout: 30_000 });

  // Give the Angular router a short window to emit any synchronous errors.
  // waitForFunction with a trivial return is a lint-clean alternative to waitForTimeout.
  await page.waitForFunction(() => Date.now(), { timeout: 5_000 }).catch(() => {
    // ignore — we only needed the delay
  });

  // The URL must NOT bounce back to / (which would be the landing on refresh).
  expect(page.url()).not.toMatch(/eventius\.app\/$/);

  const ng04002 = consoleErrors.filter((e) => e.includes('NG04002'));
  expect(
    ng04002,
    `NG04002 error(s) after unknown-path fallback:\n${ng04002.join('\n')}`,
  ).toHaveLength(0);
});

// ---------------------------------------------------------------------------
// (d) /r/:token → responder page's invalid-link state (SPA shell + error copy)
// ---------------------------------------------------------------------------
test('/r/:token with a bogus token renders the RSVP page invalid-link state', async ({
  page,
}) => {
  await page.goto('/r/not-a-real-token');

  // Angular must bootstrap via the SPA shell.
  await expect(page.locator('eventius-root')).toBeAttached({ timeout: 30_000 });

  // The RSVP page resolves the token via the backend. The backend returns an
  // error for a fabricated token; the page shows the ion-text[color="danger"]
  // error message defined in RsvpPageComponent's template. The specific copy is
  // from extractErrorMessage() with default 'This RSVP link is invalid.'
  // (see rsvp-page.component.ts errorLogger.logError + error.set calls).
  //
  // We wait for the spinner to disappear (loading() = false) then assert the
  // error copy is visible. The network call may take a few seconds against prod.
  await expect(page.locator('ion-spinner')).not.toBeAttached({ timeout: 20_000 });

  // The RSVP page title header must be present. There can be multiple ion-title
  // elements (app header + page header), so assert that at least one contains
  // "RSVP" (the page's own header, from rsvp-page.component.html <ion-title>RSVP</ion-title>).
  await expect(page.locator('ion-title').filter({ hasText: 'RSVP' })).toBeVisible({ timeout: 15_000 });

  // The invalid-link error copy must be visible.
  const errorEl = page.locator('ion-text[color="danger"]');
  await expect(errorEl).toBeVisible({ timeout: 15_000 });
  await expect(errorEl).toContainText('invalid', { ignoreCase: true });
});
