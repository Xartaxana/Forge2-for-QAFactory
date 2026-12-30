import { Page } from '@playwright/test';
import { test, expect } from '../../../core/fixtures/shop.fixture';
import { Book } from '../../../core/clients/shopApi';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CartPage } from '../../../core/pages/CartPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { browserApi, signInFromNavbar, settle } from '../../../core/utils/cartUi';

/** Delays one method of one route, the double for a slow connection. */
async function slow(page: Page, url: string, method: string): Promise<void> {
  await page.route(url, async (route) => {
    if (route.request().method() === method) await new Promise((r) => setTimeout(r, 2000));
    await route.continue();
  });
}

test.describe('E2E: ways a book gets into the cart', () => {
  for (const role of ['guest', 'user'] as const) {
  test(`@regression @e2e card adds that book once from every catalog view (${role})`, async ({ page, shop }) => {
    if (role === 'user') await signInFromNavbar(page, await shop.account());
    const catalog = new CatalogPage(page);
    const nav = new NavigationBar(page);
    const api = browserApi(page);
    test.setTimeout(90_000);
    const views: [string, () => Promise<void>][] = [
      ['list', async () => {}],
      ['category', async () => { await catalog.categoryChip('fantasy').click(); await expect(page).toHaveURL(/category=fantasy/); }],
      ['search', async () => { await catalog.search('the'); await expect(page).toHaveURL(/query=the/); }],
      ['filter and sort', async () => {
        await catalog.maxPriceFilter.fill('12');
        await catalog.applyFilters.click();
        await catalog.sortSelect.selectOption('price_desc');
        await expect(page).toHaveURL(/sort=price_desc/);
      }],
      ['page 2', async () => { await catalog.nextPage.click(); await expect(page).toHaveURL(/page=2/); }],
    ];
    let count = 0;
    for (const [view, go] of views) {
      await catalog.open();
      await go();
      await expect(catalog.loading).toHaveCount(0);
      await expect(catalog.grid).toBeVisible();
      // The stand's fixed catalog: take the first card of this view not yet in the cart
      const inCart = (await api.lines()).map((l) => `add-to-cart-button-${l.bookId}`);
      const ids = await catalog.enabledAddButtons.evaluateAll((els) => els.map((e) => e.getAttribute('data-testid')!));
      const testId = ids.find((t) => !inCart.includes(t))!;
      const bookId = Number(testId.split('-').pop());
      await catalog.addButton(bookId).click();
      count++;
      await expect.soft(nav.successToasts.first(), `${view}: confirmation`).toBeVisible();
      await expect.soft(nav.cartBadge, `${view}: badge`).toHaveText(String(count));
      await expect.poll(async () => (await api.lines()).find((l) => l.bookId === bookId)?.quantity,
        { message: `${view}: the very book, quantity 1` }).toBe(1);
    }
  });
  }

  for (const { name, params } of [
    { name: 'category', params: '/?category=fantasy' },
    { name: 'page 2', params: '/?page=2' },
    { name: 'search, filter and sort', params: '/?query=the&maxPrice=50&sort=price_desc' },
  ]) {
    test(`@regression @e2e adding keeps the shopper's place in the catalog (${name})`, async ({ page }) => {
      const catalog = new CatalogPage(page);
      await page.goto(params);
      await catalog.grid.waitFor();
      await settle(page);
      const before = page.url();
      const listed = () => catalog.listedAddButtons.evaluateAll((els) => els.map((e) => e.getAttribute('data-testid')));
      const books = await listed();
      await catalog.enabledAddButtons.first().click();
      await expect(new NavigationBar(page).cartBadge).toHaveText('1');
      await settle(page);
      expect.soft(page.url(), 'category, page, search, filters and sort stay').toBe(before);
      expect(await listed(), 'the same books stay listed, in the same order').toEqual(books);
    });
  }

  for (const role of ['guest', 'user'] as const) {
    test(`@regression @e2e book page adds the chosen quantity with price and subtotal (${role})`, async ({ page, shop }) => {
      if (role === 'user') await signInFromNavbar(page, await shop.account());
      const detail = new BookDetailPage(page);
      const nav = new NavigationBar(page);
      const api = browserApi(page);
      const [one, three] = [await shop.book({ price: 19.99 }), await shop.book({ price: 0.1 })];
      await detail.open(one.id);
      await detail.addButton.click();
      await expect(nav.successToasts.first(), 'confirmation').toBeVisible();
      await expect(nav.cartBadge).toHaveText('1');
      await detail.open(three.id);
      await detail.typeQuantity('3');
      await detail.addButton.click();
      await expect(nav.cartBadge, 'badge without reload').toHaveText('4');
      expect(await api.quantities()).toEqual([[one.id, 1], [three.id, 3]]);
      const cart = new CartPage(page);
      await cart.open();
      for (const line of await api.lines()) {
        const expected = line.bookId === one.id ? ['$19.99', '$19.99'] : ['$0.10', '$0.30'];
        await expect.soft(cart.line(line.id), 'price per copy').toContainText(`${expected[0]} each`);
        await expect.soft(cart.subtotal(line.id), 'subtotal').toContainText(expected[1]);
      }
    });
  }

  test('@regression @e2e Move to cart moves one copy', async ({ page, shop }) => {
    await signInFromNavbar(page, await shop.account());
    const api = browserApi(page);
    const book = await shop.book();
    await api.saveToWishlist(book.id);
    const wishlist = new WishlistPage(page);
    const nav = new NavigationBar(page);
    await wishlist.open();
    await wishlist.moveButton(book.id).click();
    await expect(nav.successToasts.filter({ hasText: /cart/i }), 'confirmation').toBeVisible();
    await expect(nav.cartBadge).toHaveText('1');
    await expect(wishlist.item(book.id), 'left the wishlist').toHaveCount(0);
    await page.reload();
    await expect(wishlist.item(book.id)).toHaveCount(0);
    expect(await api.quantities()).toEqual([[book.id, 1]]);
  });

  test('@regression @e2e adds by different ways make one line that can be removed and added again', async ({ page, shop }) => {
    await signInFromNavbar(page, await shop.account());
    const api = browserApi(page);
    const book = await shop.book();
    const catalog = new CatalogPage(page);
    const detail = new BookDetailPage(page);
    const nav = new NavigationBar(page);
    await catalog.findBook(book.id, book.title);
    await catalog.addButton(book.id).click();
    await expect(nav.cartBadge).toHaveText('1');
    await detail.open(book.id);
    await detail.typeQuantity('2');
    await detail.addButton.click();
    await expect(nav.cartBadge).toHaveText('3');
    await api.saveToWishlist(book.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await wishlist.moveButton(book.id).click();
    await expect(nav.cartBadge, 'badge on the wishlist page').toHaveText('4');
    expect(await api.quantities(), 'one line with 4').toEqual([[book.id, 4]]);
    await catalog.open();
    await expect(nav.cartBadge, 'badge on the home page').toHaveText('4');
    const cart = new CartPage(page);
    await cart.open();
    await cart.removeButton((await api.lines())[0].id).click();
    await expect(cart.emptyMessage).toBeVisible();
    await expect(nav.cartBadge).toHaveCount(0);
    await catalog.findBook(book.id, book.title);
    await catalog.addButton(book.id).click();
    await expect(nav.cartBadge).toHaveText('1');
    expect(await api.quantities(), 'added again with 1').toEqual([[book.id, 1]]);
  });

  for (const delay of ['slow', 'fast'] as const) {
    test(`@regression @e2e double press on Move to cart adds one copy (${delay})`, async ({ page, shop }) => {
      await signInFromNavbar(page, await shop.account());
      const api = browserApi(page);
      const book = await shop.book();
      await api.saveToWishlist(book.id);
      const wishlist = new WishlistPage(page);
      const nav = new NavigationBar(page);
      await wishlist.open();
      if (delay === 'slow') await slow(page, '**/api/cart', 'POST');
      await wishlist.moveButton(book.id).click({ clickCount: 2, delay: 75 });
      await expect(wishlist.item(book.id), 'left the wishlist').toHaveCount(0, { timeout: 10_000 });
      await settle(page);
      expect.soft(await api.quantities(), 'one copy').toEqual([[book.id, 1]]);
      expect(await nav.errorToasts.count(), 'no error for the second press').toBe(0);
    });
  }

  for (const where of ['card', 'book page'] as const) {
    test(`@regression @e2e two clicks on Add to Cart are two copies (${where})`, async ({ page, shop }) => {
      const api = browserApi(page);
      const book = await shop.book();
      const catalog = new CatalogPage(page);
      const detail = new BookDetailPage(page);
      if (where === 'card') await catalog.findBook(book.id, book.title);
      else await detail.open(book.id);
      const button = where === 'card' ? catalog.addButton(book.id) : detail.addButton;
      await button.click({ clickCount: 2, delay: 75 });
      await expect.poll(async () => (await api.quantities())[0]?.[1], { message: 'fast double click: 2 copies' }).toBe(2);
      await settle(page);
      expect((await api.quantities())[0]?.[1], 'fast: nothing beyond the clicks, after a wait').toBe(2);
      await api.clear();
      await slow(page, '**/api/cart', 'POST');
      await button.click();
      // The second click waits for the button to take it
      await button.click();
      await expect.poll(async () => (await api.quantities())[0]?.[1], { message: 'slow: 2 copies', timeout: 10_000 }).toBe(2);
      await settle(page);
      expect((await api.quantities())[0]?.[1], 'slow: nothing beyond the clicks, after a wait').toBe(2);
    });
  }

  test('@regression @e2e a double click on Remove removes one line with no error', async ({ page, shop }) => {
    const api = browserApi(page);
    const [a, b]: Book[] = [await shop.book(), await shop.book()];
    const first = await api.addOk(a);
    await api.addOk(b);
    const cart = new CartPage(page);
    const nav = new NavigationBar(page);
    await cart.open();
    await slow(page, '**/api/cart/*', 'DELETE');
    await cart.removeButton(first.id).click({ clickCount: 2, delay: 75 });
    await expect(cart.line(first.id)).toHaveCount(0, { timeout: 10_000 });
    await page.waitForTimeout(1000); // the second answer; its toast lives 4 s
    expect.soft(await api.quantities(), 'that line only').toEqual([[b.id, 1]]);
    expect(await nav.errorToasts.count(), 'the second press shows no error').toBe(0);
  });
});
