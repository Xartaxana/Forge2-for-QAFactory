import { Page, Route, request } from '@playwright/test';
import { test, expect } from '../../../core/fixtures/shop.fixture';
import { Account, Book, ShopApi, ShopData } from '../../../core/clients/shopApi';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CartPage } from '../../../core/pages/CartPage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { browserApi, signInFromNavbar, openAsGuest, settle } from '../../../core/utils/cartUi';

type Way = 'card' | 'book page' | 'wishlist';
const WAYS: Way[] = ['card', 'book page', 'wishlist'];

/** Opens the screen of one way in and returns the button that adds the book. */
async function openWay(page: Page, way: Way, book: Book) {
  if (way === 'card') {
    const catalog = new CatalogPage(page);
    await catalog.findBook(book.id, book.title);
    return catalog.addButton(book.id);
  }
  if (way === 'book page') {
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    return detail.addButton;
  }
  await browserApi(page).saveToWishlist(book.id);
  const wishlist = new WishlistPage(page);
  await wishlist.open();
  return wishlist.moveButton(book.id);
}

async function signedInShopper(page: Page, shop: ShopData): Promise<Account> {
  const account = await shop.account();
  await signInFromNavbar(page, account);
  return account;
}

const postOnly = (handler: (route: Route) => Promise<void>) => (route: Route) =>
  route.request().method() === 'POST' ? handler(route) : route.continue();

test.describe('E2E: refused and failed adds', () => {
  test('@regression @e2e a sold-out book cannot be added from any screen', async ({ page, shop }) => {
    await signedInShopper(page, shop);
    const book = await shop.book({ stockQuantity: 0 });
    for (const way of ['card', 'book page'] as const) {
      const button = await openWay(page, way, book);
      await expect.soft(button, `${way}: says Out of Stock`).toHaveText('Out of Stock');
      await expect.soft(button, `${way}: disabled`).toBeDisabled();
    }
    await browserApi(page).saveToWishlist(book.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await expect.soft(wishlist.outOfStock(book.id), 'wishlist: says out of stock').toBeVisible();
    const move = wishlist.moveButton(book.id);
    if (await move.count()) await expect.soft(move, 'wishlist: disabled').toBeDisabled();
    expect(await browserApi(page).quantities()).toEqual([]);
  });

  for (const way of WAYS) {
    test(`@regression @e2e a refused add explains itself and changes nothing (${way})`, async ({ page, shop }) => {
      await signedInShopper(page, shop);
      const api = browserApi(page);
      const nav = new NavigationBar(page);
      const book = await shop.book({ stockQuantity: 1 });
      await api.addOk(book, 1);
      const button = await openWay(page, way, book);
      await button.click();
      const reason = nav.errorToasts.filter({ hasText: /in stock/i });
      await expect(reason, 'the reason is shown').toBeVisible();
      // A wait that no event ends: long enough to read a one-line message
      await page.waitForTimeout(2000);
      await expect.soft(reason, 'still readable after 2 s').toBeVisible();
      expect.soft(await nav.successToasts.count(), 'no success').toBe(0);
      if (way === 'wishlist') await expect.soft(new WishlistPage(page).item(book.id), 'stays saved').toBeVisible();
      expect(await api.quantities(), 'cart unchanged').toEqual([[book.id, 1]]);
    });

    test(`@regression @e2e a server error on add is reported and retry works (${way})`, async ({ page, shop }) => {
      await signedInShopper(page, shop);
      const api = browserApi(page);
      const nav = new NavigationBar(page);
      const book = await shop.book();
      const button = await openWay(page, way, book);
      await page.route('**/api/cart', postOnly((r) => r.fulfill({ status: 500, json: { error: 'Internal error', code: 'INTERNAL' } })));
      await button.click();
      await expect(nav.errorToasts.first(), 'error message').toBeVisible();
      expect.soft(await nav.successToasts.count()).toBe(0);
      await expect.soft(nav.cartBadge, 'badge unchanged').toHaveCount(0);
      expect.soft(await api.quantities(), 'cart unchanged').toEqual([]);
      if (way === 'wishlist') await expect.soft(new WishlistPage(page).item(book.id), 'stays saved').toBeVisible();
      await page.unroute('**/api/cart');
      await button.click();
      await expect(nav.cartBadge).toHaveText('1');
      expect(await api.quantities(), 'retry adds once').toEqual([[book.id, 1]]);
    });
  }

  for (const way of [...WAYS, 'sign-in merge'] as const) {
    for (const lost of ['request', 'reply'] as const) {
      test(`@regression @e2e an add completes after a dropped connection (${way}, ${lost} lost)`, async ({ page, shop }) => {
        const api = browserApi(page);
        const book = await shop.book();
        const quantity = way === 'book page' || way === 'sign-in merge' ? 2 : 1;
        const drop = async (route: Route) => {
          if (lost === 'reply') await route.fetch();
          await route.abort('connectionreset');
        };
        let dropped = false;
        const once = async (route: Route) => {
          if (dropped || route.request().method() !== 'POST') return route.continue();
          dropped = true;
          await drop(route);
        };
        if (way === 'sign-in merge') {
          const account = await shop.account();
          await openAsGuest(page);
          await api.addOk(book, quantity);
          await page.route('**/api/cart/merge', once);
          await page.reload();
          await new LoginPage(page).login(account.email, account.password);
          await expect(new NavigationBar(page).logoutButton).toBeVisible();
        } else {
          await signedInShopper(page, shop);
          const button = await openWay(page, way, book);
          if (way === 'book page') await new BookDetailPage(page).typeQuantity(String(quantity));
          await page.route('**/api/cart', once);
          await button.click();
        }
        await expect.poll(() => dropped, { message: 'the connection was cut' }).toBe(true);
        await expect.poll(() => api.quantities(), { message: 'completed without adding again', timeout: 15_000 })
          .toEqual([[book.id, quantity]]);
        // A second add may arrive late: the cart must still hold it once after a wait
        await settle(page);
        expect(await api.quantities(), 'still once after a wait').toEqual([[book.id, quantity]]);
      });
    }
  }

  for (const way of WAYS) {
    for (const how of ['signed out in another tab', 'session expired'] as const) {
      test(`@regression @e2e an add after the session ended asks to sign in (${way}, ${how})`, async ({ page, shop }) => {
        await signedInShopper(page, shop);
        const book = await shop.book();
        const button = await openWay(page, way, book);
        const nav = new NavigationBar(page);
        if (how === 'session expired') {
          await page.context().clearCookies();
        } else {
          const tab = await page.context().newPage();
          await tab.goto('/');
          await new NavigationBar(tab).logoutButton.click();
          await expect(new NavigationBar(tab).loginButton).toBeVisible();
          await tab.close();
        }
        await button.click();
        const form = new LoginPage(page).form;
        await expect(nav.toasts.first().or(form).first(), 'the add got an answer on screen').toBeVisible();
        expect.soft(await nav.successToasts.filter({ hasText: /cart/i }).count(), 'no success message').toBe(0);
        await expect(form, 'asked to sign in').toBeVisible();
      });
    }

    test(`@regression @e2e a deactivated account's add does not succeed as a guest (${way})`, async ({ page, shop }) => {
      const account = await signedInShopper(page, shop);
      const book = await shop.book();
      const button = await openWay(page, way, book);
      await shop.deactivate(account);
      const answer = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST', { timeout: 5_000 }).catch(() => null);
      await button.click();
      await answer;
      // the message follows the answer
      await page.waitForTimeout(500);
      expect.soft(await new NavigationBar(page).successToasts.filter({ hasText: /cart/i }).count(), 'no success message').toBe(0);
      expect.soft(await browserApi(page).quantities(), 'book in no guest cart').toEqual([]);
      await shop.setActive(account, true);
      const fresh = await ShopApi.signedIn(account);
      expect(await fresh.quantities(), 'account cart unchanged').toEqual([]);
    });
  }

  test('@regression @e2e a cart that cannot be loaded is not shown as empty', async ({ page, shop }) => {
    const api = browserApi(page);
    await openAsGuest(page);
    await api.addOk(await shop.book());
    await page.route('**/api/cart', (r) => r.fulfill({ status: 500, json: { error: 'Internal error', code: 'INTERNAL' } }));
    const cart = new CartPage(page);
    // Not cart.open(): the page's root need not render when the cart did not load
    await page.goto('/cart');
    await expect.soft(page.getByRole('main'), 'the page itself says it could not load')
      .toContainText(/(could not|couldn.t|failed to|unable to|cannot|can.t) (be )?load/i);
    await expect.soft(cart.emptyMessage, 'does not say the cart is empty').toHaveCount(0);
  });

  for (const fault of ['answered 500', 'connection dropped'] as const) {
    test(`@regression @e2e Move to cart does not report a half-done move as done (wishlist removal ${fault})`, async ({ page, shop }) => {
      await signedInShopper(page, shop);
      const api = browserApi(page);
      const nav = new NavigationBar(page);
      const book = await shop.book();
      await openWay(page, 'wishlist', book);
      const wishlist = new WishlistPage(page);
      let failed = 0;
      await page.route(`**/api/wishlist/${book.id}`, (route) => {
        if (route.request().method() !== 'DELETE' || failed) return route.continue();
        failed++;
        return fault === 'answered 500'
          ? route.fulfill({ status: 500, json: { error: 'Internal error', code: 'INTERNAL' } })
          : route.abort('connectionreset');
      });
      await wishlist.moveButton(book.id).click();
      await expect.poll(() => failed, { message: 'the removal was failed' }).toBe(1);
      await expect.poll(() => api.quantities(), { message: 'the book is in the cart' }).toEqual([[book.id, 1]]);
      await settle(page);
      const succeeded = await nav.successToasts.filter({ hasText: /moved to cart/i }).count();
      const reported = await nav.errorToasts.count();
      await page.reload();
      await page.getByTestId('wishlist-page').waitFor();
      await settle(page);
      // A product that finishes the removal by itself passes; a book still saved must have been reported
      if (await wishlist.item(book.id).count()) {
        expect.soft(succeeded, 'no success message for a book still on the wishlist').toBe(0);
        expect(reported, 'the failure is told').toBeGreaterThan(0);
      }
    });
  }

  for (const { way, held } of [
    { way: 'card', held: 0 }, { way: 'card', held: 5_000 },
    { way: 'book page', held: 0 }, { way: 'book page', held: 5_000 },
  ] as const) {
    test(`@regression @e2e a first visitor's add is kept (${way}, first cart answer ${held ? 'late' : 'at once'})`, async ({ page, shop }) => {
      const book = await shop.book();
      const anonymous = await request.newContext();
      let answered = false;
      let first = true;
      await page.route('**/api/cart', async (route) => {
        if (route.request().method() !== 'GET' || !first) return route.continue();
        first = false;
        // The server answers now; the browser receives the answer, cookie included, `held` ms later
        const response = await anonymous.fetch(route.request());
        await new Promise((r) => setTimeout(r, held));
        await route.fulfill({ response });
        answered = true;
      });
      let button;
      if (way === 'card') {
        await page.goto(`/?query=${encodeURIComponent(book.title)}`);
        button = new CatalogPage(page).addButton(book.id);
      } else {
        const detail = new BookDetailPage(page);
        await detail.open(book.id);
        button = detail.addButton;
      }
      if (!held) await expect.poll(() => answered).toBe(true);
      const added = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST', { timeout: 15_000 });
      await button.click();
      expect((await added).status(), 'the add was accepted').toBe(201);
      await expect.poll(() => answered, { timeout: 10_000 }).toBe(true);
      await settle(page);
      await anonymous.dispose();
      expect(await browserApi(page).quantities(), 'the book is in the cart').toEqual([[book.id, 1]]);
    });
  }

  for (const toast of ['success', 'refusal'] as const) {
    test(`@regression @e2e a notice leaves the Cart link and its counter uncovered on a phone (${toast})`, async ({ page, shop }) => {
      await page.setViewportSize({ width: 375, height: 800 });
      const api = browserApi(page);
      const nav = new NavigationBar(page);
      const book = await shop.book({ stockQuantity: toast === 'success' ? 5 : 1 });
      await openAsGuest(page);
      if (toast === 'refusal') await api.addOk(book, 1);
      // The card, not the book page: there the refusal leaves the screen too soon to measure (its own test)
      const catalog = new CatalogPage(page);
      await catalog.findBook(book.id, book.title);
      await catalog.addButton(book.id).click();
      const notice = (toast === 'success' ? nav.successToasts : nav.errorToasts).first();
      await expect(notice).toBeVisible();
      await expect(nav.cartBadge).toHaveText('1');
      await page.waitForTimeout(700); // the slide-in ends
      const n = (await notice.boundingBox())!;
      for (const [name, target] of [['Cart link', nav.cartButton], ['cart counter', nav.cartBadge]] as const) {
        const t = (await target.boundingBox())!;
        const overlaps = n.x < t.x + t.width && t.x < n.x + n.width && n.y < t.y + t.height && t.y < n.y + n.height;
        expect.soft(overlaps, `${name} under the notice`).toBe(false);
      }
    });
  }
});
