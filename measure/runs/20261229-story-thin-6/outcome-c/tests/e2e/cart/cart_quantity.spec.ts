import { test, expect } from '../../../core/fixtures/shop.fixture';
import { ShopApi, Book } from '../../../core/clients/shopApi';
import { CartPage } from '../../../core/pages/CartPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { Page } from '@playwright/test';

async function cartWithTwoLines(page: Page, book: Book, other: Book): Promise<CartPage> {
  const api = new ShopApi(page.request);
  await api.put(book.id, 2);
  await api.put(other.id, 1);
  const cartPage = new CartPage(page);
  await cartPage.open();
  return cartPage;
}

test.describe('E2E: changing a quantity', () => {
  test('@regression changing a quantity with the arrows updates subtotal, total and icon', async ({ page, newBook }) => {
    const book = await newBook(12.99, 15);
    const cartPage = await cartWithTwoLines(page, book, await newBook(2, 15));
    const api = new ShopApi(page.request);
    const nav = new NavigationBar(page);
    const input = cartPage.quantity(book.title);

    await input.press('ArrowUp');
    await expect(cartPage.subtotal(book.title)).toContainText('$38.97');
    await expect(cartPage.total).toHaveText('$40.97');
    await expect(nav.cartBadge).toHaveText('4');
    await page.reload();
    await expect(input, 'kept after reload').toHaveValue('3');

    const refused = page.waitForResponse((r) => r.request().method() === 'PUT');
    await input.fill('16');
    await refused;
    await expect.soft(nav.notifications.filter({ hasText: '15' }), '16 is refused with a message naming the stock').toBeVisible();
    expect.soft(await api.quantityOf(book.id), 'stored quantity unchanged').toBe(3);

    await input.fill('15');
    await expect.poll(() => api.quantityOf(book.id), { message: '15, equal to the stock, is accepted' }).toBe(15);
    await page.reload();
    await expect(input).toHaveValue('15');
  });

  test('@regression a two-digit quantity can be typed on the cart page', async ({ page, newBook }) => {
    const book = await newBook(1, 15);
    const cartPage = await cartWithTwoLines(page, book, await newBook(2, 15));
    const input = cartPage.quantity(book.title);

    await input.click();
    await input.selectText();
    await page.keyboard.type('12', { delay: 250 });

    await expect(input, 'the field shows what was typed').toHaveValue('12');
    await expect.soft(input, 'focus is kept while typing').toBeFocused();
    await expect.poll(() => new ShopApi(page.request).quantityOf(book.id), { message: 'stored quantity' }).toBe(12);
  });

  test('@regression the quantity typed on the book page is the quantity added', async ({ page, newBook }) => {
    const book = await newBook(1, 15);
    const bookPage = new BookDetailPage(page);
    await bookPage.open(book.id);

    await bookPage.quantityInput.selectText();
    await page.keyboard.press('Backspace');
    await bookPage.quantityInput.pressSequentially('3');
    const added = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/api/cart'));
    await bookPage.clickAddToCart();
    await added;

    expect(await new ShopApi(page.request).quantityOf(book.id), 'cleared the field, typed 3: 3 copies are added').toBe(3);
  });

  test('@regression a quantity can be cleared and retyped on the cart page', async ({ page, newBook }) => {
    const book = await newBook(1, 15);
    const cartPage = await cartWithTwoLines(page, book, await newBook(2, 15));
    const input = cartPage.quantity(book.title);

    await input.click();
    await input.selectText();
    await page.keyboard.press('Backspace');
    await page.keyboard.type('3', { delay: 250 });

    await expect(input, 'cleared, then typed 3').toHaveValue('3');
    await expect.poll(() => new ShopApi(page.request).quantityOf(book.id), { message: 'stored quantity' }).toBe(3);
  });

  test('@regression a fractional quantity is not stored on the cart page', async ({ page, newBook }) => {
    const book = await newBook(1, 15);
    const api = new ShopApi(page.request);
    await api.put(book.id, 5);
    const cartPage = new CartPage(page);
    await cartPage.open();
    const input = cartPage.quantity(book.title);

    await input.fill('1.5');
    // nothing announces that no save will follow
    await page.waitForTimeout(2000);

    expect(await api.quantityOf(book.id), '1.5 entered over 5: the stored quantity stays 5').toBe(5);
  });
});
