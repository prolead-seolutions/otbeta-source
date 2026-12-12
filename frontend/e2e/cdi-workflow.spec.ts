import { expect, test } from '@playwright/test';

test.describe('OT Beta CDI Platform E2E', () => {
  test('redirects unauthenticated users to /login and signs in to access all guarded pages', async ({ page }) => {
    await page.goto('/audits');
    await expect(page).toHaveURL(/\/login/);

    await page.getByLabel('Username or Email').fill(process.env['CDI_E2E_USER'] || 'admin');
    await page.getByLabel('Password').fill(process.env['CDI_E2E_PASS'] || 'admin1234');
    await page.getByRole('button', { name: /Sign In to CDI Workspace/i }).click();
    await expect(page).toHaveURL(/\/audits/);
    await expect(page.getByRole('heading', { name: 'CDI Documentation Audit Form' })).toBeVisible();

    // Step through horizontal section stepper
    await page.getByRole('button', { name: /Lab Results/i }).click();
    await expect(page.getByRole('heading', { name: 'Section 6: Laboratory Results' })).toBeVisible();

    // Toggle OCR scanner panel
    await page.getByRole('button', { name: /OCR Image Scan/i }).click();
    await expect(page.getByRole('heading', { name: /OCR Document Scan/i })).toBeVisible();

    // Navigate to Query Review
    await page.getByRole('link', { name: /Query Review/i }).click();
    await expect(page).toHaveURL(/\/queries/);

    // Navigate to Provider Inbox
    await page.getByRole('link', { name: /Provider Inbox/i }).click();
    await expect(page.getByRole('heading', { name: 'Provider Query Inbox' })).toBeVisible();

    // Navigate to CDI Rules Catalog
    await page.getByRole('link', { name: /CDI Rules/i }).click();
    await expect(page.getByRole('button', { name: 'Export JSON' })).toBeVisible();
  });
});
