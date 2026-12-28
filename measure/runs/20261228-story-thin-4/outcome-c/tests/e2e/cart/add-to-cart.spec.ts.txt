import { test, expect, cartLines } from '../../../core/fixtures/cart.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { LoginPage } from '../../../core/pages/LoginPage';

// Every test starts as a guest with an empty cart
test.use({ storageState: { cookies: [], origins: [] } });

test.describe('Cart / Add to Cart', () => {
  test('@smoke @regression a guest adds a book from its card and it stays after reload', async ({ page, createBook }) => {
    const book = await createBook();
    await page.goto(`/?query=${encodeURIComponent(book.title)}`);
    await page.getByTestId(`add-to-cart-button-${book.id}`).click();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    await page.reload();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    expect(await cartLines(page.request)).toEqual([{ bookId: book.id, quantity: 1 }]);
  });

  test('@regression three copies from the detail page give the right subtotal and can be removed', async ({ page, createBook }) => {
    const book = await createBook({ price: 12.5 });
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.quantityInput.fill('3');
    await detail.addToCart();
    await expect(detail.cartBadge).toHaveText('3');
    const cart = new CartPage(page);
    await cart.open();
    await expect(cart.quantityInput).toHaveValue('3');
    await expect(cart.totalAmount).toHaveText('$37.50');
    await cart.removeButton.click();
    await expect(cart.emptyMessage).toBeVisible();
  });

  test('@regression an out of stock book cannot be added', async ({ page, createBook }) => {
    const book = await createBook({ stockQuantity: 0 });
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await expect(detail.addToCartButton).toBeDisabled();
    await expect(detail.addToCartButton).toHaveText('Out of Stock');
  });

  test('@regression the quantity field takes what the shopper types after erasing it', async ({ page, createBook }) => {
    const book = await createBook();
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.retypeQuantity('3');
    await expect(detail.quantityInput).toHaveValue('3');
  });

  test('@regression the over stock message stays long enough to be read', async ({ page, createBook }) => {
    const book = await createBook({ stockQuantity: 2 });
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.quantityInput.fill('3');
    await detail.addToCart();
    const message = detail.toasts.filter({ hasText: 'Only 2 in stock' });
    await expect(message).toBeVisible();
    // The requirement under test is time on screen, so a fixed wait is the check itself
    await page.waitForTimeout(2000);
    await expect(message).toBeVisible({ timeout: 100 });
  });

  test('@regression a two digit quantity can be typed on the cart page', async ({ page, createBook }) => {
    const book = await createBook({ stockQuantity: 20 });
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    const cart = new CartPage(page);
    await cart.open();
    await cart.replaceQuantity('10');
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: book.id, quantity: 10 }]);
  });

  test('@regression adding from a filtered list keeps the filter', async ({ page }) => {
    await page.goto('/?category=classics');
    await page.locator('[data-testid^="add-to-cart-button-"]:enabled').first().click();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    // Give a wrong navigation the time to happen
    await page.waitForTimeout(1500);
    await expect(page).toHaveURL(/category=classics/);
  });

  test('@regression a failed cart load is not shown as an empty cart', async ({ page, createBook }) => {
    const book = await createBook();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    await page.route('**/api/cart', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    const cart = new CartPage(page);
    await cart.open();
    await expect(page.getByText('Failed to load cart')).toBeVisible();
    await expect(cart.emptyMessage).toHaveCount(0);
  });

  test('@regression guest items are added to an account cart that already has a book', async ({ page, createBook, account }) => {
    const saved = await createBook();
    const guestBook = await createBook();
    const login = new LoginPage(page);
    await page.goto('/login');
    await login.fillEmail(account.email);
    await login.fillPassword(account.password);
    await login.clickSubmitButton();
    await expect(page.getByTestId('nav-logout-button')).toBeVisible();
    await page.request.post('/api/cart', { data: { bookId: saved.id, quantity: 1 } });
    await page.getByTestId('nav-logout-button').click();
    await expect(login.navLoginButton).toBeVisible();

    await page.request.post('/api/cart', { data: { bookId: guestBook.id, quantity: 2 } });
    await page.goto('/login');
    await login.fillEmail(account.email);
    await login.fillPassword(account.password);
    await login.clickSubmitButton();
    await expect(page.getByTestId('nav-logout-button')).toBeVisible();

    await expect.poll(() => cartLines(page.request)).toEqual([
      { bookId: saved.id, quantity: 1 },
      { bookId: guestBook.id, quantity: 2 },
    ]);
  });
});
