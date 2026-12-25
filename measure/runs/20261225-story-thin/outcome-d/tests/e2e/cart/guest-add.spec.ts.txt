import { test, expect } from '../../../core/fixtures/guestCart.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CartPage } from '../../../core/pages/CartPage';

const money = (n: number) => `$${n.toFixed(2)}`;
const cents = (n: number) => Math.round(n * 100);

test.describe('Cart / guest adds a book', () => {
  test('@regression guest adds an in-stock book from the detail page: cart lists it with the catalogue price and quantity 1, and keeps it after reload', async ({ guestContext, book }) => {
    const page = await guestContext.newPage();
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);

    await detail.open(book.id);
    await detail.clickAddToCart();
    await expect(detail.toast).toContainText('Book added to cart');

    await cart.open();
    const item = cart.itemByTitle(book.title);
    await expect(item).toHaveCount(1);
    await expect(item).toContainText(`${money(book.price)} each`);
    await expect(cart.itemQuantity(item)).toHaveValue('1');

    await page.reload();
    await expect(cart.itemByTitle(book.title)).toHaveCount(1);
    await expect(cart.itemQuantity(cart.itemByTitle(book.title))).toHaveValue('1');
  });

  test('@regression the same book added from the home card and from the detail page gives the same badge and cart quantity', async ({ guestContext, catalog }) => {
    const page = await guestContext.newPage();
    const home = new CatalogPage(page);
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);

    await home.open();
    await expect(home.homePageElement).toBeVisible();
    const cardId = await page.locator('[data-testid^="add-to-cart-button-"]:enabled').first().getAttribute('data-testid');
    const bookId = Number(cardId!.replace('add-to-cart-button-', ''));
    const target = catalog.find((b) => b.id === bookId)!;

    await home.clickAddToCart(bookId);
    await expect(home.toast).toContainText('Book added to cart');
    await expect(home.cartCountBadge).toHaveText('1');

    await detail.open(bookId);
    await detail.clickAddToCart();
    await expect(detail.toast.last()).toContainText('Book added to cart');
    await expect(detail.cartCountBadge).toHaveText('2');

    await cart.open();
    const item = cart.itemByTitle(target.title);
    await expect(item).toHaveCount(1);
    await expect(cart.itemQuantity(item)).toHaveValue('2');
    await expect(cart.cartCountBadge).toHaveText('2');
  });

  test('@regression one add from the home card is quantity 1 with the catalogue price', async ({ guestContext, catalog }) => {
    const page = await guestContext.newPage();
    const home = new CatalogPage(page);
    const cart = new CartPage(page);

    await home.open();
    const cardId = await page.locator('[data-testid^="add-to-cart-button-"]:enabled').first().getAttribute('data-testid');
    const bookId = Number(cardId!.replace('add-to-cart-button-', ''));
    const target = catalog.find((b) => b.id === bookId)!;

    await home.clickAddToCart(bookId);
    await expect(home.cartCountBadge).toHaveText('1');
    await home.clickCartButton();
    await cart.cartPageElement.waitFor();
    const item = cart.itemByTitle(target.title);
    await expect(item).toContainText(`${money(target.price)} each`);
    await expect(cart.itemQuantity(item)).toHaveValue('1');
    await expect(cart.cartCountBadge).toHaveText('1');
  });

  // Edges of the quantity: 1, 3 (the ticket's example), stock-1, stock accepted; stock+1 refused
  for (const pick of ['1', '3', 'stock-1', 'stock'] as const) {
    test(`@regression detail page quantity ${pick}: cart keeps the quantity and subtotal = price x quantity to the cent`, async ({ guestContext, book }) => {
      const qty = pick === '1' ? 1 : pick === '3' ? 3 : pick === 'stock' ? book.stockQuantity : book.stockQuantity - 1;
      const page = await guestContext.newPage();
      const detail = new BookDetailPage(page);
      const cart = new CartPage(page);

      await detail.open(book.id);
      await detail.fillQuantity(qty);
      await detail.clickAddToCart();
      await expect(detail.toast).toContainText(qty === 1 ? 'Book added to cart' : `${qty} copies added to cart`);

      await cart.open();
      const item = cart.itemByTitle(book.title);
      const expected = money((cents(book.price) * qty) / 100);
      await expect(cart.itemQuantity(item)).toHaveValue(String(qty));
      await expect(cart.itemSubtotal(item)).toContainText(expected);
      await expect(cart.total).toHaveText(expected);
      await expect(cart.cartCountBadge).toHaveText(String(qty));
    });
  }

  test('@regression cart page total for several books equals GET /cart/total and the sum of price x quantity', async ({ guestContext, catalog }) => {
    const picks = catalog.filter((b) => b.stockQuantity >= 3 && cents(b.price) % 100 !== 0).slice(0, 3);
    const qtys = [3, 2, 1];
    const page = await guestContext.newPage();
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);

    for (let i = 0; i < picks.length; i++) {
      await detail.open(picks[i].id);
      await detail.fillQuantity(qtys[i]);
      const posted = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
      await detail.clickAddToCart();
      expect((await posted).status()).toBe(201);
    }

    const expectedCents = picks.reduce((sum, b, i) => sum + cents(b.price) * qtys[i], 0);
    const apiTotal = await (await page.context().request.get('/api/cart/total')).json();
    expect(cents(apiTotal)).toBe(expectedCents);

    await cart.open();
    await expect(cart.items).toHaveCount(picks.length);
    await expect(cart.total).toHaveText(money(expectedCents / 100));
    await expect(cart.cartCountBadge).toHaveText(String(qtys.reduce((a, b) => a + b, 0)));
  });

  test('@regression detail page quantity stock+1 is refused with a message and the cart stays empty', async ({ guestContext, book }) => {
    const page = await guestContext.newPage();
    const detail = new BookDetailPage(page);

    await detail.open(book.id);
    await detail.fillQuantity(book.stockQuantity + 1);
    const response = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
    await detail.clickAddToCart();
    expect((await response).status()).toBe(400);
    await expect(detail.toast).toContainText(`Only ${book.stockQuantity} in stock`);
    await expect(detail.toast).not.toContainText('added to cart');

    const own = await (await guestContextRequest(page)).json();
    expect(own).toEqual([]);
    await expect(detail.cartCountBadge).toHaveCount(0);
  });
});

// The browser page's own cookie jar is the guest: read its cart through the same context.
async function guestContextRequest(page: import('@playwright/test').Page) {
  return page.context().request.get('/api/cart');
}
