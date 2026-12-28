import { test, expect } from '../../../core/fixtures/cart.fixture';
import { BookPage, CartPage } from '../../../core/pages/ShopPages';
import { tags } from '../../../core/utils/tags';

const t = tags.regression;

test.describe('Cart / cart page', () => {
  for (const { name, typed, stored } of [
    { name: 'a two-digit quantity is kept whole', typed: '12', stored: 12 },
    { name: 'zero does not change the order', typed: '0', stored: 2 },
  ]) {
    test(`${t} ${name}`, async ({ page, me, newBook }) => {
      const item = await newBook(14);
      await me.add(item.id, 2);
      const [line] = await me.lines();
      const cart = new CartPage(page);
      await cart.open();
      await cart.typeQuantity(line.id, typed);
      await page.waitForLoadState('networkidle');
      await expect.poll(async () => (await me.quantities())[item.id], { timeout: 3000 }).toBe(stored);
      await page.reload();
      await expect(cart.quantity(line.id)).toHaveValue(String(stored));
    });
  }

  test(`${t} a quantity above stock is refused with a message`, async ({ page, me, newBook }) => {
    const item = await newBook(14);
    await me.add(item.id, 2);
    const [line] = await me.lines();
    const cart = new CartPage(page);
    await cart.open();
    await cart.quantity(line.id).fill('99');
    await expect(cart.errorToasts.first()).toBeVisible();
    await expect(cart.quantity(line.id)).toHaveValue('2');
    expect(await me.quantities()).toEqual({ [item.id]: 2 });
  });

  test(`${t} a quantity above stock typed key by key is refused with a message`, async ({ page, me, newBook }) => {
    const item = await newBook(14);
    await me.add(item.id, 2);
    const [line] = await me.lines();
    const cart = new CartPage(page);
    await cart.open();
    await cart.typeQuantity(line.id, '99');
    await page.waitForLoadState('networkidle');
    await expect.soft(cart.errorToasts.first()).toBeVisible();
    await expect.soft(cart.quantity(line.id)).toHaveValue('2');
    expect(await me.quantities()).toEqual({ [item.id]: 2 });
  });

  for (const failure of ['answers 500', 'is unreachable']) {
    test(`${t} a cart that fails to load is not shown as empty: the server ${failure}`, async ({ page, me, newBook }) => {
      const item = await newBook(5);
      await me.add(item.id, 2);
      // Test double on the cart read only
      await page.route(
        (url) => url.pathname === '/api/cart',
        (route) =>
          failure === 'answers 500'
            ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
            : route.abort('internetdisconnected'),
      );
      const cart = new CartPage(page);
      await page.goto('/');
      await cart.cartButton.click();
      await expect(page.getByText(/(could not|couldn't|failed to|unable to) load/i).first()).toBeVisible();
      await expect(cart.empty, 'the cart holds 2 copies').toHaveCount(0, { timeout: 2000 });
    });
  }

  test(`${t} a line already removed elsewhere leaves the page when acted on`, async ({ page, me, newBook }) => {
    const item = await newBook(5);
    await me.add(item.id, 2);
    const [line] = await me.lines();
    const cart = new CartPage(page);
    await cart.open();
    await expect(await me.remove(line.id)).toBeOK();
    await cart.removeButton(line.id).click();
    await expect(cart.line(line.id)).toHaveCount(0);
  });

  test(`${t} removing lines updates the total down to the empty cart`, async ({ page, me, newBook }) => {
    const first = await newBook(5, 10);
    const second = await newBook(5, 3);
    await me.add(first.id, 2);
    await me.add(second.id, 1);
    const lines = await me.lines();
    const id = (bookId: number) => lines.find((l) => l.bookId === bookId)!.id;
    const cart = new CartPage(page);
    await cart.open();
    await cart.removeButton(id(first.id)).click();
    await expect(cart.total).toHaveText('$3.00');
    await expect(cart.badge).toHaveText('1');
    expect(await me.quantities()).toEqual({ [second.id]: 1 });
    await cart.removeButton(id(second.id)).click();
    await expect(cart.empty).toBeVisible();
    await expect(cart.badge).toHaveCount(0);
    await cart.browseButton.click();
    await expect(page.getByTestId('books-grid')).toBeVisible();
  });

  test(`${t} a guest cart survives reload and a new browser with the same cookies`, async ({ page, me, newBook, browser }) => {
    const item = await newBook(5);
    const book = new BookPage(page);
    await book.open(item.id);
    await book.addButton.click();
    await expect(book.badge).toHaveText('1');
    await page.reload();
    await expect(book.badge).toHaveText('1');
    const state = await page.context().storageState();
    const cookie = state.cookies.find((c) => c.name === 'bookstore_session_id')!;
    expect(cookie.expires, 'the guest cookie outlives the browser session').toBeGreaterThan(Date.now() / 1000 + 86_400);
    const next = await browser.newContext({ storageState: state });
    const later = new CartPage(await next.newPage());
    await later.open();
    await expect(later.badge).toHaveText('1');
    await expect(later.root).toContainText(item.title);
    await next.close();
    expect(await me.quantities()).toEqual({ [item.id]: 1 });
  });

  test(`${t} short stock is told on the line and the quantity is kept`, async ({ page, me, newBook, setBook }) => {
    const item = await newBook(5);
    await me.add(item.id, 3);
    const [line] = await me.lines();
    const cart = new CartPage(page);
    await setBook(item, { stockQuantity: 1 });
    await cart.open();
    await expect(cart.quantity(line.id)).toHaveValue('3');
    await expect.soft(cart.line(line.id), 'not enough stock, 1 available').toContainText(/(only 1|1 (copy )?(is )?(available|left|in stock))/i);
    await setBook(item, { stockQuantity: 0 });
    await page.reload();
    await expect.soft(cart.line(line.id), 'out of stock is said').toContainText(/out of stock/i);
    expect(await me.quantities()).toEqual({ [item.id]: 3 });
  });
});
