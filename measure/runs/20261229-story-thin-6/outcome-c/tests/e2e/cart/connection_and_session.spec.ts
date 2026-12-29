import { test, expect, signInOnPage, Account } from '../../../core/fixtures/shop.fixture';
import { ShopApi, Book } from '../../../core/clients/shopApi';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { HomePage } from '../../../core/pages/HomePage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { Locator, Page } from '@playwright/test';

const places = ['catalog card', 'book page', 'wishlist'] as const;
type Place = (typeof places)[number];

/** Signs in, opens the place and returns its add control. */
async function openControl(page: Page, place: Place, book: Book, account: Account): Promise<Locator> {
  await signInOnPage(page, account);
  if (place === 'catalog card') {
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    return catalog.addButton(book.id);
  }
  if (place === 'book page') {
    const bookPage = new BookDetailPage(page);
    await bookPage.open(book.id);
    await bookPage.addToCartButton.waitFor();
    return bookPage.addToCartButton;
  }
  await new ShopApi(page.request).saveToWishlist(book.id);
  const wishlist = new WishlistPage(page);
  await wishlist.open();
  await wishlist.moveToCartButton(book.id).waitFor();
  return wishlist.moveToCartButton(book.id);
}

/** Cuts POST /api/cart before it is sent, until the returned function restores the connection. */
async function cutAdds(page: Page): Promise<() => Promise<void>> {
  await page.route('**/api/cart', (route) =>
    route.request().method() === 'POST' ? route.abort('internetdisconnected') : route.continue(),
  );
  return () => page.unroute('**/api/cart');
}

test.describe('E2E: the connection drops during an add', () => {
  for (const place of places) {
    for (const back of ['at once', 'after a reload', 'on the next visit'] as const) {
      test(`@regression a dropped add completes by itself: ${place}, connection back ${back}`, async ({ page, newBook, newUser }) => {
        const book = await newBook(9, 10);
        const button = await openControl(page, place, book, await newUser());
        const restore = await cutAdds(page);
        const dropped = page.waitForEvent('requestfailed', (r) => r.method() === 'POST' && r.url().endsWith('/api/cart'));
        await button.click();
        await dropped;

        await restore();
        let current = page;
        if (back === 'after a reload') await page.reload();
        if (back === 'on the next visit') {
          current = await page.context().newPage();
          await page.close();
          await current.goto('/');
        }

        await expect
          .poll(() => new ShopApi(current.request).quantityOf(book.id), { message: 'the book is in the cart once', timeout: 15_000 })
          .toBe(1);
      });
    }

    test(`@regression a dropped add says so and shows no success: ${place}`, async ({ page, newBook, newUser }) => {
      const book = await newBook(9, 10);
      const button = await openControl(page, place, book, await newUser());
      await cutAdds(page);
      const dropped = page.waitForEvent('requestfailed', (r) => r.method() === 'POST' && r.url().endsWith('/api/cart'));
      await button.click();
      await dropped;

      const nav = new NavigationBar(page);
      await expect(nav.notifications.filter({ hasText: /fail|connection|offline|try again/i }), 'a readable message').toBeVisible();
      // counted at once: a waiting assertion would pass after a success message had faded
      expect(await nav.notifications.filter({ hasText: /added|moved/i }).count(), 'no success message').toBe(0);
    });
  }
});

test.describe('E2E: the answer to an add is lost', () => {
  for (const place of places) {
    test(`@regression an add whose answer is lost is shown as one copy: ${place}`, async ({ page, newBook, newUser }) => {
      const book = await newBook(9, 10);
      const button = await openControl(page, place, book, await newUser());
      // the server accepts the add, the browser never gets the answer
      await page.route('**/api/cart', async (route) => {
        if (route.request().method() !== 'POST') return route.continue();
        await route.fetch();
        await route.abort('internetdisconnected');
      });
      const dropped = page.waitForEvent('requestfailed', (r) => r.method() === 'POST' && r.url().endsWith('/api/cart'));
      await button.click();
      await dropped;
      await page.unroute('**/api/cart');

      const api = new ShopApi(page.request);
      expect(await api.quantityOf(book.id), 'exactly 1 copy in the cart').toBe(1);
      await expect.soft(new NavigationBar(page).cartBadge, 'the icon agrees with the cart').toHaveText('1');
      if (place === 'wishlist') {
        await page.reload();
        await expect(new WishlistPage(page).row(book.id), 'the moved book left the wishlist').toHaveCount(0);
      }
    });
  }
});

test.describe('E2E: an add after the session ended', () => {
  for (const place of places) {
    for (const end of ['sign-out in another tab', 'expired session'] as const) {
      test(`@regression an add after the session ended asks to sign in: ${place}, ${end}`, async ({ page, context, newBook, newUser }) => {
        const book = await newBook(2, 9);
        const button = await openControl(page, place, book, await newUser());
        if (end === 'sign-out in another tab') {
          const other = await context.newPage();
          await other.goto('/');
          await new HomePage(other).clickLogoutButton();
          await expect(new HomePage(other).navLoginButton).toBeVisible();
          await page.bringToFront();
        } else {
          await context.clearCookies({ name: /session-token/ });
        }

        const answer = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/api/cart'));
        await button.click().catch(() => undefined);
        await Promise.race([answer, page.waitForURL(/\/login/)]);

        const nav = new NavigationBar(page);
        const askedToSignIn = nav.notifications.filter({ hasText: /sign in|log ?in|session/i }).or(page.getByTestId('login-form'));
        // whatever the page says first, then judged at once so that a fading success message is not missed
        await expect(nav.notifications.or(page.getByTestId('login-form')).first()).toBeVisible();
        const successes = await nav.notifications.filter({ hasText: /added|moved/i }).count();
        await expect.soft(askedToSignIn.first(), 'the shopper is asked to sign in').toBeVisible();
        expect.soft(successes, 'no success message').toBe(0);
        expect(await new ShopApi(page.request).quantityOf(book.id), 'the book is not in a guest cart').toBe(0);
      });
    }
  }
});
