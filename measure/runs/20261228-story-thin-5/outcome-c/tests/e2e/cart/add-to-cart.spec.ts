import { Locator, Page } from '@playwright/test';
import { NewBook, ShopApi } from '../../../core/api/ShopApi';
import { expect, test } from '../../../core/fixtures/shop.fixture';
import { BookPage } from '../../../core/pages/BookPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { HomePage } from '../../../core/pages/HomePage';
import { ToastList } from '../../../core/pages/ToastList';
import { WishlistPage } from '../../../core/pages/WishlistPage';

test.use({ storageState: { cookies: [], origins: [] } });

const ways = ['product page', 'card', 'wishlist'] as const;
type Way = (typeof ways)[number];

test('@regression @smoke   add from the product page with the default and a typed quantity', async ({ page, shop }) => {
  const [one, two] = [await shop.createBook('pdp one', 10), await shop.createBook('pdp two', 10)];
  const [bookPage, home, toasts, cart] = [new BookPage(page), new HomePage(page), new ToastList(page), new ShopApi(page.request)];
  await bookPage.open(one.id);
  await bookPage.add();
  await expect(toasts.message('Book added to cart')).toBeVisible();
  await expect(home.cartCountBadge).toHaveText('1');
  await bookPage.open(two.id);
  await bookPage.typeQuantity('3');
  await bookPage.add();
  await expect(toasts.message('3 copies added to cart')).toBeVisible();
  await expect(home.cartCountBadge).toHaveText('4');
  expect([await cart.quantityOf(one.id), await cart.quantityOf(two.id)]).toEqual([1, 3]);
});

// One value per class: zero, negative, fraction, not a number
for (const value of ['0', '-1', '1.5', 'abc']) {
  test(`@regression  product page rejects quantity "${value}"`, async ({ page, shop }) => {
    const book = await shop.createBook('bad entry', 20);
    const [bookPage, toasts, cart] = [new BookPage(page), new ToastList(page), new ShopApi(page.request)];
    await bookPage.open(book.id);
    await bookPage.typeQuantity(value);
    const before = (await page.locator('body').innerText()).split('\n');
    // A disabled button is one way of refusing the entry
    if (await bookPage.addButton.isEnabled()) await bookPage.add();
    // A message anywhere on the page counts: only lines that were not there before the press
    await expect
      .soft(async () => {
        const fresh = (await page.locator('body').innerText()).split('\n').filter((line) => !before.includes(line));
        expect(fresh.join('\n'), 'a clear message rejects the entry').toMatch(/quantity|whole|at least|number/i);
      })
      .toPass({ timeout: 3000 });
    expect.soft(await cart.cartLines(), `nothing is added for "${value}"`).toEqual([]);
  });
}

test('@regression  a quantity erased and typed anew is the quantity added', async ({ page, shop }) => {
  const book = await shop.createBook('retype', 10);
  const bookPage = new BookPage(page);
  await bookPage.open(book.id);
  await bookPage.eraseAndType('3');
  await expect.soft(bookPage.quantityInput, 'the field holds what was typed').toHaveValue('3');
  await bookPage.add();
  await expect(new ToastList(page).all.first()).toBeVisible();
  expect(await new ShopApi(page.request).quantityOf(book.id)).toBe(3);
});

test('@regression   over stock on the product page is refused and the reason stays readable', async ({ page, shop }) => {
  const book = await shop.createBook('over', 10);
  const [bookPage, toasts] = [new BookPage(page), new ToastList(page)];
  await bookPage.open(book.id);
  await bookPage.typeQuantity('11');
  await bookPage.add();
  const reason = toasts.message('Only 10 in stock');
  await expect(reason).toBeVisible();
  expect(await new ShopApi(page.request).cartLines()).toEqual([]);
  // The requirement is about time on screen, so the wait is the observation itself
  await page.waitForTimeout(2000);
  await expect(reason, 'still on screen after 2 s').toBeVisible({ timeout: 100 });
});

test('@regression @smoke  a catalog card adds one copy of its own book', async ({ page, shop }) => {
  const book = await shop.createBook('card', 10);
  const [catalog, toasts, home] = [new CatalogPage(page), new ToastList(page), new HomePage(page)];
  await catalog.open(`?query=${encodeURIComponent(book.title)}`);
  await catalog.addButton(book.id).click();
  await expect(toasts.message('Book added to cart')).toBeVisible();
  await expect(home.cartCountBadge).toHaveText('1');
  expect((await new ShopApi(page.request).cartLines()).map((l) => [l.bookId, l.quantity])).toEqual([[book.id, 1]]);
});

// Reads the seeded catalog: a category and a second page cannot be built without changing shared data
for (const query of ['?category=classics', '?page=2']) {
  test(`@regression  adding from a card keeps ${query}`, async ({ page }) => {
    const [catalog, home] = [new CatalogPage(page), new HomePage(page)];
    await catalog.open(query);
    await catalog.enabledAddButtons.first().click();
    await expect(home.cartCountBadge).toHaveText('1');
    // The counter is updated before the page would move; give the move time to happen
    await page.waitForTimeout(1500);
    expect(new URL(page.url()).search).toBe(query);
  });
}

test('@regression  a sold-out book cannot be added from pages loaded before it sold out', async ({ browser, page, shop }) => {
  const book = await shop.createBook('sold out', 3);
  const other = await browser.newPage({ storageState: { cookies: [], origins: [] } });
  const [catalog, bookPage] = [new CatalogPage(page), new BookPage(other)];
  await catalog.open(`?query=${encodeURIComponent(book.title)}`);
  await bookPage.open(book.id);
  await shop.admin.setStock(book.id, 0);
  await catalog.addButton(book.id).click();
  await expect.soft(new ToastList(page).message('is out of stock')).toBeVisible();
  await bookPage.add();
  await expect.soft(new ToastList(other).message('is out of stock')).toBeVisible();
  expect(await new ShopApi(page.request).cartLines()).toEqual([]);
  expect(await new ShopApi(other.request).cartLines()).toEqual([]);
  await catalog.open(`?query=${encodeURIComponent(book.title)}`);
  await expect.soft(catalog.addButton(book.id)).toBeDisabled();
  await expect.soft(catalog.addButton(book.id)).toHaveText('Out of Stock');
  await bookPage.open(book.id);
  await expect(bookPage.addButton).toBeDisabled();
  await expect(bookPage.addButton).toHaveText('Out of Stock');
  await other.close();
});

for (const before of [0, 1]) {
  test(`@regression  move to cart from the wishlist with ${before} already in the cart`, async ({ page, shop }) => {
    const book = await shop.createBook('wish', 5);
    const account = await shop.createShopper(before ? [[book, before]] : []);
    const api = new ShopApi(page.request);
    await api.signIn(account.email, account.password);
    await api.save(book.id);
    const [wishlist, home] = [new WishlistPage(page), new HomePage(page)];
    await wishlist.open();
    await wishlist.moveButton(book.id).click();
    await expect(home.cartCountBadge).toHaveText(String(before + 1));
    expect((await api.cartLines()).map((l) => l.quantity)).toEqual([before + 1]);
    await wishlist.open();
    await expect(wishlist.item(book.id)).toHaveCount(0);
  });
}

test('@regression  a refused move keeps the book saved and says why', async ({ page, shop }) => {
  const [full, gone] = [await shop.createBook('wish full', 2), await shop.createBook('wish gone', 2)];
  const account = await shop.createShopper([[full, 2]]);
  const api = new ShopApi(page.request);
  await api.signIn(account.email, account.password);
  await api.save(full.id);
  await api.save(gone.id);
  const [wishlist, toasts] = [new WishlistPage(page), new ToastList(page)];
  await wishlist.open();
  await shop.admin.setStock(gone.id, 0);
  await wishlist.moveButton(full.id).click();
  await expect.soft(toasts.message('Only 2 in stock and 2 already in your cart')).toBeVisible();
  await wishlist.moveButton(gone.id).click();
  await expect(toasts.message('is out of stock')).toBeVisible();
  expect([await api.quantityOf(full.id), await api.quantityOf(gone.id)]).toEqual([2, 0]);
  await wishlist.open();
  await expect(wishlist.item(full.id)).toBeVisible();
  await expect(wishlist.item(gone.id)).toBeVisible();
  await expect(wishlist.moveButton(gone.id), 'stock 0 on load').toBeDisabled();
});

/** Presses the way's add button for a book; the wishlist one needs the book saved beforehand. */
async function openWay(page: Page, way: Way, book: NewBook): Promise<Locator> {
  if (way === 'product page') {
    const bookPage = new BookPage(page);
    await bookPage.open(book.id);
    return bookPage.addButton;
  }
  if (way === 'card') {
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    return catalog.addButton(book.id);
  }
  const wishlist = new WishlistPage(page);
  await wishlist.open();
  return wishlist.moveButton(book.id);
}

for (const way of ways) {
  for (const { limit, stock, held, reasonText } of [
    { limit: 'the whole stock', stock: 2, held: 2, reasonText: /stock/i },
    { limit: '999', stock: 2000, held: 999, reasonText: /999|limit|at most|maximum/i },
  ]) {
    test(`@regression  one more from the ${way} onto a line holding ${limit} is refused`, async ({ page, shop }) => {
      const book = await shop.createBook('full', stock);
      const account = await shop.createShopper([[book, held]]);
      const api = new ShopApi(page.request);
      await api.signIn(account.email, account.password);
      await api.save(book.id);
      await (await openWay(page, way, book)).click();
      const reason = new ToastList(page).message(reasonText);
      await expect.soft(reason, 'a message says why').toBeVisible({ timeout: 3000 });
      // The requirement is about time on screen, so the wait is the observation itself
      await page.waitForTimeout(2000);
      await expect.soft(reason, 'still on screen after 2 s').toBeVisible({ timeout: 100 });
      expect(await api.quantityOf(book.id), 'the line does not change').toBe(held);
    });
  }

  test(`@regression  focus stays after adding by keyboard from the ${way}`, async ({ page, shop }) => {
    const [book, next] = [await shop.createBook('keys', 10), await shop.createBook('keys next', 10)];
    const account = await shop.createShopper();
    const api = new ShopApi(page.request);
    await api.signIn(account.email, account.password);
    await api.save(book.id);
    await api.save(next.id);
    const button = await openWay(page, way, book);
    await button.focus();
    await page.keyboard.press('Enter');
    await expect(new HomePage(page).cartCountBadge).toHaveText('1');
    await page.waitForTimeout(1000);
    if (way === 'wishlist') {
      // The moved book leaves the list, so the place is the list itself
      await expect(new WishlistPage(page).root.locator(':focus'), 'focus is still in the wishlist').toHaveCount(1);
    } else {
      await expect(button).toBeFocused();
    }
  });
}

test('@regression  1000 entered on the product page is refused', async ({ page, shop }) => {
  const book = await shop.createBook('thousand', 2000);
  const bookPage = new BookPage(page);
  await bookPage.open(book.id);
  await bookPage.typeQuantity('1000');
  await bookPage.add();
  await expect.soft(new ToastList(page).message(/999|limit|at most|maximum/i), 'a message names the limit').toBeVisible({ timeout: 3000 });
  expect(await new ShopApi(page.request).cartLines()).toEqual([]);
});

test('@regression  a double click on a slow connection moves one copy', async ({ page, shop }) => {
  const book = await shop.createBook('slow move', 5);
  const account = await shop.createShopper();
  const api = new ShopApi(page.request);
  await api.signIn(account.email, account.password);
  await api.save(book.id);
  const wishlist = new WishlistPage(page);
  await wishlist.open();
  // The delay stands in for a slow network; the server is real
  await page.route('**/api/cart', async (route) => {
    if (route.request().method() === 'POST') await new Promise((done) => setTimeout(done, 400));
    await route.continue();
  });
  await wishlist.moveButton(book.id).click();
  await page.waitForTimeout(150);
  // A button that is disabled or gone refuses the second press, which is a pass too
  await wishlist.moveButton(book.id).click({ timeout: 200 }).catch(() => undefined);
  await page.waitForTimeout(2500);
  expect(await api.quantityOf(book.id)).toBe(1);
});

for (const width of [390, 1280]) {
  test(`@regression  the add notice leaves the Cart link and counter uncovered at ${width} px`, async ({ page, shop }) => {
    await page.setViewportSize({ width, height: 844 });
    const book = await shop.createBook('notice', 5);
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    await catalog.addButton(book.id).click();
    const notice = new ToastList(page).message('Book added to cart');
    await expect(notice).toBeVisible();
    // Let the slide-in animation finish before measuring
    await page.waitForTimeout(700);
    const home = new HomePage(page);
    const top = await notice.boundingBox();
    for (const target of [home.navCartButton, home.cartCountBadge]) {
      const box = await target.boundingBox();
      const overlaps = top!.x < box!.x + box!.width && box!.x < top!.x + top!.width
        && top!.y < box!.y + box!.height && box!.y < top!.y + top!.height;
      expect.soft(overlaps, `notice ${JSON.stringify(top)} over ${JSON.stringify(box)}`).toBe(false);
    }
  });
}
