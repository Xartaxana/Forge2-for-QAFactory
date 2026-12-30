import { test, expect } from '@playwright/test';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { cfg } from '../../../core/config';

// Guest visitor: no stored login
test.use({ storageState: { cookies: [], origins: [] } });

// Seeded data: book 1 "The Great Gatsby" $12.99 stock 10; book 7 "Moby-Dick" stock 4; book 11 stock 0.
test.describe('Cart / Add to cart from the book page', () => {
  test('@regression guest adds 3 copies and the cart shows quantity 3 and the right subtotal', async ({ page }) => {
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(cfg.BASE_URL, 1);
    await detail.setQuantity(3);
    await detail.clickAddToCart();
    await expect(detail.toast).toContainText('3 copies added to cart');
    await cart.open(cfg.BASE_URL);
    await expect(cart.quantityInputByTitle('The Great Gatsby')).toHaveValue('3');
    await expect(cart.subtotalByTitle('The Great Gatsby')).toContainText('$38.97');
    await expect(cart.totalLabel).toHaveText('$38.97');
  });

  test('@regression out-of-stock book cannot be added: button disabled and says Out of Stock', async ({ page }) => {
    const detail = new BookDetailPage(page);
    await detail.open(cfg.BASE_URL, 11);
    await expect(detail.addToCartButton).toBeDisabled();
    await expect(detail.addToCartButton).toHaveText(/Out of Stock/);
  });

  test('@regression over-stock error stays on screen long enough to read (at least 2 s)', async ({ page }) => {
    const detail = new BookDetailPage(page);
    await detail.open(cfg.BASE_URL, 7);
    await detail.setQuantity(9);
    await detail.clickAddToCart();
    await expect(detail.toast).toContainText('Only 4 in stock');
    await page.waitForTimeout(2000);
    await expect(detail.toast).toContainText('Only 4 in stock');
  });
});

test.describe('Cart / Cart page quantity field', () => {
  test.beforeEach(async ({ page }) => {
    const detail = new BookDetailPage(page);
    await detail.open(cfg.BASE_URL, 1);
    await detail.clickAddToCart();
    await expect(detail.toast).toContainText('Book added to cart');
  });

  test('@regression typing a second digit of the quantity keeps the focus in the field', async ({ page }) => {
    const cart = new CartPage(page);
    await cart.open(cfg.BASE_URL);
    const input = cart.quantityInputByTitle('The Great Gatsby');
    await input.click();
    await page.keyboard.press('End');
    await page.keyboard.type('0');
    await expect(input).toHaveValue('10');
    await expect(input).toBeFocused();
  });

  test('@regression erasing the quantity does not show a validation error toast', async ({ page }) => {
    const cart = new CartPage(page);
    await cart.open(cfg.BASE_URL);
    const input = cart.quantityInputByTitle('The Great Gatsby');
    await input.click();
    await page.keyboard.press('End');
    const update = page.waitForResponse((res) => res.url().includes('/api/cart/') && res.request().method() === 'PUT');
    await page.keyboard.press('Backspace');
    await update; // the page sent a quantity update for the empty field
    await page.waitForTimeout(700); // time for the page to show the answer
    // a snapshot, not a retrying assertion: toHaveCount(0) would wait for the toast to expire and pass
    expect(await cart.toast.filter({ hasText: 'Valid quantity is required' }).count()).toBe(0);
  });
});
