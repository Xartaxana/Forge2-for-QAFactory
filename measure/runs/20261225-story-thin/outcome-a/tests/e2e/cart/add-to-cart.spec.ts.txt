import { test, expect } from '@playwright/test';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CartApi } from '../../../core/clients/cartApi';
import { HomePage } from '../../../core/pages/HomePage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';

// Sign-in in this file uses the admin account (shopping works the same for it, product owner Q3); the API
// spec uses the regular user, so tests of the two files never share a cart when they run in parallel.
// Guest session: no stored login. Seeded data: book 1 "The Great Gatsby" $12.99 stock 10, book 11 out of stock.
test.use({ storageState: { cookies: [], origins: [] } });

test.describe('Cart / Add to cart (guest)', () => {
  test('@regression adding 3 copies from the detail page shows quantity 3, subtotal and badge', async ({ page }) => {
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(1);
    await detail.setQuantity(3);
    await detail.addToCart();
    await expect(detail.toast).toContainText('3 copies added to cart');
    await expect(cart.cartBadge).toHaveText('3');
    await cart.open();
    await expect(cart.quantityInput()).toHaveValue('3');
    await expect(cart.itemSubtotal()).toContainText('$38.97');
    await expect(cart.totalText).toHaveText('$38.97');
  });

  test('@regression out-of-stock book cannot be added from its page', async ({ page }) => {
    const detail = new BookDetailPage(page);
    await detail.open(11);
    await expect(detail.stockText).toContainText('Out of Stock');
    await expect(detail.addToCartButton).toBeDisabled();
    await expect(page.getByTestId('cart-count-badge')).toHaveCount(0);
  });

  test('@regression the "Only N in stock" refusal stays on screen long enough to read', async ({ page }) => {
    const detail = new BookDetailPage(page);
    await detail.open(1);
    await detail.setQuantity(11);
    await detail.addToCart();
    await expect(detail.toast).toContainText('Only 10 in stock');
    // a person needs a couple of seconds to read it; the success toast stays about 3 s
    await page.waitForTimeout(2000);
    await expect(detail.toast).toContainText('Only 10 in stock');
  });

  test('@regression a two-digit quantity can be typed into the cart page field key by key', async ({ page }) => {
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(1);
    await detail.setQuantity(3);
    await detail.addToCart();
    await cart.open();
    const qty = cart.quantityInput();
    await qty.click();
    await page.keyboard.press('Control+A');
    // each key is saved at once; type the next key only after the page took the save
    for (const key of ['1', '0']) {
      const saved = page.waitForResponse((r) => r.url().includes('/api/cart/') && r.request().method() === 'PUT');
      await page.keyboard.type(key);
      await saved;
      await page.waitForTimeout(300);
      // the person is still in the field and can type the next digit
      await expect(cart.quantityInput()).toBeFocused();
    }
    await expect(cart.totalText).toHaveText('$129.90');
    await expect(cart.cartBadge).toHaveText('10');
  });

  test('@regression guest cart is kept when signing in to an account that already has another book', async ({ page }) => {
    const account = await CartApi.create();
    try {
      await account.signIn(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
      await account.clear();
      await account.add(2, 1);

      const detail = new BookDetailPage(page);
      await detail.open(1);
      await detail.addToCart();
      await expect(page.getByTestId('cart-count-badge')).toHaveText('1');

      await page.goto('/login');
      await page.getByLabel('Email Address').fill(process.env.EMAIL_USER!);
      await page.locator('input[type=password]').fill(process.env.EMAIL_PASS!);
      await page.getByTestId('login-form').locator('button[type=submit]').click();
      await expect(page).not.toHaveURL(/\/login/);
      // guest copy of book 1 plus the account's copy of book 2
      await expect(page.getByTestId('cart-count-badge')).toHaveText('2');
    } finally {
      await account.clear();
      await account.dispose();
    }
  });

  // Product owner (Q1): adding a book must not change the shopper's place in the catalogue.
  test('@regression adding from a card keeps the chosen category in the catalogue', async ({ page }) => {
    const home = new HomePage(page);
    await page.goto('/?category=classics');
    await expect(home.bookCard(1)).toBeVisible();
    await home.addToCartButton(1).click();
    await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
    await expect(page).toHaveURL(/category=classics/);
    await expect(home.bookCard(1)).toBeVisible();
  });

  // Product owner (Q2): the person can clear a quantity field and type another number.
  test('@regression detail page quantity can be cleared and replaced: 3 in place of 1 gives 3', async ({ page }) => {
    const detail = new BookDetailPage(page);
    await detail.open(1);
    await detail.quantityInput.click();
    await page.keyboard.press('End');
    await page.keyboard.press('Backspace');
    await page.keyboard.type('3');
    await expect(detail.quantityInput).toHaveValue('3');
  });

  // AUTH.md: "Checkout needs an account: guests are redirected to sign in and return to checkout."
  test('@regression a guest who goes to checkout returns to checkout after signing in', async ({ page }) => {
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    const login = new LoginPage(page);
    const account = await CartApi.create();
    try {
      await account.signIn(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
      await account.clear();
      await detail.open(1);
      await detail.addToCart();
      await expect(page.getByTestId('cart-count-badge')).toHaveText('1');
      await cart.open();
      await cart.proceedToCheckoutButton.click();
      await expect(page).toHaveURL(/\/login\?callbackUrl=%2Fcheckout/);
      await login.submitCredentials(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
      await expect(page).toHaveURL(/\/checkout$/);
    } finally {
      await account.clear();
      await account.dispose();
    }
  });

  const SHORT_BOOK = 6; // "Brave New World", stock 9: a book of its own, this test changes stock
  // Product owner (Q7): no order is created when stock is short, and the person must clearly see
  // which book is short and how many remain.
  test('@regression checkout with short stock shows which book is short and how many remain', async ({ page }) => {
    const account = await CartApi.create();
    const admin = await CartApi.create();
    await account.signIn(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
    await admin.signIn(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
    const originalStock = (await account.book(SHORT_BOOK)).stockQuantity;
    try {
      await account.clear();
      await account.add(SHORT_BOOK, 2);
      await admin.setStock(SHORT_BOOK, 1);

      await page.goto('/login?callbackUrl=%2Fcheckout');
      await new LoginPage(page).submitCredentials(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
      const checkout = new CheckoutPage(page);
      await expect(checkout.checkoutPage).toBeVisible();
      // read from the page itself, not from the short-lived toast
      await expect(checkout.checkoutPage).toContainText('Brave New World');
      await expect(checkout.checkoutPage).toContainText(/\b1\b\s*(left|remain|available|in stock)|(left|remain|available|in stock)\D{0,20}\b1\b/i);
    } finally {
      await admin.setStock(SHORT_BOOK, originalStock);
      await account.clear();
      await account.dispose();
      await admin.dispose();
    }
  });
});
