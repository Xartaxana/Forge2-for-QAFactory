import { test as base, expect, APIRequestContext, Page } from '@playwright/test';
import { LoginPage } from '../../../core/pages/LoginPage';
import { HomePage } from '../../../core/pages/HomePage';
import { CartPage } from '../../../core/pages/CartPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { BOOKS, addToCart, addToWishlist, cartLines, registerUser } from '../../../core/fixtures/cart.fixture';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { signInApi, createBook, updateBook, TestBook } from '../../../core/fixtures/cartAdmin.fixture';
import { cfg } from '../../../core/config';

type Fixtures = { admin: APIRequestContext; newBook: (price: number, stock: number) => Promise<TestBook> };

const test = base.extend<Fixtures>({
  admin: async ({ playwright }, use) => {
    const admin = await playwright.request.newContext();
    await signInApi(admin, cfg.EMAIL_USER, cfg.EMAIL_PASS);
    await use(admin);
    await admin.dispose();
  },
  newBook: async ({ admin }, use) => {
    const made: number[] = [];
    await use(async (price, stock) => {
      const book = await createBook(admin, price, stock);
      made.push(book.id);
      return book;
    });
    for (const id of made) await admin.delete(`${cfg.API_URL}/books/${id}`);
  },
});

test.use({ storageState: { cookies: [], origins: [] } });

async function signIn(page: Page, email: string, password: string): Promise<void> {
  await page.goto('/');
  await new LoginPage(page).login(email, password);
  await expect(new HomePage(page).navLogoutButton).toBeVisible();
}

// What the shopper must see when an add can no longer be made as the signed-in user.
async function expectRefusedAdd(page: Page, book: BookDetailPage): Promise<void> {
  await book.clickAddToCart();
  await expect
    .poll(async () => /\/login/.test(page.url()) || (await page.getByText(/sign in|log in|deactivated/i).count()) > 0)
    .toBe(true);
  await expect(page.getByText('Book added to cart')).toBeHidden();
}

test.describe('Cart / Rules agreed with the product owner', () => {
  test('@regression BUG-22 adding after the session ended asks to sign in', async ({ page }) => {
    const user = await registerUser(page.request);
    await signIn(page, user.email, user.password);
    const book = new BookDetailPage(page);
    await book.open(BOOKS.dune.id);
    await expect(book.addToCartButton).toBeEnabled();
    await page.context().clearCookies({ name: /session-token/ });
    await expectRefusedAdd(page, book);
    expect(await cartLines(page.request)).toEqual([]);
  });

  test('@regression BUG-22 a deactivated account gets no successful add', async ({ page, admin }) => {
    const user = await registerUser(page.request);
    await signIn(page, user.email, user.password);
    const session = await (await page.request.get(`${cfg.API_URL}/auth/session`)).json();
    const book = new BookDetailPage(page);
    await book.open(BOOKS.dune.id);
    await expect(book.addToCartButton).toBeEnabled();
    await expect(await admin.patch(`${cfg.API_URL}/admin/users/${session.user.id}`, { data: { active: false } })).toBeOK();
    await expectRefusedAdd(page, book);
    expect(await cartLines(page.request)).toEqual([]);
  });

  test('@regression BUG-24 a refused checkout shows the sum or says it could not be loaded', async ({ page, admin, newBook }) => {
    const book = await newBook(10, 5);
    const user = await registerUser(page.request);
    await signIn(page, user.email, user.password);
    await addToCart(page.request, book.id, 5);
    await updateBook(admin, book, { stockQuantity: 2 });
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await expect(page.getByText(/insufficient stock|in stock|left/i).first()).toBeVisible();
    await expect(page.getByTestId('checkout-summary')).toContainText(/\$\d|could not|failed/i);
  });

  test('@regression BUG-25 the shopper is told which deleted book left the cart', async ({ page, admin, newBook }) => {
    const book = await newBook(10, 5);
    await addToCart(page.request, book.id);
    const cart = new CartPage(page);
    await cart.open();
    await expect(cart.quantityInput).toBeVisible();
    await expect(await admin.delete(`${cfg.API_URL}/books/${book.id}`)).toBeOK();
    await page.reload();
    await expect(cart.cartPageElement).toBeVisible();
    await expect(page.getByText(book.title).first()).toBeVisible();
  });

  test('@regression BUG-26 the shopper is told that sign-in changed the cart', async ({ page, admin, newBook }) => {
    const cut = await newBook(10, 5);
    const soldOut = await newBook(10, 5);
    const user = await registerUser(page.request);
    await addToCart(page.request, cut.id, 5);
    await addToCart(page.request, soldOut.id);
    await updateBook(admin, cut, { stockQuantity: 2 });
    await updateBook(admin, soldOut, { stockQuantity: 0 });
    await signIn(page, user.email, user.password);
    await expect.poll(() => cartLines(page.request)).toEqual([{ bookId: cut.id, quantity: 2 }]);
    await page.getByTestId('nav-cart-button').click();
    // Judge on the cart page only: the catalog has its own "Out of Stock" labels.
    await expect(new CartPage(page).quantityInput).toBeVisible();
    await expect(page.getByText(/out of stock|removed|no longer|reduced|changed|updated/i).first()).toBeVisible();
  });

  test('@regression BUG-29 keyboard focus stays on Add to Cart after adding', async ({ page }) => {
    const book = new BookDetailPage(page);
    await book.open(BOOKS.gatsby.id);
    await book.addToCartButton.focus();
    await page.keyboard.press('Enter');
    await expect(new CartPage(page).countBadge).toHaveText('1');
    await expect(book.addToCartButton).toBeEnabled();
    await expect(book.addToCartButton).toBeFocused();
  });

  test('@regression BUG-30 keyboard focus stays on the wishlist after Move to cart', async ({ page }) => {
    const user = await registerUser(page.request);
    await signIn(page, user.email, user.password);
    await addToWishlist(page.request, BOOKS.dune.id);
    await addToWishlist(page.request, BOOKS.gatsby.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await wishlist.moveToCartButton(BOOKS.dune.id).focus();
    await page.keyboard.press('Enter');
    await expect(wishlist.moveToCartButton(BOOKS.dune.id)).toBeHidden();
    expect(await page.evaluate(() => document.activeElement?.tagName)).not.toBe('BODY');
  });
});
