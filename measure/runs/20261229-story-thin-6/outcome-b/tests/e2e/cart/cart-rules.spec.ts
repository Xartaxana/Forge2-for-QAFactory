import { randomUUID } from 'node:crypto';
import { test, expect } from '../../../core/fixtures/cart.fixture';
import { AdminBookFormPage } from '../../../core/pages/AdminBookFormPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { RegisterPage } from '../../../core/pages/RegisterPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CartClient } from '../../../core/clients/cartClient';
import { cfg } from '../../../core/config';

// Rules the product owner stated (answer r-xxxxxxxx/1)
test.describe('Cart / Product owner rules', () => {
  // Known bug: out/bugs/BUG-21
  test('@regression an add after the session is lost asks to sign in instead of reporting success', async ({ page, createBook, newUser }) => {
    const book = await createBook(5);
    const user = await newUser();
    await new CartClient(page.request).signIn(user.email, user.password);
    const bookDetailPage = new BookDetailPage(page);
    await bookDetailPage.open(book.id);
    await expect(bookDetailPage.addToCartButton).toBeEnabled();
    await page.context().clearCookies({ name: /session-token/ });

    await bookDetailPage.clickAddToCartButton();
    // The success message lasts 3 s, so look for it while it would still be there
    await page.waitForTimeout(1000);
    expect.soft(await bookDetailPage.toastMessage.filter({ hasText: 'added to cart' }).count()).toBe(0);
    // Either a request to sign in or the sign-in page is what the shopper must get
    await expect(async () => {
      const asked = await bookDetailPage.toastMessage.filter({ hasText: /(sign|log) ?in/i }).count();
      expect(asked > 0 || page.url().includes('/login')).toBe(true);
    }).toPass({ timeout: 4000 });
  });

  // Known bug: out/bugs/BUG-22
  test('@regression an admin saving a new title does not bring sold copies back', async ({ page, createBook, newShopper, newVerifiedUser }) => {
    const book = await createBook(15);
    const user = await newVerifiedUser();
    await new CartClient(page.request).signIn(cfg.EMAIL_USER, cfg.EMAIL_PASS);
    const adminBookFormPage = new AdminBookFormPage(page);
    await adminBookFormPage.open();
    await adminBookFormPage.clickEditBookButton(book.id);
    await expect(adminBookFormPage.stockInput).toHaveValue('15');

    const buyer = await newShopper();
    await buyer.signIn(user.email, user.password);
    await buyer.add(book.id, 2);
    expect((await buyer.placeOrder(user.email)).status()).toBe(201);

    await adminBookFormPage.fillTitle(`${book.title} renamed`);
    const saved = page.waitForResponse((r) => r.url().endsWith(`/api/books/${book.id}`) && r.request().method() === 'PUT');
    await adminBookFormPage.clickSaveBookButton();
    await saved;
    const after = await (await page.request.get(`${cfg.API_URL}/books/${book.id}`)).json();
    expect(after.stockQuantity).toBe(13);
  });

  // Known bug: out/bugs/BUG-23
  test('@regression the cart warns when stock falls below the quantity in it', async ({ page, createBook, setStock }) => {
    const book = await createBook(5);
    expect((await new CartClient(page.request).add(book.id, 3)).status()).toBe(201);
    await setStock(book.id, 1);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.quantityInputs).toHaveValue('3');
    // The wording is not specified: any word about stock or the copies left will do
    await expect(cartPage.cartPageContainer).toContainText(/in stock|out of stock|left|available/i);
  });

  // Known bug: out/bugs/BUG-24
  test('@regression two presses on Move to cart put one copy in the cart', async ({ page, createBook, newUser }) => {
    const book = await createBook(5);
    const user = await newUser();
    const cart = new CartClient(page.request);
    await cart.signIn(user.email, user.password);
    await page.request.post(`${cfg.API_URL}/wishlist`, { data: { bookId: book.id } });
    // A slow network: the add takes a second
    await page.route('**/api/cart', async (route) => {
      if (route.request().method() === 'POST') await new Promise((done) => setTimeout(done, 1000));
      await route.continue();
    });
    const wishlistPage = new WishlistPage(page);
    await wishlistPage.open();
    await wishlistPage.clickMoveButton(book.id);
    await page.waitForTimeout(200);
    // A disabled or vanished button is a fine way to refuse the second press
    await wishlistPage.moveButton(book.id).click({ timeout: 500 }).catch(() => undefined);
    await expect(wishlistPage.item(book.id)).toBeHidden();
    await page.waitForTimeout(1500);
    expect(await cart.quantityOf(book.id)).toBe(1);
  });

  // Known bug: out/bugs/BUG-25
  test('@regression the shopper is told which book was removed from the cart by deletion', async ({ page, createBook, deleteBook }) => {
    const gone = await createBook(5);
    expect((await new CartClient(page.request).add(gone.id, 1)).status()).toBe(201);
    await deleteBook(gone.id);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(page.getByText(gone.title).first()).toBeVisible();
  });

  // Known bug: out/bugs/BUG-26
  test('@regression sign-in tells the shopper that the cart was changed', async ({ page, createBook, newUser, setStock }) => {
    const trimmed = await createBook(5);
    const soldOut = await createBook(5);
    const user = await newUser();
    const cart = new CartClient(page.request);
    await cart.add(trimmed.id, 5);
    await cart.add(soldOut.id, 1);
    await setStock(trimmed.id, 2);
    await setStock(soldOut.id, 0);

    const loginPage = new LoginPage(page);
    await page.goto('/');
    await loginPage.login(user.email, user.password);
    await expect(new CatalogPage(page).navLogoutButton).toBeVisible();
    await new CatalogPage(page).clickNavCartButton();
    await expect(new CartPage(page).cartPageContainer).toBeVisible();
    expect(await cart.quantityOf(trimmed.id)).toBe(2);
    await expect.soft(page.getByText(soldOut.title).first(), 'the dropped book is named').toBeVisible();
    await expect.soft(page.getByText(/reduced|changed|only 2 /i).first(), 'the lower quantity is said').toBeVisible();
  });

  // Known bug: out/bugs/BUG-27
  test('@regression on a phone the pop-up does not cover the cart link', async ({ page, createBook }) => {
    await page.setViewportSize({ width: 375, height: 700 });
    const book = await createBook(5);
    const bookDetailPage = new BookDetailPage(page);
    await bookDetailPage.open(book.id);
    await bookDetailPage.clickAddToCartButton();
    await expect(bookDetailPage.toastMessage).toBeVisible();
    // Let the entry animation end
    await page.waitForTimeout(700);
    const toast = (await bookDetailPage.toastMessage.boundingBox())!;
    const link = (await new CatalogPage(page).navCartButton.boundingBox())!;
    const overlaps = toast.x < link.x + link.width && link.x < toast.x + toast.width && toast.y < link.y + link.height && link.y < toast.y + toast.height;
    expect(overlaps, JSON.stringify({ toast, link })).toBe(false);
  });

  // Known bug: out/bugs/BUG-28
  test('@regression a guest who registers on the way to checkout returns to checkout', async ({ page }) => {
    const email = `qa-cart-${randomUUID().slice(0, 12)}@example.com`;
    const password = `Qa!${randomUUID()}`;
    // A full load of /checkout, so that BUG-12 does not get in the way
    await page.goto('/checkout');
    const loginPage = new LoginPage(page);
    await loginPage.switchToRegisterButton.click();
    await new RegisterPage(page).register('QA Cart', email, password);
    await expect(loginPage.submitButton).toBeVisible();
    await loginPage.fillEmail(email);
    await loginPage.fillPassword(password);
    await loginPage.clickSubmitButton();
    await expect(new CatalogPage(page).navLogoutButton).toBeVisible();
    await expect(page).toHaveURL(/\/checkout$/);
  });

  // Known bug: out/bugs/BUG-30 (the label; the free shipping itself is right)
  test('@regression shipping is free from $50.00 and the label says so', async ({ page, createBook, newUser }) => {
    const book = await createBook(5);
    const user = await newUser();
    const cart = new CartClient(page.request);
    await cart.signIn(user.email, user.password);
    await cart.add(book.id, 4);
    const checkoutPage = new CheckoutPage(page);
    await checkoutPage.open();
    await expect(checkoutPage.summaryShipping).toHaveText('Free');
    await expect(checkoutPage.shippingOptions).toContainText('$50');
    await expect(checkoutPage.shippingOptions).not.toContainText(/\bover \$50/i);
  });

  test('@regression a press on a card that sold out meanwhile is refused and a fresh card is disabled', async ({ page, createBook, setStock }) => {
    const book = await createBook(5);
    const catalogPage = new CatalogPage(page);
    await catalogPage.open(`?query=${encodeURIComponent(book.title)}`);
    await expect(catalogPage.addToCartButton(book.id)).toBeEnabled();
    await setStock(book.id, 0);
    await catalogPage.clickAddToCartButton(book.id);
    await expect(catalogPage.toastMessage).toContainText('is out of stock');
    expect(await new CartClient(page.request).quantityOf(book.id)).toBe(0);
    await page.reload();
    await expect(catalogPage.addToCartButton(book.id)).toBeDisabled();
  });
});
