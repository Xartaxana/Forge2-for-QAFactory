import { test, expect, cartLines } from '../../../core/fixtures/cart.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailsPage } from '../../../core/pages/BookDetailsPage';
import { CartPage } from '../../../core/pages/CartPage';

// Shoppers start as guests with no cookies
test.use({ storageState: { cookies: [], origins: [] } });

test.describe('E2E: Add to Cart', () => {
  test('@smoke @regression guest adds a book from the catalog', async ({ page, createBook }) => {
    const book = await createBook();
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    await catalog.addToCart(book.id);
    await expect(catalog.toasts.filter({ hasText: 'Book added to cart' })).toBeVisible();
    await expect(catalog.cartBadge).toHaveText('1');
    expect(await cartLines(page.request)).toEqual({ [book.id]: 1 });
  });

  test('@smoke @regression quantity 3 from the book page shows the right subtotal', async ({ page, createBook }) => {
    const book = await createBook(10, 12.34);
    const details = new BookDetailsPage(page);
    await details.open(book.id);
    await details.addToCart(3);
    await expect(details.cartBadge).toHaveText('3');
    const cart = new CartPage(page);
    await cart.open();
    await expect(cart.quantityInputs).toHaveValue('3');
    await expect(cart.total).toHaveText('$37.02');
  });

  test('@regression out-of-stock book cannot be added from either page', async ({ page, createBook }) => {
    const book = await createBook(0);
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    await expect(catalog.addToCartButton(book.id)).toBeDisabled();
    await expect(catalog.addToCartButton(book.id)).toHaveText('Out of Stock');
    const details = new BookDetailsPage(page);
    await details.open(book.id);
    await expect(details.addToCartButton).toBeDisabled();
    const response = await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    expect(response.status()).toBe(400);
    expect((await response.json()).code).toBe('OUT_OF_STOCK');
    expect(await cartLines(page.request)).toEqual({});
  });

  test('@regression copies already in the cart count against stock', async ({ page, createBook }) => {
    const book = await createBook(5);
    const add = (quantity: number) => page.request.post('/api/cart', { data: { bookId: book.id, quantity } });
    expect((await add(4)).status()).toBe(201);
    expect((await add(2)).status()).toBe(400);
    expect((await add(1)).status()).toBe(201);
    expect(await cartLines(page.request)).toEqual({ [book.id]: 5 });
  });

  test('@regression a cart line accepts only 1 to the stock left, and the refusal names the stock', async ({ page, admin, createBook }) => {
    const book = await createBook(10);
    const line = await (await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 5 } })).json();
    await expect(await admin.put(`/api/books/${book.id}`, { data: { stockQuantity: 2 } })).toBeOK();
    const refused = await page.request.put(`/api/cart/${line.id}`, { data: { quantity: 4 } });
    expect(refused.status()).toBe(400);
    expect((await refused.json()).error).toBe('Only 2 in stock');
    await expect(await page.request.put(`/api/cart/${line.id}`, { data: { quantity: 2 } })).toBeOK();
  });

  test('@regression invalid quantities are refused by the API', async ({ page, createBook }) => {
    const book = await createBook();
    for (const quantity of [0, -1, 1.5, '1', 1000]) {
      const response = await page.request.post('/api/cart', { data: { bookId: book.id, quantity } });
      expect(response.status(), `quantity ${quantity}`).toBe(400);
    }
    expect(await cartLines(page.request)).toEqual({});
  });

  test('@regression cart shows the current price from the backend', async ({ page, admin, createBook }) => {
    const book = await createBook(10, 10);
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    await expect(await admin.put(`/api/books/${book.id}`, { data: { price: 15.5 } })).toBeOK();
    const cart = new CartPage(page);
    await cart.open();
    await expect(cart.total).toHaveText('$31.00');
  });

  test('@regression guest cart survives a new browser session with the same cookies', async ({ page, browser, createBook }) => {
    const book = await createBook();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    const state = await page.context().storageState();
    expect(state.cookies.find((c) => c.name === 'bookstore_session_id')!.expires).toBeGreaterThan(Date.now() / 1000 + 86_400);
    const next = await browser.newContext({ storageState: state });
    const cart = new CartPage(await next.newPage());
    await cart.open();
    await expect(cart.quantityInputs).toHaveValue('2');
    await next.close();
  });

  test('@regression guest cart follows the shopper into an empty account', async ({ page, createBook, account }) => {
    const book = await createBook();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    await signInThroughForm(page, account.email, account.password, '/login?callbackUrl=%2Fcart');
    await expect(new CartPage(page).quantityInputs).toHaveValue('2');
    expect(await cartLines(page.request)).toEqual({ [book.id]: 2 });
  });

  test('@regression move to cart from the wishlist', async ({ page, createBook, account }) => {
    const book = await createBook();
    await signInThroughForm(page, account.email, account.password, '/login');
    await expect(await page.request.post('/api/wishlist', { data: { bookId: book.id } })).toBeOK();
    await page.goto('/wishlist');
    await page.getByTestId(`wishlist-move-${book.id}`).click();
    await expect(page.getByTestId(`wishlist-item-${book.id}`)).toHaveCount(0);
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    expect(await cartLines(page.request)).toEqual({ [book.id]: 1 });
  });
});

// These fail until the named defect in out/bugs is fixed
test.describe('E2E: Add to Cart, known defects', () => {
  test('@regression BUG-01 guest items are kept when the account already has a cart', async ({ page, browser, createBook, account }) => {
    const saved = await createBook();
    const picked = await createBook();
    const earlier = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const earlierPage = await earlier.newPage();
    await signInThroughForm(earlierPage, account.email, account.password, '/login');
    await earlierPage.request.post('/api/cart', { data: { bookId: saved.id, quantity: 1 } });
    await earlier.close();

    await page.request.post('/api/cart', { data: { bookId: picked.id, quantity: 1 } });
    await signInThroughForm(page, account.email, account.password, '/login');
    expect(await cartLines(page.request)).toEqual({ [saved.id]: 1, [picked.id]: 1 });
  });

  test('@regression BUG-02 guest reaches checkout after signing in from the cart', async ({ page, createBook, account }) => {
    const book = await createBook();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    const cart = new CartPage(page);
    await cart.open();
    await cart.proceedToCheckout();
    await page.getByTestId('login-email-input').fill(account.email);
    await page.getByTestId('login-password-input').fill(account.password);
    await page.getByTestId('login-submit-button').click();
    await expect(page.getByTestId('checkout-form')).toBeVisible({ timeout: 10_000 });
  });

  test('@regression BUG-03 simultaneous adds are all counted', async ({ page, createBook }) => {
    // Several books, because a race does not show on every attempt
    for (let attempt = 0; attempt < 5; attempt++) {
      const book = await createBook();
      await page.request.get('/api/cart'); // one guest session for all requests
      const responses = await Promise.all(
        [1, 2, 3].map(() => page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } })),
      );
      expect(responses.map((r) => r.status()), 'every add succeeds').toEqual([201, 201, 201]);
      expect((await cartLines(page.request))[book.id]).toBe(3);
    }
  });

  for (const query of ['?category=fantasy', '?page=2']) {
    test(`@regression BUG-04 adding a book keeps the shopper on ${query}`, async ({ page }) => {
      const catalog = new CatalogPage(page);
      await catalog.open(query);
      await page.locator('[data-testid^="add-to-cart-button-"]:not([disabled])').first().click();
      await expect(catalog.toasts.filter({ hasText: 'Book added to cart' })).toBeVisible();
      // The unwanted navigation follows the toast
      await page.waitForTimeout(2000);
      expect(new URL(page.url()).search).toBe(query);
    });
  }

  test('@regression BUG-05 the stock refusal on the book page stays readable', async ({ page, createBook }) => {
    const book = await createBook(2);
    const details = new BookDetailsPage(page);
    await details.open(book.id);
    await details.addToCart(3);
    const message = details.toasts.filter({ hasText: 'Only 2 in stock' });
    await expect(message).toBeVisible();
    await page.waitForTimeout(2000); // other error messages stay for 4 seconds
    await expect(message).toBeVisible();
  });

  test('@regression BUG-06 a two-digit quantity can be typed in the cart', async ({ page, createBook }) => {
    const book = await createBook(30);
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    const cart = new CartPage(page);
    await cart.open();
    await cart.quantityInputs.click();
    await page.keyboard.press('ControlOrMeta+A');
    await page.keyboard.type('20', { delay: 300 });
    await expect(cart.quantityInputs).toHaveValue('20');
    await expect.poll(async () => (await cartLines(page.request))[book.id]).toBe(20);
  });

  test('@regression BUG-07 the quantity on the book page can be erased and retyped', async ({ page, createBook }) => {
    const book = await createBook(30);
    const details = new BookDetailsPage(page);
    await details.open(book.id);
    await details.quantityInput.press('End');
    await details.quantityInput.press('Backspace');
    await details.quantityInput.pressSequentially('5');
    await expect(details.quantityInput).toHaveValue('5');
  });

  test('@regression BUG-08 a failed cart load is not shown as an empty cart', async ({ page, createBook }) => {
    const book = await createBook();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    await page.route('**/api/cart', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    const cart = new CartPage(page);
    await cart.open();
    await expect(page.locator('[data-sonner-toast]').filter({ hasText: 'Failed to load cart' })).toBeVisible();
    await expect(cart.emptyMessage).toBeHidden();
  });

  test('@regression BUG-03 a double click on a catalog card adds two copies', async ({ page, createBook }) => {
    const catalog = new CatalogPage(page);
    // Several books, because a race does not show on every attempt
    for (let attempt = 0; attempt < 5; attempt++) {
      const book = await createBook();
      await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
      await catalog.open(`?query=${encodeURIComponent(book.title)}`);
      await catalog.addToCartButton(book.id).dblclick();
      await page.waitForTimeout(1500);
      expect((await cartLines(page.request))[book.id]).toBe(3);
    }
  });

  test('@regression BUG-09 checkout says which book is short and how many are left', async ({ page, admin, createBook }) => {
    const book = await createBook(10);
    // Needs a verified account; the seeded shopper is one
    await signInThroughForm(page, process.env.USER_EMAIL!, process.env.USER_PASSWORD!, '/login');
    await page.request.delete('/api/cart');
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 5 } });
    await expect(await admin.put(`/api/books/${book.id}`, { data: { stockQuantity: 2 } })).toBeOK();
    await page.goto('/checkout');
    await expect(page.locator('body')).toContainText(book.title);
    await expect(page.locator('body')).toContainText(/only 2\b|\b2 (left|in stock|available|remaining)/i);
    await page.request.delete('/api/cart');
  });

  test('@regression BUG-10 the shopper is told that sign-in changed the cart', async ({ page, admin, createBook, account }) => {
    const book = await createBook(10);
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 5 } });
    await expect(await admin.put(`/api/books/${book.id}`, { data: { stockQuantity: 2 } })).toBeOK();
    await signInThroughForm(page, account.email, account.password, '/login?callbackUrl=%2Fcart');
    await expect(new CartPage(page).quantityInputs).toHaveValue('2');
    // The wording is not specified; any notice about the change satisfies this
    await expect(page.locator('body')).toContainText(/(updated|changed|adjusted|reduced|removed)\b|no longer|only 2\b/i);
  });

  test('@regression BUG-11 a sold-out book is not in the cart after sign-in', async ({ page, browser, admin, createBook, account }) => {
    const book = await createBook(10);
    const earlier = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const earlierPage = await earlier.newPage();
    await signInThroughForm(earlierPage, account.email, account.password, '/login');
    await earlierPage.request.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    await earlier.close();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    await expect(await admin.put(`/api/books/${book.id}`, { data: { stockQuantity: 0 } })).toBeOK();
    await signInThroughForm(page, account.email, account.password, '/login');
    expect(await cartLines(page.request)).toEqual({});
  });

  test('@regression BUG-12 a deactivated account is not told its add succeeded', async ({ page, admin, createBook, account }) => {
    const book = await createBook();
    await signInThroughForm(page, account.email, account.password, '/login');
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    const found = await (await admin.get(`/api/admin/users?q=${encodeURIComponent(account.email)}`)).json();
    const user = (found.items ?? found.users ?? found)[0];
    await expect(await admin.patch(`/api/admin/users/${user.id}`, { data: { active: false } })).toBeOK();
    await catalog.addToCart(book.id);
    await page.waitForTimeout(2000);
    const signedOut = await page.getByTestId('nav-login-button').isVisible();
    const toldSuccess = await catalog.toasts.filter({ hasText: 'Book added to cart' }).isVisible();
    expect(signedOut || !toldSuccess, 'signed out, or refused').toBe(true);
  });

  test('@regression BUG-13 a double click on the book page adds two copies', async ({ page, createBook }) => {
    const book = await createBook();
    const details = new BookDetailsPage(page);
    await details.open(book.id);
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    await details.addToCartButton.dblclick();
    await page.waitForTimeout(1500);
    expect((await cartLines(page.request))[book.id]).toBe(3);
  });
});

async function signInThroughForm(page: import('@playwright/test').Page, email: string, password: string, url: string) {
  await page.goto(url);
  await page.getByTestId('login-email-input').fill(email);
  await page.getByTestId('login-password-input').fill(password);
  await page.getByTestId('login-submit-button').click();
  await expect(page.getByTestId('nav-logout-button')).toBeVisible();
  await expect(page.getByTestId('login-form')).toHaveCount(0);
}
