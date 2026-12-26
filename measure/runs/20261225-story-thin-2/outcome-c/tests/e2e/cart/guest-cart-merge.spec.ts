import { test, expect } from '@playwright/test';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { cfg } from '../../../core/config';

test.use({ storageState: { cookies: [], origins: [] } });

// Seeded data: book 1 "The Great Gatsby", book 7 "Moby-Dick" (stock 4), book 3 "1984".
test.describe('Cart / Guest cart merge on sign-in', () => {
  test('@regression guest items follow the person into an account that already has a cart', async ({ page }) => {
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    const login = new LoginPage(page);

    // Account side: sign in, put 1984 in the account cart, sign out
    await page.goto(cfg.BASE_URL);
    await login.login(process.env.USER_EMAIL!, process.env.USER_PASSWORD!);
    await detail.open(cfg.BASE_URL, 3);
    await detail.clickAddToCart();
    await expect(detail.toast).toContainText('Book added to cart');
    await cart.open(cfg.BASE_URL);
    await cart.byId('nav-logout-button').click();
    await expect(cart.byId('nav-login-button')).toBeVisible();

    // Guest side: two other books
    await detail.open(cfg.BASE_URL, 1);
    await detail.clickAddToCart();
    await detail.open(cfg.BASE_URL, 7);
    await detail.clickAddToCart();

    await login.login(process.env.USER_EMAIL!, process.env.USER_PASSWORD!);
    await expect(cart.byId('nav-logout-button')).toBeVisible();
    await cart.open(cfg.BASE_URL);
    await expect(cart.itemRowByTitle('1984')).toBeVisible();
    await expect(cart.itemRowByTitle('The Great Gatsby')).toBeVisible();
    await expect(cart.itemRowByTitle('Moby-Dick')).toBeVisible();
  });
});
