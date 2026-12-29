import { test, expect } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';

test.describe('E2E: guest cart', () => {
  test('@regression guest adds from the book page and finds the cart after reload and return', async ({ page, browser, newBook }) => {
    const bookA = await newBook(12.99, 15);
    const bookB = await newBook(0.1, 15);
    const bookPage = new BookDetailPage(page);
    const cartPage = new CartPage(page);
    const nav = new NavigationBar(page);

    await bookPage.open(bookA.id);
    await bookPage.clickAddToCart();
    await expect(nav.notifications.filter({ hasText: /added to cart/i }), 'success message after the first add').toBeVisible();
    await expect(nav.cartBadge, 'icon after adding 1 copy').toHaveText('1');

    await bookPage.open(bookB.id);
    await bookPage.setQuantity(3);
    await bookPage.clickAddToCart();
    await expect(nav.cartBadge, 'icon after adding 3 more copies').toHaveText('4');

    const expectCart = async (view: CartPage, when: string) => {
      await expect(view.lines, `${when}: two lines`).toHaveCount(2);
      await expect(view.quantity(bookA.title), `${when}: quantity of A`).toHaveValue('1');
      await expect(view.line(bookA.title), `${when}: price of A`).toContainText('$12.99 each');
      await expect(view.subtotal(bookA.title), `${when}: subtotal of A`).toContainText('$12.99');
      await expect(view.quantity(bookB.title), `${when}: quantity of B`).toHaveValue('3');
      await expect(view.subtotal(bookB.title), `${when}: subtotal of B`).toContainText('$0.30');
      await expect(view.total, `${when}: cart subtotal`).toHaveText('$13.29');
      await expect(view.root, `${when}: titles and copies`).toContainText('2 titles, 4 copies');
    };

    await nav.openCart();
    await expectCart(cartPage, 'cart page');

    await page.reload();
    await expectCart(cartPage, 'after reload');
    await expect(nav.cartBadge, 'icon after reload').toHaveText('4');

    const state = await page.context().storageState();
    const cartCookie = state.cookies.find((cookie) => cookie.name === 'bookstore_session_id');
    expect(cartCookie?.expires ?? -1, 'the guest cart cookie has an expiry date').toBeGreaterThan(Date.now() / 1000);

    const returning = await browser.newContext({ storageState: state });
    const returned = new CartPage(await returning.newPage());
    await returned.open();
    await expectCart(returned, 'return visit with the saved cookies');
    await returning.close();
  });

  test('@regression removing a line updates total and icon', async ({ page, newBook }) => {
    const first = await newBook(5, 9);
    const second = await newBook(7, 9);
    const api = new ShopApi(page.request);
    await api.put(first.id, 2);
    await api.put(second.id, 3);
    const cartPage = new CartPage(page);
    const nav = new NavigationBar(page);
    await cartPage.open();

    await cartPage.removeButton(first.title).click();
    await expect(cartPage.lines, 'only the removed line disappears').toHaveCount(1);
    await expect(cartPage.quantity(second.title)).toHaveValue('3');
    await expect(cartPage.total).toHaveText('$21.00');
    await expect(nav.cartBadge).toHaveText('3');
    await page.reload();
    await expect(cartPage.lines, 'the removed book stays absent').toHaveCount(1);
    await expect(cartPage.line(first.title)).toHaveCount(0);

    await cartPage.removeButton(second.title).click();
    await expect(cartPage.root).toContainText('Your cart is empty');
    await expect(nav.cartBadge).toHaveCount(0);
  });

  test('@regression catalog card adds that book and repeats add to the same line', async ({ page, newBook }) => {
    const book = await newBook(6, 15);
    const catalog = new CatalogPage(page);
    const bookPage = new BookDetailPage(page);
    const nav = new NavigationBar(page);
    const api = new ShopApi(page.request);
    const expectLine = async (quantity: number) => {
      await expect(nav.cartBadge, `icon shows ${quantity}`).toHaveText(String(quantity));
      expect(await api.cart(), `one line of that book with quantity ${quantity}`).toMatchObject([{ bookId: book.id, quantity }]);
    };

    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    await catalog.addButton(book.id).click();
    await expectLine(1);
    await catalog.addButton(book.id).click();
    await expectLine(2);
    await bookPage.open(book.id);
    await bookPage.setQuantity(2);
    await bookPage.clickAddToCart();
    await expectLine(4);
  });

  test('@regression adding from the catalog keeps the category and the page', async ({ page }) => {
    const catalog = new CatalogPage(page);
    const api = new ShopApi(page.request);
    for (const [row, query] of [
      ['category', '?category=classics'],
      ['page 2', '?page=2'],
      ['category and page 2', '?category=classics&page=2'],
    ]) {
      await api.clearCart();
      await catalog.open(query);
      const before = { url: page.url(), cards: await catalog.cardIds() };
      await catalog.enabledAddButtons.first().click();
      await expect(new NavigationBar(page).cartBadge, `${row}: one copy added`).toHaveText('1');
      await page.waitForLoadState('networkidle');
      expect.soft(page.url(), `${row}: the address keeps the category and the page`).toBe(before.url);
      expect.soft(await catalog.cardIds(), `${row}: the same books stay on screen`).toEqual(before.cards);
    }
  });

  test('@regression an add made while the first cart load is unanswered stays in the cart', async ({ page, playwright, newBook }) => {
    const book = await newBook(6, 15);
    let release = () => {};
    const held = new Promise<void>((done) => (release = done));
    let first = true;
    // the answer to the first GET of a new visitor is held back until the add has answered
    await page.route('**/api/cart', async (route) => {
      if (!first || route.request().method() !== 'GET') return route.continue();
      first = false;
      const slow = await playwright.request.newContext({ storageState: { cookies: [], origins: [] } });
      const response = await slow.fetch(route.request().url(), { headers: await route.request().allHeaders() });
      await held;
      await route.fulfill({ response });
      await slow.dispose();
    });
    const bookPage = new BookDetailPage(page);
    const nav = new NavigationBar(page);
    await bookPage.open(book.id);
    await bookPage.clickAddToCart();
    await expect(nav.notifications.filter({ hasText: /added to cart/i }), 'the add is reported as successful').toBeVisible();
    const late = page.waitForResponse((r) => r.request().method() === 'GET' && r.url().endsWith('/api/cart'));
    release();
    await late;

    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.quantity(book.title), 'the added book is still in the cart').toHaveValue('1');
  });

  test('@regression the added-to-cart notice does not cover the cart link on a phone', async ({ page, newBook }) => {
    const book = await newBook(6, 15);
    await page.setViewportSize({ width: 390, height: 844 });
    const bookPage = new BookDetailPage(page);
    const nav = new NavigationBar(page);
    await bookPage.open(book.id);
    await bookPage.clickAddToCart();
    const notice = nav.notifications.filter({ hasText: /added to cart/i });
    await expect(notice).toBeVisible();
    await page.waitForTimeout(700); // the notice slides in

    const box = (await notice.boundingBox())!;
    for (const [name, part] of [['cart link', nav.cartButton], ['cart counter', nav.cartBadge]] as const) {
      const other = (await part.boundingBox())!;
      const overlaps =
        box.x < other.x + other.width && other.x < box.x + box.width && box.y < other.y + other.height && other.y < box.y + box.height;
      expect.soft(overlaps, `the notice covers the ${name}`).toBe(false);
    }
  });
});
