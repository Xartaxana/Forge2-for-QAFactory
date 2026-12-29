import { test, expect } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { LoginPage } from '../../../core/pages/LoginPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { browserApi, openAsGuest } from '../../../core/utils/cartUi';

test.describe('E2E: guest cart at sign-in', () => {
  for (const route of ['navbar', 'checkout redirect', 'after registration'] as const) {
    test(`@regression @e2e guest cart follows the shopper through sign-in (${route})`, async ({ page, shop }) => {
      const nav = new NavigationBar(page);
      const login = new LoginPage(page);
      const cart = new CartPage(page);
      const api = browserApi(page);
      const [a, b] = [await shop.book(), await shop.book()];
      await openAsGuest(page);
      await api.addOk(a, 1);
      await api.addOk(b, 2);
      let account = await shop.account();
      if (route === 'navbar') {
        await page.reload();
        await login.clickLoginButton();
      } else if (route === 'checkout redirect') {
        await cart.open();
        await cart.checkoutButton.click();
        await expect(login.form).toBeVisible();
      } else {
        account = { email: `e2e-cart-reg-${a.id}-${b.id}@example.com`, password: 'Pw-cart-123456' };
        await page.reload();
        await login.clickLoginButton();
        await login.register(account.email, account.password);
        await expect(login.emailInput).toBeVisible();
      }
      const merged = page.waitForResponse((r) => r.url().endsWith('/api/cart/merge'));
      await login.submitCredentials(account.email, account.password);
      await merged;
      await expect(nav.logoutButton).toBeVisible();
      if (route === 'checkout redirect') {
        const checkout = new CheckoutPage(page);
        await expect.soft(checkout.summarySubtotal, 'lands on checkout with the items priced').toContainText('30.00');
      }
      await expect.soft(nav.cartBadge, 'badge without reload').toHaveText('3');
      expect.soft(await api.quantities(), 'account cart').toEqual([[a.id, 1], [b.id, 2]]);
      await cart.open();
      for (const line of await api.lines()) await expect.soft(cart.line(line.id), 'cart page line').toBeVisible();
    });
  }

  test('@regression @e2e registering on the way from checkout returns to checkout', async ({ page, shop }) => {
    const login = new LoginPage(page);
    const book = await shop.book();
    await openAsGuest(page);
    await browserApi(page).addOk(book, 1);
    await page.goto('/checkout');
    await expect(login.form).toBeVisible();
    const email = `e2e-cart-back-${book.id}-${Date.now()}@example.com`;
    await login.register(email, 'Pw-cart-123456');
    await expect(login.emailInput).toBeVisible();
    const merged = page.waitForResponse((r) => r.url().endsWith('/api/cart/merge'));
    await login.submitCredentials(email, 'Pw-cart-123456');
    await merged;
    await expect.soft(page, 'back to checkout').toHaveURL(/\/checkout$/);
    expect(await browserApi(page).quantities(), 'cart kept').toEqual([[book.id, 1]]);
  });

  for (const shared of [false, true]) {
    test(`@regression @e2e sign-in cuts to stock, drops sold-out books and says so (${shared ? 'books in both carts' : 'empty account cart'})`, async ({ page, shop }) => {
      const account = await shop.account();
      const [a, b] = [await shop.book(), await shop.book()];
      if (shared) {
        const user = await ShopApi.signedIn(account);
        await user.addOk(a, 4);
        await user.addOk(b, 1);
      }
      const api = browserApi(page);
      await openAsGuest(page);
      await api.addOk(a, 5);
      await api.addOk(b, 2);
      await shop.update(a, { stockQuantity: 3 });
      await shop.update(b, { stockQuantity: 0 });
      const login = new LoginPage(page);
      const nav = new NavigationBar(page);
      await page.reload();
      // The navigation shows the session before the merge has finished: wait for the merge itself
      const merged = page.waitForResponse((r) => r.url().endsWith('/api/cart/merge'));
      await login.login(account.email, account.password);
      await merged;
      await expect(nav.logoutButton).toBeVisible();
      const cart = await api.quantities();
      expect.soft(cart.find(([id]) => id === a.id)?.[1], 'A lowered to stock').toBe(3);
      expect.soft(cart.find(([id]) => id === b.id), 'sold-out B does not stay').toBeUndefined();
      await expect.soft(nav.toasts.filter({ hasText: a.title }), 'told that A was lowered').toBeVisible();
      await expect.soft(nav.toasts.filter({ hasText: b.title }), 'told that B was removed').toBeVisible();
    });
  }

  test('@regression @e2e a failed merge at sign-in is reported and loses nothing', async ({ page, shop }) => {
    const account = await shop.account();
    const book = await shop.book();
    const api = browserApi(page);
    await openAsGuest(page);
    await api.addOk(book, 2);
    await page.route('**/api/cart/merge', (route) => route.fulfill({ status: 500, json: { error: 'Internal error', code: 'INTERNAL' } }));
    const login = new LoginPage(page);
    const nav = new NavigationBar(page);
    await page.reload();
    await login.login(account.email, account.password);
    await expect(nav.logoutButton).toBeVisible();
    await expect.soft(nav.errorToasts, 'told the guest books were not moved').not.toHaveCount(0);
    await page.unroute('**/api/cart/merge');
    await nav.logoutButton.click();
    await expect(nav.loginButton).toBeVisible();
    await login.login(account.email, account.password);
    await expect(nav.cartBadge).toHaveText('2');
    expect(await api.quantities(), 'guest books arrive at the next sign-in').toEqual([[book.id, 2]]);
  });
});
