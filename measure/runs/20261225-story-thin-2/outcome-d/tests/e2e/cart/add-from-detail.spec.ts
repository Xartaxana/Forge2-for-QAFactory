import { test, expect, GUEST, cartLines } from '../../../core/fixtures/shopper.fixture';
import { findBook } from '../../../core/fixtures/guestCart.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { NavBar } from '../../../core/pages/NavBar';
import { readToasts } from '../../../core/utils/toasts';

/*
 * Cases (group g1, e2e): Add to Cart on the book detail page /books/{id} as a guest.
 * Start: stand after ../reset-stand.sh; a guest browser with an empty cart; seeded books by title (prices and stock read
 * from the API, not typed in). Cleanup: the guest's cart is cleared after each test.
 * Sources: ticket XPANBFLFA-44 (R1 qty 1 with correct price, R3 qty 3 with correct subtotal), docs/openapi.json (1..999),
 * README ("stock is checked when you add items"), the person's answers r-xxxxxxxx/6 and /1.
 */
test.use({ storageState: GUEST });

test.describe('Cart / add from the book detail page', () => {
  test('@regression CHK-1 adding an in-stock book puts it in the cart with quantity 1 and its current price', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    const nav = new NavBar(page);
    await detail.open(book.id);
    await expect(detail.quantityInput).toHaveValue('1');
    await expect(nav.cartBadge).toHaveCount(0);

    const added = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
    await detail.clickAdd();
    expect((await added).status()).toBe(201);

    const lines = await cartLines(page);
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[book.id, 1]]);
    await expect(nav.cartBadge).toBeVisible();

    await nav.openCart();
    const cart = new CartPage(page);
    await expect(cart.item(lines[0].id)).toContainText(`$${book.price.toFixed(2)} each`);
  });

  test('@regression CHK-2 adding 3 copies gives quantity 3 and a subtotal of price x 3 on the cart page and in the API total', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.setQuantity('3');
    const added = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
    await detail.clickAdd();
    expect((await added).status()).toBe(201);

    const lines = await cartLines(page);
    expect(lines.map((l) => l.quantity)).toEqual([3]);
    const cart = new CartPage(page);
    await cart.open();
    const expected = (Math.round(book.price * 100) * 3) / 100;
    await expect(cart.subtotal(lines[0].id)).toContainText(`$${expected.toFixed(2)}`);
    const api = await (await page.request.get('/api/cart/total')).json();
    expect(api).toBe(expected);
    await expect(cart.total).toHaveText(`$${expected.toFixed(2)}`);
  });

  // CHK-3 (REQ-8): each value from a fresh page and an empty cart.
  test('@regression CHK-3 the whole stock can be added', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.setQuantity(String(book.stockQuantity));
    await detail.clickAdd();
    await expect.poll(async () => (await cartLines(page)).map((l) => l.quantity)).toEqual([book.stockQuantity]);
  });

  test('@regression CHK-3 one more than the stock is refused in words and the cart stays empty', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.setQuantity(String(book.stockQuantity + 1));
    await detail.clickAdd();
    await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|')).toContain(`Only ${book.stockQuantity} in stock`);
    expect(await cartLines(page)).toEqual([]);
  });

  test('@regression CHK-3 quantity 1000 is refused in words naming the limit 999 and the cart stays empty', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.setQuantity('1000');
    await detail.clickAdd();
    await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|')).toContain('at most 999');
    expect(await cartLines(page)).toEqual([]);
  });

  // CHK-4 refined by the person's answer r-xxxxxxxx/6: 0, -1, 1.5 must be refused with a clear message, nothing added.
  const refused: Array<[string, string]> = [
    ['0', '0'],
    ['-1', '-1'],
    ['1.5', '1.5'],
  ];
  for (const [label, typed] of refused) {
    test(`@regression CHK-4 quantity ${label} typed on the book page is refused with a message and nothing is added`, async ({ shopper: page }) => {
      const book = await findBook('1984');
      const detail = new BookDetailPage(page);
      await detail.open(book.id);
      await detail.setQuantity(typed);
      await detail.clickAdd();
      // Give the page its time to answer either way, then judge both the cart and the words.
      await page.waitForTimeout(1500);
      const toasts = await readToasts(page);
      expect(await cartLines(page), `toasts: ${JSON.stringify(toasts.map((t) => t.text))}`).toEqual([]);
      expect(toasts.some((t) => t.type === 'error')).toBe(true);
    });
  }

  // CHK-8 (REQ-8): the stock rule counts what is already in the cart.
  test('@regression CHK-8 a second add of the last copy is refused, the line stays 1 and the words say why', async ({ shopper: page }) => {
    const book = await findBook('Last Copy');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.clickAdd();
    await expect.poll(async () => (await cartLines(page)).map((l) => l.quantity)).toEqual([1]);
    await detail.clickAdd();
    await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|')).toContain('Only 1 in stock and 1 already in your cart');
    expect((await cartLines(page)).map((l) => l.quantity)).toEqual([1]);
  });

  // CHK-26 (REQ-2): the person's answer r-xxxxxxxx/1: a disabled "Out of Stock" button is correct.
  test('@regression CHK-26 a book with no stock has a disabled Out of Stock button and a disabled quantity field', async ({ shopper: page }) => {
    const book = await findBook('Out of Print Classic');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await expect(detail.addButton).toBeDisabled();
    await expect(detail.addButton).toContainText('Out of Stock');
    await expect(detail.quantityInput).toBeDisabled();
    expect(await cartLines(page)).toEqual([]);
  });

  // CHK-52 (REQ-10)
  test('@regression CHK-52 the related-books block lists books to open and has no add-to-cart control', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await expect(detail.relatedBlock).toBeVisible();
    const link = detail.relatedBlock.locator('a[href^="/books/"]').first();
    await expect(link).toBeVisible();
    await expect(detail.relatedBlock.locator('button')).toHaveCount(0);
    await expect(detail.relatedBlock.locator('[data-testid^="add-to-cart"]')).toHaveCount(0);
    const href = await link.getAttribute('href');
    await link.click();
    await expect(page).toHaveURL(new RegExp(`${href}$`));
    expect(await cartLines(page)).toEqual([]);
  });
});
