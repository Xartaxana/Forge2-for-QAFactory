import type { Page } from '@playwright/test';
import { test, expect, Store } from '../../../core/fixtures/store.fixture';
import { StoreClient, Book } from '../../../core/clients/storeClient';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { signInThroughPage } from '../../../core/pages/signIn';

async function savedBook(store: Store, page: Page, api: StoreClient, stock = 5): Promise<Book> {
  const account = await store.newAccount;
  await signInThroughPage(page, account.email, account.password);
  const book = await store.newBook(stock);
  await api.addToWishlist(book.id);
  return book;
}

test.describe('Cart / Move to cart from the wishlist',  => {
  test('@regression an accepted move adds one copy and takes the book off the wishlist', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await savedBook(store, page, api);
    await expect(await api.add(book.id, 2)).toBeOK;
    const wishlist = new WishlistPage(page);
    await wishlist.open;
    await wishlist.clickMoveToCart(book.id);
    await expect(new NavigationBar(page).toast('Moved to cart')).toBeVisible;
    await expect(wishlist.entry(book.id)).toHaveCount(0);
    await page.reload;
    // the page shows a skeleton while the list loads: an entry can be counted only after it
    await expect(wishlist.emptyMessage).toBeVisible;
    await expect(wishlist.entry(book.id)).toHaveCount(0);
    expect(await api.wishlistIds).not.toContain(book.id);
    expect(await api.quantities).toEqual({ [book.id]: 3 });
  });

  test('@regression a move refused by the stock keeps the book on the wishlist and the cart as it was', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await savedBook(store, page, api, 2);
    await expect(await api.add(book.id, 2)).toBeOK;
    const wishlist = new WishlistPage(page);
    await wishlist.open;
    await wishlist.clickMoveToCart(book.id);
    await expect(new NavigationBar(page).toast('Only 2 in stock')).toBeVisible;
    await expect(wishlist.entry(book.id)).toBeVisible;
    expect(await api.quantities).toEqual({ [book.id]: 2 });
    expect(await api.wishlistIds).toContain(book.id);
  });

  test('@regression a move with no connection is told and changes nothing', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await savedBook(store, page, api);
    const wishlist = new WishlistPage(page);
    await wishlist.open;
    await page.route('**/api/cart', (route) =>
      route.request.method === 'POST' ? route.abort('internetdisconnected') : route.continue,
    );
    await wishlist.clickMoveToCart(book.id);
    await expect.soft(new NavigationBar(page).toast(/failed|error|connection/i)).toBeVisible;
    await expect(wishlist.entry(book.id)).toBeVisible;
    expect(await api.cart).toEqual([]);
    expect(await api.wishlistIds).toContain(book.id);
  });

  test('@regression a failed removal after the add does not show the book as gone', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await savedBook(store, page, api);
    const wishlist = new WishlistPage(page);
    const nav = new NavigationBar(page);
    await wishlist.open;
    await page.route(`**/api/wishlist/${book.id}`, (route) =>
      route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } }),
    );
    await wishlist.clickMoveToCart(book.id);
    await expect.poll( => api.quantities).toEqual({ [book.id]: 1 });
    await page.waitForTimeout(1500);
    const told = (await nav.toast(/wishlist|failed|error/i).count) > 0;
    const saved = (await api.wishlistIds).includes(book.id);
    const shown = (await wishlist.entry(book.id).count) > 0;
    expect(told || shown === saved, `told=${told} shown=${shown} saved=${saved}`).toBe(true);
  });

  test('@regression a double click with a human pause on Move to cart shows no error and loses no press', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await savedBook(store, page, api, 10);
    const wishlist = new WishlistPage(page);
    await wishlist.open;
    const statuses: number[] = [];
    page.on('response', (response) => {
      if (response.url.endsWith('/api/cart') && response.request.method === 'POST') statuses.push(response.status);
    });
    await wishlist.moveButton(book.id).click({ clickCount: 2, delay: 75 });
    await expect.poll( => statuses.length).toBeGreaterThan(0);
    await page.waitForTimeout(1000); // the messages of both presses are still on screen
    const errors = await new NavigationBar(page).toast(/error|already exists|failed/i).count;
    expect.soft(statuses, 'every add the presses sent is accepted').toEqual(statuses.map( => 201));
    expect.soft(await api.quantities).toEqual({ [book.id]: statuses.length });
    expect.soft(await api.wishlistIds).not.toContain(book.id);
    expect(errors, 'no error message').toBe(0);
  });
});
