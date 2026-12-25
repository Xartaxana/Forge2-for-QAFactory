import { test, expect } from '../../../core/fixtures/guestCart.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { seedBooks } from '../../../core/data/seedBooks';

// A guest (no account) fills the cart; the server cart is read back through the API (another channel).
test.describe('E2E: guest adds to cart', () => {
  const book = seedBooks.inStock;
  const money = (n: number) => `$${n.toFixed(2)}`;

  test('@e2e @cart @smoke @regression CHK-1 guest adds an in-stock book from the catalog card', async ({ page, guestCart }) => {
    const catalog = new CatalogPage(page);
    const cart = new CartPage(page);
    await catalog.open();
    await catalog.clickAddToCart(book.id);
    await expect(catalog.cartBadge, 'CHK-1.1 badge shows 1').toHaveText('1');

    await catalog.navCartButton.click();
    const line = cart.lineByTitle(book.title);
    await expect(line, 'CHK-1.2 the cart has a line for the book').toHaveCount(1);
    await expect(line, 'CHK-1.2 line price is the book price').toContainText(`${money(book.price)} each`);
    await expect(cart.quantityOf(line), 'CHK-1.2 quantity 1').toHaveValue('1');
    await expect(cart.subtotalOf(line), 'CHK-1.3 subtotal = price').toContainText(money(book.price));
    await expect(cart.total, 'CHK-1.3 cart total = price').toHaveText(money(book.price));

    const lines = await guestCart.lines();
    expect(lines.map((l) => [l.bookId, l.quantity]), 'CHK-1.2 the server cart holds the same line').toEqual([[book.id, 1]]);
  });

  test('@e2e @cart @regression CHK-2 guest adds from the book page, same line as from the card', async ({ page, guestCart }) => {
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(book.id);
    await expect(detail.price, 'CHK-2 base: page shows the book price').toHaveText(money(book.price));
    await detail.clickAddToCart();
    await expect(detail.cartBadge, 'CHK-2.1 badge shows 1').toHaveText('1');

    await cart.open();
    const line = cart.lineByTitle(book.title);
    await expect(line, 'CHK-2.1 the cart has a line for the book').toHaveCount(1);
    await expect(line, 'CHK-2.1 line price is the book price').toContainText(`${money(book.price)} each`);
    await expect(cart.quantityOf(line), 'CHK-2.1 quantity 1').toHaveValue('1');
    await expect(cart.subtotalOf(line), 'CHK-2.1 subtotal = price').toContainText(money(book.price));

    const lines = await guestCart.lines();
    expect(lines.map((l) => [l.bookId, l.quantity]), 'CHK-2.1 the server cart holds the same line').toEqual([[book.id, 1]]);
  });

  test('@e2e @cart @regression CHK-4 quantity 3 added twice makes 6 and the subtotal follows', async ({ page, guestCart }) => {
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(book.id);
    await detail.setQuantity(3);
    await detail.clickAddToCart();
    await expect(detail.cartBadge, 'CHK-4 base: first add of 3 shows 3').toHaveText('3');
    expect((await guestCart.lines())[0].quantity, 'CHK-4 base: server cart holds 3').toBe(3);

    await detail.clickAddToCart();
    await expect(detail.cartBadge, 'CHK-4.1 second add of 3 makes 6, not 3').toHaveText('6');
    expect((await guestCart.lines())[0].quantity, 'CHK-4.1 server cart holds 6 in one line').toBe(6);

    await cart.open();
    const line = cart.lineByTitle(book.title);
    await expect(line, 'CHK-4.1 one line for the book').toHaveCount(1);
    await expect(cart.quantityOf(line), 'CHK-4.1 quantity 6').toHaveValue('6');
    await expect(cart.subtotalOf(line), 'CHK-4.1 subtotal = 6 x price').toContainText(money(book.price * 6));
    await expect(cart.total, 'CHK-4.1 total = 6 x price').toHaveText(money(book.price * 6));
  });

  test('@e2e @cart @regression CHK-8 guest cart survives reload and a new tab, and is empty without the cookie', async ({ page, context, guestCart }) => {
    const catalog = new CatalogPage(page);
    const cart = new CartPage(page);
    await catalog.open();
    await catalog.clickAddToCart(book.id);
    await expect(catalog.cartBadge, 'CHK-8 base: the add worked').toHaveText('1');

    await page.reload();
    await expect(catalog.cartBadge, 'CHK-8.1 badge after reload').toHaveText('1');
    await cart.open();
    await expect(cart.lineByTitle(book.title), 'CHK-8.1 the line after reload').toHaveCount(1);

    const tab = await context.newPage();
    const tabCart = new CartPage(tab);
    await tabCart.open();
    await expect(tabCart.lineByTitle(book.title), 'CHK-8.2 the line in a new tab').toHaveCount(1);
    await tab.close();

    const cookies = await context.cookies();
    await context.clearCookies();
    await cart.open();
    await expect(cart.emptyMessage, 'CHK-8.3 with the cookie cleared the cart is empty').toBeVisible();
    expect(await guestCart.lines(), 'CHK-8.3 the server cart of the new guest is empty').toEqual([]);
    await context.addCookies(cookies); // back to the first guest, so its cart is cleaned up
  });

  test('@e2e @cart @regression CHK-25 out-of-stock book: disabled Out of Stock button on card and book page, nothing can be added', async ({ page, guestCart }) => {
    const catalog = new CatalogPage(page);
    const detail = new BookDetailPage(page);
    const oos = seedBooks.outOfStock;

    await catalog.openSearch(oos.title);
    const cardButton = catalog.addToCartButton(oos.id);
    await expect(cardButton, 'CHK-25.1 card button says Out of Stock').toHaveText('Out of Stock');
    await expect(cardButton, 'CHK-25.1 card button is disabled').toBeDisabled();
    await cardButton.click({ force: true });

    await detail.open(oos.id);
    await expect(detail.addToCartButton, 'CHK-25.1 page button says Out of Stock').toHaveText('Out of Stock');
    await expect(detail.addToCartButton, 'CHK-25.1 page button is disabled').toBeDisabled();
    await detail.addToCartButton.click({ force: true });

    expect(await guestCart.lines(), 'CHK-25.2 nothing was added by clicking').toEqual([]);
    await expect(detail.cartBadge, 'CHK-25.2 no cart badge').toHaveCount(0);
  });
});
