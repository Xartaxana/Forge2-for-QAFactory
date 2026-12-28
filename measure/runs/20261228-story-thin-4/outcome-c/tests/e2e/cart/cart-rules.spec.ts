import { test, expect, cartLines, signIn } from '../../../core/fixtures/cart.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';

test.use({ storageState: { cookies: [], origins: [] } });

// Expectations in this file are the product owner's decisions on the cart
test.describe('Cart / Rules', () => {
  test('@regression checkout says which book is short and how many are left', async ({ page, createBook, updateBook, account }) => {
    const book = await createBook({ stockQuantity: 9 });
    await signIn(page.request, account);
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 5 } });
    await updateBook(book.id, { stockQuantity: 2 });
    await page.goto('/checkout');
    await expect(page.locator('body')).toContainText(book.title);
    await expect(page.locator('body')).toContainText(/only 2\b|\b2 (left|in stock|available|copies)/i);
  });

  test('@regression the shopper is told that a deleted book left the cart', async ({ page, createBook, deleteBook, account }) => {
    const kept = await createBook();
    const removed = await createBook();
    await signIn(page.request, account);
    await page.request.post('/api/cart', { data: { bookId: kept.id, quantity: 1 } });
    await page.request.post('/api/cart', { data: { bookId: removed.id, quantity: 1 } });
    const cart = new CartPage(page);
    await cart.open();
    await expect(cart.quantityInput).toHaveCount(2);
    await deleteBook(removed.id);

    const notice = /removed|no longer|unavailable|not available/i;
    await cart.open();
    await expect(cart.quantityInput).toHaveCount(1);
    await page.waitForTimeout(1500);
    const onCart = await page.locator('body').innerText();
    await page.goto('/checkout');
    await expect(page.getByTestId('summary-total')).toBeVisible();
    const onCheckout = await page.locator('body').innerText();
    // A notice on either page is enough
    expect(`${onCart}\n${onCheckout}`).toMatch(notice);
  });

  test('@regression typing 0 on the book page adds nothing', async ({ page, createBook }) => {
    const book = await createBook();
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.quantityInput.press('Control+a');
    await detail.quantityInput.pressSequentially('0');
    await detail.addToCart();
    // Give an add the time to happen before reading the cart
    await page.waitForTimeout(1500);
    expect(await cartLines(page.request)).toEqual([]);
  });

  test('@regression typing 0 on the cart page is refused with a message', async ({ page, createBook }) => {
    const book = await createBook();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    const cart = new CartPage(page);
    await cart.open();
    await cart.replaceQuantity('0');
    await expect(page.locator('[data-sonner-toast]').first()).toBeVisible();
    expect(await cartLines(page.request)).toEqual([{ bookId: book.id, quantity: 2 }]);
  });
});
