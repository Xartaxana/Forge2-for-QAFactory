import { test, expect, Page } from '@playwright/test';
import { LoginPage } from '../../../core/pages/LoginPage';
import { HomePage } from '../../../core/pages/HomePage';
import { CartPage } from '../../../core/pages/CartPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { HomePageCards } from '../../../core/pages/HomePageCards';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { Toasts } from '../../../core/pages/Toasts';
import {
  BOOKS, addToCart, addToWishlist, cartLines, orders, registerUser, verifyEmail,
} from '../../../core/fixtures/cart.fixture';

// Every test starts as a guest with its own empty cart.
test.use({ storageState: { cookies: [], origins: [] } });

async function signIn(page: Page, email: string, password: string): Promise<void> {
  await page.goto('/');
  await new LoginPage(page).login(email, password);
  await expect(new HomePage(page).navLogoutButton).toBeVisible();
}

test.describe('Cart / Add to cart', () => {
  test('@smoke @regression guest adds a quantity from the book page', async ({ page }) => {
    const book = new BookDetailPage(page);
    const cart = new CartPage(page);
    await book.open(BOOKS.gatsby.id);
    await book.quantityInput.fill('3');
    await book.clickAddToCart();
    await expect(cart.countBadge).toHaveText('3');
    await cart.open();
    await expect(cart.quantityInput).toHaveValue('3');
    await expect(cart.totalText).toHaveText(`$${(BOOKS.gatsby.price * 3).toFixed(2)}`);
  });

  test('@regression out of stock book cannot be added from its page', async ({ page }) => {
    const book = new BookDetailPage(page);
    await book.open(BOOKS.outOfStock.id);
    await expect(book.addToCartButton).toHaveText('Out of Stock');
    await expect(book.addToCartButton).toBeDisabled();
    expect(await cartLines(page.request)).toEqual([]);
  });

  test('@regression guest cart is kept after sign-in to an empty account', async ({ page }) => {
    const user = await registerUser(page.request);
    await addToCart(page.request, BOOKS.dune.id, 2);
    await signIn(page, user.email, user.password);
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: BOOKS.dune.id, quantity: 2 }]);
  });

  test('@regression BUG-01 guest cart is added to an account cart that already has items', async ({ page, browser }) => {
    const user = await registerUser(page.request);
    const earlier = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const earlierPage = await earlier.newPage();
    await signIn(earlierPage, user.email, user.password);
    await addToCart(earlierPage.request, BOOKS.gatsby.id);
    await earlier.close();

    await addToCart(page.request, BOOKS.dune.id);
    await signIn(page, user.email, user.password);
    await expect.poll(() => cartLines(page.request)).toEqual([
      { bookId: BOOKS.gatsby.id, quantity: 1 },
      { bookId: BOOKS.dune.id, quantity: 1 },
    ]);
  });

  test('@regression BUG-02 stock refusal message stays readable on the book page', async ({ page }) => {
    const book = new BookDetailPage(page);
    await book.open(BOOKS.gatsby.id);
    await book.quantityInput.fill('20');
    await book.clickAddToCart();
    await expect(new Toasts(page).errorToast).toContainText('in stock');
    await page.waitForTimeout(2000); // the message is meant to be shown for 4 s
    await expect(new Toasts(page).errorToast).toBeVisible();
  });

  test('@regression BUG-03 adding from a category view keeps the view', async ({ page }) => {
    const home = new HomePageCards(page);
    await home.open('?category=fantasy');
    await home.addToCartAndSettle(BOOKS.hobbit.id);
    await expect(new CartPage(page).countBadge).toHaveText('1');
    await expect(page).toHaveURL(/category=fantasy/);
  });

  test('@regression BUG-04 a two-digit quantity can be typed in the cart', async ({ page }) => {
    const cart = new CartPage(page);
    await addToCart(page.request, BOOKS.hobbit.id, 5);
    await cart.open();
    await cart.typeQuantity('12');
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: BOOKS.hobbit.id, quantity: 12 }]);
  });

  test('@regression BUG-05 erasing the quantity on the book page and typing 3 gives 3', async ({ page }) => {
    const book = new BookDetailPage(page);
    await book.open(BOOKS.gatsby.id);
    await book.retypeQuantity('3');
    await expect(book.quantityInput).toHaveValue('3');
  });

  test('@regression BUG-07 a failed cart merge is not silent', async ({ page }) => {
    const user = await registerUser(page.request);
    await addToCart(page.request, BOOKS.dune.id);
    await page.route('**/api/cart/merge', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    await signIn(page, user.email, user.password);
    const kept = async () =>
      (await cartLines(page.request)).length === 1 ||
      (await new Toasts(page).errorToast.count()) > 0;
    await expect.poll(kept).toBe(true);
  });

  test('@regression BUG-08 a cart that failed to load is not shown as empty', async ({ page }) => {
    const cart = new CartPage(page);
    await addToCart(page.request, BOOKS.dune.id);
    await page.route('**/api/cart', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    await cart.open();
    await expect(cart.loadError).toBeVisible();
    await expect(cart.emptyMessage).toBeHidden();
  });

  test('@regression BUG-09 move to cart reports a failed request', async ({ page }) => {
    const user = await registerUser(page.request);
    await signIn(page, user.email, user.password);
    await addToWishlist(page.request, BOOKS.dune.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await page.route('**/api/cart', (route) =>
      route.request().method() === 'POST' ? route.abort() : route.continue());
    await wishlist.moveToCartButton(BOOKS.dune.id).click();
    await expect(new Toasts(page).errorToast).toBeVisible();
  });

  test('@regression a catalog card adds one copy', async ({ page }) => {
    const home = new HomePageCards(page);
    await home.open('?query=Gatsby');
    await home.addToCartButton(BOOKS.gatsby.id).click();
    await expect(new CartPage(page).countBadge).toHaveText('1');
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: BOOKS.gatsby.id, quantity: 1 }]);
  });

  test('@regression move to cart takes a book from the wishlist into the cart', async ({ page }) => {
    const user = await registerUser(page.request);
    await signIn(page, user.email, user.password);
    await addToWishlist(page.request, BOOKS.dune.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await wishlist.moveToCartButton(BOOKS.dune.id).click();
    await expect(wishlist.moveToCartButton(BOOKS.dune.id)).toBeHidden();
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: BOOKS.dune.id, quantity: 1 }]);
  });

  test('@regression a cart line can be changed and removed on the cart page', async ({ page }) => {
    const cart = new CartPage(page);
    await addToCart(page.request, BOOKS.hobbit.id, 2);
    await cart.open();
    await cart.quantityInput.fill('5');
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: BOOKS.hobbit.id, quantity: 5 }]);
    await cart.clickRemoveButton();
    await expect(cart.emptyMessage).toBeVisible();
    await expect.poll(() => cartLines(page.request)).toEqual([]);
  });

  test('@regression sign-in merge keeps the higher quantity of the same book', async ({ page, browser }) => {
    const user = await registerUser(page.request);
    const earlier = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const earlierPage = await earlier.newPage();
    await signIn(earlierPage, user.email, user.password);
    await addToCart(earlierPage.request, BOOKS.gatsby.id, 1);
    await earlier.close();

    await addToCart(page.request, BOOKS.gatsby.id, 3);
    await signIn(page, user.email, user.password);
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: BOOKS.gatsby.id, quantity: 3 }]);
  });

  test('@regression BUG-10 guest who proceeds to checkout reaches it after sign-in', async ({ page }) => {
    const user = await registerUser(page.request);
    await addToCart(page.request, BOOKS.dune.id);
    const cart = new CartPage(page);
    await cart.open();
    await cart.clickProceedToCheckoutButton();
    const login = new LoginPage(page);
    await login.fillEmail(user.email);
    await login.fillPassword(user.password);
    await login.clickSubmitButton();
    await expect(new HomePage(page).navLogoutButton).toBeVisible();
    await expect(new CheckoutPage(page).form).toBeVisible({ timeout: 10_000 });
  });

  test('@regression BUG-11 an order never costs more than the checkout showed', async ({ page }) => {
    const user = await registerUser(page.request);
    await verifyEmail(page.request, user.email);
    await signIn(page, user.email, user.password);
    await addToCart(page.request, BOOKS.dune.id);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await expect(checkout.summaryTotal).toHaveText(/\$\d/);
    const shown = (await checkout.summaryTotal.innerText()).trim();
    await addToCart(page.request, BOOKS.gatsby.id); // as from a second tab
    await checkout.fillDelivery('1 Test Street');
    await checkout.fillCard('4242424242424242');
    await checkout.clickPlaceOrderButton();
    // Either an order is placed or the page shows the new total; then judge what was charged.
    await expect.poll(async () =>
      (await orders(page.request)).length > 0 ||
      ((await checkout.summaryTotal.innerText()).trim() !== shown)).toBe(true);
    for (const order of await orders(page.request)) {
      expect(`$${order.totalAmount.toFixed(2)}`).toBe(shown);
    }
  });
});
