import { test, expect, cartOf, quantities, addViaBrowser } from '../../../core/fixtures/cart.fixture';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import type { Page } from '@playwright/test';

const savedIds = async (page: Page): Promise<number[]> =>
  (await (await page.request.get('/api/wishlist')).json).map((entry: { book: { id: number } }) => entry.book.id);

test.describe('E2E: Wishlist Move to cart',  => {
  let bookId: number;
  let wishlist: WishlistPage;

  test.beforeEach(async ({ page, shop }) => {
    await shop.signedIn(page);
    bookId = (await shop.book).id;
    expect((await page.request.post('/api/wishlist', { data: { bookId } })).ok).toBe(true);
    wishlist = new WishlistPage(page);
    await wishlist.open;
  });

  test('@smoke @regression @e2e @cart @wishlist moves one copy to the cart', async ({ page }) => {
    await wishlist.moveButton(bookId).click;
    await expect(wishlist.toast('Moved to cart')).toBeVisible;
    await expect(wishlist.item(bookId)).toBeHidden;
    await expect(wishlist.cartBadge).toHaveText('1');
    expect(quantities(await cartOf(page))).toEqual({ [bookId]: 1 });
    expect(await savedIds(page)).toEqual([]);
  });

  test('@regression @e2e @cart @wishlist does not claim a full move when the book stays saved', async ({ page }) => {
    // Substituted side: the wishlist removal answers 500
    await page.route(`**/api/wishlist/${bookId}`, (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    await wishlist.moveButton(bookId).click;
    await expect(wishlist.toasts.first).toBeVisible;
    expect(await savedIds(page)).toEqual([bookId]);
    const told = await wishlist.toasts.allInnerTexts;
    const stillShown = await wishlist.item(bookId).isVisible;
    expect(stillShown || told.some((t) => /fail|could not|still/i.test(t)), `shopper sees only: ${told}`).toBe(true);
  });

  for (const failure of ['lost network', 'server error 500'] as const) {
    test(`@regression @e2e @cart @wishlist says so when the move fails (${failure})`, async ({ page }) => {
      const pageErrors: string[] = [];
      page.on('pageerror', (error) => pageErrors.push(error.message));
      // Substituted side: the cart request
      await page.route('**/api/cart', (route) => {
        if (route.request.method !== 'POST') return route.continue;
        return failure === 'lost network'
          ? route.abort('internetdisconnected')
          : route.fulfill({ status: 500, json: { error: 'Internal server error' } });
      });
      await wishlist.moveButton(bookId).click;
      await expect.soft(wishlist.toast(/fail|error/i), 'a readable error').toBeVisible;
      expect.soft(pageErrors, 'no uncaught page error').toEqual([]);
      await expect(wishlist.item(bookId)).toBeVisible;
      expect(await cartOf(page)).toEqual([]);
    });
  }

  test('@regression @e2e @cart @wishlist a line at 999 takes no more copies through Move to cart', async ({ page, shop }) => {
    const book = await shop.book({ stockQuantity: 1500 });
    expect((await page.request.post('/api/wishlist', { data: { bookId: book.id } })).ok).toBe(true);
    await addViaBrowser(page, book.id, 999);
    await wishlist.open;
    await wishlist.moveButton(book.id).click;
    await expect(wishlist.toasts.first).toBeVisible;
    expect.soft(await wishlist.toasts.allInnerTexts).not.toContainEqual(expect.stringMatching(/moved to cart/i));
    expect.soft(await savedIds(page), 'a refused book stays saved').toContain(book.id);
    expect(quantities(await cartOf(page))).toEqual({ [book.id]: 999 });
  });
});
