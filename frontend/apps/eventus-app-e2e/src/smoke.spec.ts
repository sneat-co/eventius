import { test, expect } from '@playwright/test';

// Smoke scope: assert the scaffold app boots and the placeholder home page
// renders without crashing.

test('app boots and renders the home page', async ({ page }) => {
  const pageErrors: string[] = [];
  page.on('pageerror', (e) => pageErrors.push(String(e)));

  await page.goto('/');

  // Angular bootstrapped and rendered the app shell.
  await expect(page.locator('eventus-root')).toBeAttached();

  // Placeholder home page content is visible.
  await expect(page.getByText('Eventus').first()).toBeVisible();

  expect(pageErrors, `uncaught page errors:\n${pageErrors.join('\n')}`).toEqual(
    [],
  );
});
