import {
  test, expect, cartOf, quantities, addViaBrowser, apiSignIn, mailedToken, browserCall, Account, GUEST_ON_WEBKIT,
} from '../../../core/fixtures/cart.fixture';
import { LoginPage } from '../../../core/pages/LoginPage';
import { CartPage } from '../../../core/pages/CartPage';
import { ShopPage } from '../../../core/pages/ShopPage';
import type { Browser, Page } from '@playwright/test';

/** Fills the account's cart in a browser of its own, so the guest page stays a guest. */
async function accountAlreadyHolds(browser: Browser, account: Account, items: [number, number][]) {
  const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
  const page = await context.newPage;
  await apiSignIn(page.request, account.email, account.password);
  await page.goto('/');
  for (const [bookId, quantity] of items) await addViaBrowser(page, bookId, quantity);
  await context.close;
}

async function submitLogin(page: Page, email: string, password: string) {
  const login = new LoginPage(page);
  await login.fillEmail(email);
  await login.fillPassword(password);
  const merged = page.waitForResponse((r) => r.url.endsWith('/api/cart/merge'));
  await login.clickSubmitButton;
  await merged;
  await expect(new ShopPage(page).toast('Successfully logged in!')).toBeVisible;
}

async function signInFromNavbar(page: Page, account: Account) {
  await new LoginPage(page).clickLoginButton;
  await expect(page).toHaveURL(/\/login/);
  await submitLogin(page, account.email, account.password);
  await expect(page).toHaveURL(/\/$/);
}

test.describe('E2E: A guest cart follows the shopper into the account',  => {
  test.beforeEach(async ({ page, browserName }) => {
    test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
    await page.goto('/');
  });

  for (const accountCart of ['empty', 'holding another book'] as const) {
    test(`@regression @e2e @cart sign-in from the navbar, account cart ${accountCart}`, async ({ page, shop, browser }) => {
      const account = await shop.account;
      const other: [number, number][] = accountCart === 'empty' ? [] : [[4, 1]];
      await accountAlreadyHolds(browser, account, other);
      await addViaBrowser(page, 3, 2);
      await addViaBrowser(page, 8, 1);
      await signInFromNavbar(page, account);
      expect(quantities(await cartOf(page))).toEqual({ 3: 2, 8: 1, ...Object.fromEntries(other) });
    });
  }

  test('@regression @e2e @cart sign-in from the checkout redirect keeps the guest books', async ({ page, shop }) => {
    const account = await shop.account;
    await addViaBrowser(page, 3, 2);
    const cart = new CartPage(page);
    await cart.open;
    await cart.checkoutButton.click;
    await expect(page).toHaveURL(/\/login\?callbackUrl=/);
    await submitLogin(page, account.email, account.password);
    expect(quantities(await cartOf(page))).toEqual({ 3: 2 });
  });

  test('@regression @e2e @cart checkout sign-in lands the buyer on checkout', async ({ page, shop }) => {
    const account = await shop.account;
    await addViaBrowser(page, 3, 1);
    const cart = new CartPage(page);
    await cart.open;
    await cart.checkoutButton.click;
    await expect(page).toHaveURL(/\/login\?callbackUrl=/);
    await submitLogin(page, account.email, account.password);
    await expect(page).toHaveURL(/\/checkout$/, { timeout: 8000 });
    await expect(page.getByTestId('checkout-page')).toBeVisible;
  });

  test('@regression @e2e @cart a new account registered by the guest receives the cart', async ({ page }) => {
    await addViaBrowser(page, 4, 2);
    const email = `qa-cart-reg-${Date.now}-${Math.floor(Math.random * 1e6)}@example.test`;
    await new LoginPage(page).clickLoginButton;
    await page.getByTestId('switch-to-register-button').click;
    await page.getByTestId('register-name-input').fill('QA Register');
    await page.getByTestId('register-email-input').fill(email);
    await page.getByTestId('register-password-input').fill('Qa-cart-passw0rd');
    await page.getByTestId('register-confirm-password-input').fill('Qa-cart-passw0rd');
    await page.getByTestId('register-submit-button').click;
    await expect(page.getByTestId('login-page')).toBeVisible;
    await submitLogin(page, email, 'Qa-cart-passw0rd');
    expect(quantities(await cartOf(page))).toEqual({ 4: 2 });
  });

  test('@regression @e2e @cart sign-in after a password reset keeps the guest books', async ({ page, shop, browser, request }) => {
    const account = await shop.account;
    await accountAlreadyHolds(browser, account, [[4, 2]]);
    await addViaBrowser(page, 5, 2);
    await page.goto('/forgot-password');
    await page.getByTestId('forgot-password-email-input').fill(account.email);
    await page.getByTestId('forgot-password-submit-button').click;
    const token = await mailedToken(request, account.email, 'reset-password');
    await page.goto(`/reset-password?token=${encodeURIComponent(token)}`);
    await page.getByTestId('reset-password-input').fill('Qa-new-passw0rd');
    await page.getByTestId('reset-password-confirm-input').fill('Qa-new-passw0rd');
    const changed = page.waitForResponse((r) => r.url.endsWith('/api/account/reset-password'));
    await page.getByTestId('reset-password-submit-button').click;
    expect((await changed).ok).toBe(true);
    await expect(page.getByTestId('reset-password-submit-button')).toBeHidden;
    await page.goto('/login', { waitUntil: 'networkidle' });
    await submitLogin(page, account.email, 'Qa-new-passw0rd');
    expect(quantities(await cartOf(page))).toEqual({ 4: 2, 5: 2 });
  });

  test('@regression @e2e @cart after sign-out the account cart is hidden, and a guest book joins it at the next sign-in', async ({ page, shop }) => {
    const account = await shop.account;
    await signInFromNavbar(page, account);
    await addViaBrowser(page, 3, 1);
    await expect(page.getByTestId('nav-logout-button')).toBeVisible;
    await page.getByTestId('nav-logout-button').click;
    await expect(page.getByTestId('nav-login-button')).toBeVisible;
    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.emptyMessage).toBeVisible;
    await expect(cart.cartBadge).toBeHidden;
    await addViaBrowser(page, 6, 1);
    await signInFromNavbar(page, account);
    expect(quantities(await cartOf(page))).toEqual({ 3: 1, 6: 1 });
  });
});

test.describe('API: Merge quantity rule',  => {
  const cases = [
    { name: 'guest holds more', guest: 3, account: 1, stockAfter: 10, expected: 3 },
    { name: 'account holds more', guest: 1, account: 4, stockAfter: 10, expected: 4 },
    { name: 'both hold the same', guest: 2, account: 2, stockAfter: 10, expected: 2 },
    { name: 'higher is above the stock now', guest: 5, account: 2, stockAfter: 3, expected: 3 },
    { name: 'stock is now 0', guest: 2, account: 1, stockAfter: 0, expected: 0 },
    { name: 'only the account holds it and stock is now 0', guest: 0, account: 2, stockAfter: 0, expected: 0 },
  ];
  for (const c of cases) {
    test(`@regression @api @cart merge: ${c.name}`, async ({ page, shop, browser, browserName }) => {
      test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
      await page.goto('/');
      const account = await shop.account;
      const shared = await shop.book({ stockQuantity: 10 });
      if (c.account) await accountAlreadyHolds(browser, account, [[shared.id, c.account]]);
      if (c.guest) await addViaBrowser(page, shared.id, c.guest);
      await shop.update(shared.id, { stockQuantity: c.stockAfter });
      await apiSignIn(page.request, account.email, account.password);
      await page.goto('/');
      expect((await browserCall(page, 'POST', '/api/cart/merge')).status).toBe(200);
      const expected = c.expected ? { [shared.id]: c.expected } : {};
      const lines = await cartOf(page);
      expect(quantities(lines)).toEqual(expected);
      expect(lines).toHaveLength(Object.keys(expected).length);
    });
  }

  test('@regression @api @cart merge: a book only the guest has joins an account cart', async ({ page, shop, browser, browserName }) => {
    test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
    await page.goto('/');
    const account = await shop.account;
    const held = await shop.book;
    const added = await shop.book;
    await accountAlreadyHolds(browser, account, [[held.id, 2]]);
    await addViaBrowser(page, added.id, 1);
    await apiSignIn(page.request, account.email, account.password);
    await page.goto('/');
    expect((await browserCall(page, 'POST', '/api/cart/merge')).status).toBe(200);
    expect(quantities(await cartOf(page))).toEqual({ [held.id]: 2, [added.id]: 1 });
  });
});
