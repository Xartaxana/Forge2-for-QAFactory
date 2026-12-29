import { test, expect } from '../../../core/fixtures/cart.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CartClient } from '../../../core/clients/cartClient';
import { cfg } from '../../../core/config';

test.describe('Cart / Add to cart', () => {
  test('@smoke @regression guest adds from a catalog card and the cart survives a reload', async ({ page, createBook }) => {
    const book = await createBook(5);
    const catalogPage = new CatalogPage(page);
    await catalogPage.open(`?query=${encodeURIComponent(book.title)}`);
    await catalogPage.clickAddToCartButton(book.id);
    await expect(catalogPage.toastMessage).toContainText('Book added to cart');
    await expect(catalogPage.cartCountBadge).toHaveText('1');
    await page.reload();
    await expect(catalogPage.cartCountBadge).toHaveText('1');
  });

  test('@smoke @regression three copies added on the book page show in the cart with their subtotal', async ({ page, createBook }) => {
    const book = await createBook(5);
    const bookDetailPage = new BookDetailPage(page);
    await bookDetailPage.open(book.id);
    await bookDetailPage.setQuantity(3);
    await bookDetailPage.clickAddToCartButton();
    await expect(bookDetailPage.cartCountBadge).toHaveText('3');

    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.quantityInputs).toHaveValue('3');
    await expect(cartPage.subtotals).toContainText('$37.50');
    await expect(cartPage.totalAmount).toHaveText('$37.50');
  });

  test('@regression a sold-out book cannot be added', async ({ page, createBook }) => {
    const book = await createBook(0);
    const bookDetailPage = new BookDetailPage(page);
    await bookDetailPage.open(book.id);
    await expect(bookDetailPage.addToCartButton).toBeDisabled();
    await expect(bookDetailPage.addToCartButton).toHaveText('Out of Stock');
    await expect(bookDetailPage.quantityInput).toBeDisabled();
  });

  // Known bug: out/bugs/BUG-03
  test('@regression the quantity field on the book page takes what is typed after erasing it', async ({ page, createBook }) => {
    const book = await createBook(20);
    const bookDetailPage = new BookDetailPage(page);
    await bookDetailPage.open(book.id);
    await bookDetailPage.quantityInput.click();
    await page.keyboard.press('ControlOrMeta+A');
    await page.keyboard.press('Backspace');
    await page.keyboard.press('3');
    await expect(bookDetailPage.quantityInput).toHaveValue('3');
  });

  // Known bug: out/bugs/BUG-04
  test('@regression a two-digit quantity can be typed in the cart', async ({ page, createBook }) => {
    const book = await createBook(30);
    const bookDetailPage = new BookDetailPage(page);
    await bookDetailPage.open(book.id);
    await bookDetailPage.clickAddToCartButton();
    await expect(bookDetailPage.cartCountBadge).toHaveText('1');

    const cartPage = new CartPage(page);
    await cartPage.open();
    await cartPage.quantityInputs.click();
    await page.keyboard.press('ControlOrMeta+A');
    await page.keyboard.press('2');
    // A person's pause between two keys
    await page.waitForTimeout(400);
    await page.keyboard.press('0');
    await expect(cartPage.quantityInputs).toHaveValue('20');
    const cart = new CartClient(page.request);
    await expect.poll(() => cart.quantityOf(book.id)).toBe(20);
  });

  // Known bug: out/bugs/BUG-05
  test('@regression the not-enough-stock message stays long enough to be read', async ({ page, createBook }) => {
    const book = await createBook(1);
    const bookDetailPage = new BookDetailPage(page);
    await bookDetailPage.open(book.id);
    await bookDetailPage.clickAddToCartButton();
    await expect(bookDetailPage.cartCountBadge).toHaveText('1');
    await bookDetailPage.clickAddToCartButton();
    const refusal = bookDetailPage.toastMessage.filter({ hasText: 'Only 1 in stock' });
    await expect(refusal).toBeVisible();
    // Other error messages of the app stay 4 s; 2 s is a lenient floor
    await page.waitForTimeout(2000);
    await expect(refusal).toBeVisible();
  });

  // Known bug: out/bugs/BUG-06
  test('@regression adding from a category keeps the shopper in that category', async ({ page }) => {
    const catalogPage = new CatalogPage(page);
    await catalogPage.open('?category=poetry');
    await expect(catalogPage.booksCountHeading).toContainText('Poetry');
    await catalogPage.clickFirstEnabledAddToCartButton();
    await expect(catalogPage.cartCountBadge).toHaveText('1');
    // The wrong redirect follows the add at once; give it time to happen
    await page.waitForTimeout(1500);
    await expect(page).toHaveURL(/category=poetry/);
    await expect(catalogPage.booksCountHeading).toContainText('Poetry');
  });

  // Known bug: out/bugs/BUG-07
  test('@regression a cart that failed to load is not shown as empty', async ({ page }) => {
    await page.route('**/api/cart', (route) =>
      route.fulfill({ status: 500, json: { error: 'Internal server error' } }),
    );
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.errorToast).toBeVisible();
    await expect(cartPage.emptyCartMessage).toBeHidden();
  });
});

test.describe('Cart / Wishlist move to cart', () => {
  test('@regression a saved book moves to the cart and leaves the wishlist', async ({ page, createBook, newUser }) => {
    const book = await createBook(5);
    const user = await newUser();
    const loginPage = new LoginPage(page);
    await page.goto('/');
    await loginPage.login(user.email, user.password);
    const catalogPage = new CatalogPage(page);
    await expect(catalogPage.navLogoutButton).toBeVisible();
    expect((await page.request.post(`${cfg.API_URL}/wishlist`, { data: { bookId: book.id } })).ok()).toBe(true);

    expect(await (await page.request.get(`${cfg.API_URL}/wishlist`)).text()).toContain(book.title);

    const wishlistPage = new WishlistPage(page);
    await wishlistPage.open();
    await wishlistPage.clickMoveButton(book.id);
    await expect(wishlistPage.item(book.id)).toBeHidden();
    await expect(wishlistPage.cartCountBadge).toHaveText('1');
    // Read both back: the screen hides the row by itself
    expect(await new CartClient(page.request).quantityOf(book.id)).toBe(1);
    await expect
      .poll(async () => (await page.request.get(`${cfg.API_URL}/wishlist`)).text())
      .not.toContain(book.title);
  });
});

test.describe('Cart / From the cart to the order', () => {
  // Story XPANBFLFA-44 QA note: "Validate price sync with backend"
  test('@regression the cart shows the price as it is now', async ({ page, createBook, setPrice }) => {
    const book = await createBook(5);
    const cart = new CartClient(page.request);
    expect((await cart.add(book.id, 2)).status()).toBe(201);
    await setPrice(book.id, 20);

    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.subtotals).toContainText('$40.00');
    await expect(cartPage.totalAmount).toHaveText('$40.00');
  });

  // Known bug: out/bugs/BUG-12
  test('@regression a guest sent to sign in from the cart lands on checkout', async ({ page, createBook, newUser }) => {
    const book = await createBook(5);
    const user = await newUser();
    const catalogPage = new CatalogPage(page);
    await catalogPage.open(`?query=${encodeURIComponent(book.title)}`);
    await catalogPage.clickAddToCartButton(book.id);
    await expect(catalogPage.cartCountBadge).toHaveText('1');
    await catalogPage.clickNavCartButton();

    const cartPage = new CartPage(page);
    await cartPage.clickProceedToCheckoutButton();
    const loginPage = new LoginPage(page);
    await loginPage.fillEmail(user.email);
    await loginPage.fillPassword(user.password);
    await loginPage.clickSubmitButton();
    await expect(catalogPage.navLogoutButton).toBeVisible();
    await expect(page).toHaveURL(/\/checkout$/);
  });

  // Known bug: out/bugs/BUG-15
  test('@regression the order is never charged a total the checkout did not show', async ({ page, createBook, newVerifiedUser }) => {
    const book = await createBook(10);
    const user = await newVerifiedUser();
    const cart = new CartClient(page.request);
    await cart.signIn(user.email, user.password);
    await cart.add(book.id, 1);

    const checkoutPage = new CheckoutPage(page);
    await checkoutPage.open();
    await expect(checkoutPage.summaryTotal).toContainText('$');
    const shown = Number((await checkoutPage.summaryTotal.innerText()).replace(/[^0-9.]/g, ''));
    // The cart changes elsewhere while this checkout stays open
    await cart.add(book.id, 3);
    await checkoutPage.fillName('QA Cart');
    await checkoutPage.fillAddress('1 Test Street');
    await checkoutPage.fillCard('4242424242424242', '12/34', '123');
    const answer = page.waitForResponse((r) => r.url().endsWith('/api/orders') && r.request().method() === 'POST', { timeout: 10_000 }).catch(() => null);
    await checkoutPage.clickPlaceOrderButton();
    await answer;
    // Refusing and showing the new total is as good as charging the shown one
    for (const order of await cart.orders()) expect(order.totalAmount).toBe(shown);
  });
});
