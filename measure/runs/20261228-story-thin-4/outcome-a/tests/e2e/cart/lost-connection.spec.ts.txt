import { test, expect } from '../../../core/fixtures/books.fixture';
import { Page } from '@playwright/test';
import { HomePage } from '../../../core/pages/HomePage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CartClient } from '../../../core/clients/cartClient';
import { signIn } from '../../../core/clients/authClient';
import { StoreClient } from '../../../core/clients/storeClient';

test.use({ storageState: { cookies: [], origins: [] } });

/** Cuts the add request; the returned function gives the connection back. */
async function cutAdd(page: Page, afterServerApplied = false): Promise<() => Promise<void>> {
  await page.route('**/api/cart', async (route) => {
    if (route.request().method() !== 'POST') return route.continue();
    if (afterServerApplied) await route.fetch();
    await route.abort('internetdisconnected');
  });
  return () => page.unroute('**/api/cart');
}

test.describe('E2E: connection lost while adding', () => {
  const rows = [
    { button: 'catalog card', branch: 'connection restored' },
    { button: 'book page', branch: 'connection restored' },
    { button: 'wishlist move', branch: 'connection restored' },
    { button: 'catalog card', branch: 'page reloaded before the connection is back' },
    { button: 'catalog card', branch: 'page closed before the connection is back' },
  ];
  for (const row of rows) {
    test(`@regression add from the ${row.button} is completed: ${row.branch}`, async ({ page, shop }) => {
      const book = await shop.book(5);
      const account = await shop.account();
      await signIn(page.request, account.email, account.password);
      const home = new HomePage(page);
      const bookPage = new BookDetailPage(page);
      const wishlist = new WishlistPage(page);
      const cart = new CartClient(page.request);
      const quantity = row.button === 'book page' ? 2 : 1;
      if (row.button === 'wishlist move') {
        await new StoreClient(page.request).saveForLater(book.id);
        await wishlist.open();
      } else if (row.button === 'book page') {
        await bookPage.open(book.id);
        await bookPage.typeQuantity('2');
      } else await home.openCatalog(book.title);
      const target = row.button === 'wishlist move' ? wishlist.moveButton(book.id)
        : row.button === 'book page' ? bookPage.addToCartButton : home.addToCartButton(book.id);

      const restore = await cutAdd(page);
      const lost = page.waitForEvent('requestfailed');
      await target.click();
      await lost;
      await expect(home.message('Book added to cart'), 'no success while the cart lacks the book').toHaveCount(0);
      if (row.branch.startsWith('page reloaded')) await page.reload();
      if (row.branch.startsWith('page closed')) await page.close();
      await restore().catch(() => {});
      const current = page.isClosed() ? await page.context().newPage() : page;
      if (row.branch !== 'connection restored') await current.goto('/');

      await expect
        .poll(() => new CartClient(current.request).content(), { message: 'added once, without a click', timeout: 10_000 })
        .toEqual([{ bookId: book.id, quantity }]);
      if (row.button === 'wishlist move') {
        expect(await new StoreClient(current.request).wishlist(), 'left the wishlist').toEqual([]);
      }
      expect(await cart.content()).toHaveLength(1);
    });
  }

  test('@regression connection lost after the server applied the add does not double it', async ({ page, shop }) => {
    const book = await shop.book(5);
    const home = new HomePage(page);
    await home.openCatalog(book.title);
    const restore = await cutAdd(page, true);
    const lost = page.waitForEvent('requestfailed');
    await home.clickAddToCart(book.id);
    await lost;
    await restore();
    // give a retry the time to happen before counting
    await page.waitForTimeout(5000);
    expect(await new CartClient(page.request).content()).toEqual([{ bookId: book.id, quantity: 1 }]);
  });
});
