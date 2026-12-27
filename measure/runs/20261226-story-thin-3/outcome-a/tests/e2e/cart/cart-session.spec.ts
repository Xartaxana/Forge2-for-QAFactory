import { test, expect, cartOf, quantities, addViaBrowser, apiSignIn, GUEST_ON_WEBKIT } from '../../../core/fixtures/cart.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookPage } from '../../../core/pages/BookPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CartPage } from '../../../core/pages/CartPage';
import type { Page } from '@playwright/test';

test.describe('E2E: Guest cart persistence',  => {
  test('@regression @e2e @cart a guest cart survives reload, a new tab and a restart, and no one else sees it', async ({ page, context, browser, browserName }) => {
    test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
    const catalog = new CatalogPage(page);
    await catalog.open;
    await catalog.addButton(3).click;
    await expect(catalog.cartBadge).toHaveText('1');
    await page.reload;
    await expect(catalog.cartBadge).toHaveText('1');

    const tab = await context.newPage;
    const cart = new CartPage(tab);
    await cart.open;
    await expect(cart.quantityInputs).toHaveCount(1);

    // A restarted browser keeps only the cookies that have an expiry date
    const state = await context.storageState;
    const restarted = await browser.newContext({ storageState: { ...state, cookies: state.cookies.filter((c) => c.expires > 0) } });
    const later = await restarted.newPage;
    await later.goto('/');
    expect(quantities(await cartOf(later))).toEqual({ 3: 1 });
    await restarted.close;

    const other = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const stranger = await other.newPage;
    await stranger.goto('/');
    expect(await cartOf(stranger)).toEqual([]);
    await other.close;
  });

  test('@regression @e2e @cart a signed-in cart survives a reload and a new tab', async ({ page, context, shop }) => {
    await shop.signedIn(page);
    await addViaBrowser(page, 3, 1);
    await page.reload;
    await expect(new CatalogPage(page).cartBadge).toHaveText('1');
    const tab = await context.newPage;
    await tab.goto('/cart');
    await expect(new CartPage(tab).quantityInputs).toHaveCount(1);
  });
});

type From = 'card' | 'book page' | 'wishlist';

async function openAt(page: Page, from: From, bookId: number, title: string) {
  if (from === 'card') {
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(title)}`);
    await expect(page.getByTestId('nav-logout-button')).toBeVisible;
    return catalog.addButton(bookId);
  }
  if (from === 'book page') {
    const bookPage = new BookPage(page);
    await bookPage.open(bookId);
    await expect(page.getByTestId('nav-logout-button')).toBeVisible;
    return bookPage.addButton;
  }
  const wishlist = new WishlistPage(page);
  await wishlist.open;
  return wishlist.moveButton(bookId);
}

async function expectSignInAsked(page: Page) {
  const loginPage = page.getByTestId('login-page');
  const toasts = page.locator('[data-sonner-toast]');
  await expect.soft(loginPage.or(toasts).first, 'the screen answers the add').toBeVisible;
  // Read at once: a toast is gone within seconds, so a success claim cannot be looked for after a longer wait.
  expect.soft(await toasts.allInnerTexts, 'no success claim').not.toContainEqual(expect.stringMatching(/added to cart|moved to cart/i));
  await expect.soft(
    loginPage.or(toasts.filter({ hasText: /sign in|log in|session/i })).first,
    'the shopper is asked to sign in',
  ).toBeVisible;
}

test.describe('E2E: Add with a session that no longer holds',  => {
  for (const from of ['card', 'book page', 'wishlist'] as const) {
    for (const why of ['deactivated account', 'expired session'] as const) {
      test(`@regression @e2e @cart ${why}: add from the ${from} asks to sign in`, async ({ page, context, shop, browserName }) => {
        const account = await shop.signedIn(page);
        const book = await shop.book;
        await page.request.post('/api/wishlist', { data: { bookId: book.id } });
        const button = await openAt(page, from, book.id, book.title);

        if (why === 'expired session') await context.clearCookies({ name: 'next-auth.session-token' });
        else expect((await shop.admin.patch(`/api/admin/users/${account.id}`, { data: { active: false } })).ok).toBe(true);

        const answered = page.waitForResponse((r) => r.url.endsWith('/api/cart') && r.request.method === 'POST');
        await button.click;
        await answered;
        await expectSignInAsked(page);

        // Nothing may land in a hidden guest cart, and the account cart stays as it was
        // Not looked at on webkit: it drops the new guest cookie here, so the read is always empty.
        if (browserName !== 'webkit') {
          const hidden = await page.evaluate(async  => (await fetch('/api/cart')).json);
          expect.soft(hidden, 'nothing added elsewhere').toEqual([]);
        }
        if (why === 'deactivated account') {
          await shop.admin.patch(`/api/admin/users/${account.id}`, { data: { active: true } });
        }
        await context.clearCookies;
        await apiSignIn(page.request, account.email, account.password);
        await page.goto('/');
        expect(await cartOf(page), 'account cart unchanged').toEqual([]);
      });
    }
  }
});
