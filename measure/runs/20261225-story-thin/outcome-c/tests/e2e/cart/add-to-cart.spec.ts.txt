import { test, expect } from '@playwright/test';

// Guest shopper: no stored login
test.use({ storageState: { cookies: [], origins: [] } });

test.describe('Cart / add to cart UI', () => {
  test('@regression add from catalog updates badge and cart shows price and quantity 1', async ({ page }) => {
    await page.goto('/');
    await page.getByTestId('add-to-cart-button-3').click();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    await page.getByTestId('nav-cart-button').click();
    await expect(page.getByTestId('cart-items-list')).toContainText('1984');
    await expect(page.getByTestId('cart-total')).toHaveText('$13.99');
  });

  test('@regression product page: quantity 3 shows 3 copies and correct subtotal', async ({ page }) => {
    await page.goto('/books/3');
    await page.getByTestId('book-detail-quantity-input').fill('3');
    await page.getByTestId('book-detail-add-to-cart-button').click();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('3');
    await page.goto('/cart');
    await expect(page.getByTestId('cart-total')).toHaveText('$41.97');
  });

  test('@regression out-of-stock book cannot be added', async ({ page }) => {
    await page.goto('/books/11');
    await expect(page.getByTestId('book-detail-add-to-cart-button')).toBeDisabled();
    await expect(page.getByTestId('book-detail-add-to-cart-button')).toHaveText(/Out of Stock/);
  });

  test('@regression stock error stays visible long enough to read', async ({ page }) => {
    await page.goto('/books/12');
    const add = page.getByTestId('book-detail-add-to-cart-button');
    await add.click();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    await add.click();
    const toast = page.locator('[data-sonner-toast]', { hasText: 'in stock' });
    await expect(toast).toBeVisible();
    await page.waitForTimeout(1500);
    await expect(toast).toBeVisible();
  });

  test('@regression adding from a category list keeps the category filter', async ({ page }) => {
    await page.goto('/?category=fantasy');
    await page.locator('[data-testid^="add-to-cart-button-"]').first().click();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    await expect(page).toHaveURL(/category=fantasy/);
  });
});

test.describe('Cart / checkout when stock ran out', () => {
  test('@regression checkout names the short book and stays visible', async ({ page, playwright }) => {
    const json = { headers: { 'Content-Type': 'application/json' } };
    const signIn = async (email: string, password: string) => {
      const ctx = await playwright.request.newContext({ baseURL: process.env.API_URL!.replace(/api\/?$/, '') });
      const { csrfToken } = await (await ctx.get('/api/auth/csrf')).json();
      await ctx.post('/api/auth/callback/credentials', { form: { csrfToken, email, password, json: 'true' } });
      return ctx;
    };
    const shopper = await signIn(process.env.USER_EMAIL!, process.env.USER_PASSWORD!);
    const admin = await signIn(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
    await shopper.delete('/api/cart');
    await shopper.post('/api/cart', { ...json, data: { bookId: 38, quantity: 3 } });
    const before = (await (await admin.get('/api/books/38')).json()).stockQuantity;
    try {
      expect((await admin.put('/api/books/38', { ...json, data: { stockQuantity: 1 } })).ok()).toBeTruthy();
      // the browser page shares the shopper's session
      await page.context().addCookies((await shopper.storageState()).cookies);
      await page.goto('/checkout');
      const message = page.getByText(/The Waste Land/).first();
      await expect(message).toBeVisible();
      await page.waitForTimeout(5000);
      await expect(message).toBeVisible(); // not just a flash
      await expect(page.getByText(/\b1\b.*(left|in stock|available)|(left|in stock|available).*\b1\b/i).first()).toBeVisible();
    } finally {
      await admin.put('/api/books/38', { ...json, data: { stockQuantity: before } });
      await shopper.delete('/api/cart');
    }
  });
});
