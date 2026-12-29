import { test, expect, signInOnPage, verifiedUser } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { CartPage } from '../../../core/pages/CartPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { HomePage } from '../../../core/pages/HomePage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { cfg } from '../../../core/config';

test.describe('E2E: checkout and account', () => {
  test('@regression a guest signs in at checkout and finds the cart there', async ({ page, newBook, newUser }) => {
    const book = await newBook(12, 15);
    const user = await newUser();
    await new ShopApi(page.request).put(book.id, 2);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await cartPage.checkoutButton.click();
    await expect(page, 'the guest lands on the login page').toHaveURL(/\/login/);
    const login = new LoginPage(page);
    await login.fillEmail(user.email);
    await login.fillPassword(user.password);
    await login.clickSubmitButton();

    await expect(new NavigationBar(page).notifications.filter({ hasText: /successfully logged in/i }).first(), 'setup: sign-in finished').toBeVisible();
    await expect.soft(page, 'after sign-in the guest is on /checkout').toHaveURL(/\/checkout$/);
    // opened by address, so the subtotal is checked also when the return to checkout fails
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await expect(checkout.subtotal).toHaveText('$24.00');
  });

  test('@regression checkout shows a total above $100,000', async ({ page, newBook, newUser }) => {
    const book = await newBook(100000, 5);
    await signInOnPage(page, await newUser());
    await new ShopApi(page.request).put(book.id, 2);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await expect(checkout.subtotal).toHaveText('$200000.00');
  });

  for (const role of ['user', 'admin'] as const) {
    test(`@regression signing out hides the cart and signing in brings it back: ${role}`, async ({ page, newBook, newUser }) => {
      const a = await newBook(5, 9);
      const b = await newBook(7, 9);
      // the admin row uses the stand's admin account: its cart is emptied first and last
      const account = role === 'admin' ? { email: cfg.EMAIL_USER, password: cfg.EMAIL_PASS } : await newUser();
      await signInOnPage(page, account);
      const api = new ShopApi(page.request);
      await api.clearCart();
      const bookPage = new BookDetailPage(page);
      const catalog = new CatalogPage(page);
      const cartPage = new CartPage(page);
      const nav = new NavigationBar(page);
      const home = new HomePage(page);

      await bookPage.open(a.id);
      await bookPage.clickAddToCart();
      await expect(nav.cartBadge).toHaveText('1');
      await catalog.open(`?query=${encodeURIComponent(b.title)}`);
      await catalog.addButton(b.id).click();
      await expect(nav.cartBadge).toHaveText('2');
      await cartPage.open();
      await cartPage.quantity(a.title).press('ArrowUp');
      await expect(nav.cartBadge).toHaveText('3');
      await cartPage.removeButton(b.title).click();
      await expect(cartPage.lines).toHaveCount(1);

      await home.clickLogoutButton();
      await expect(home.navLoginButton).toBeVisible();
      await expect.soft(nav.cartBadge, 'no number on the icon after sign-out').toHaveCount(0);
      await nav.openCart();
      await expect.soft(cartPage.root).toContainText('Your cart is empty');

      await signInOnPage(page, account);
      await cartPage.open();
      await expect(cartPage.lines, 'the same lines are back').toHaveCount(1);
      await expect(cartPage.quantity(a.title)).toHaveValue('2');
      await api.clearCart();
    });
  }

  test('@regression a declined card keeps the cart and a paid order empties it', async ({ page, newBook }) => {
    const a = await newBook(10, 9);
    const b = await newBook(20, 9);
    await signInOnPage(page, verifiedUser());
    const api = new ShopApi(page.request);
    await api.clearCart();
    await api.put(a.id, 2);
    await api.put(b.id, 1);
    const checkout = new CheckoutPage(page);
    const nav = new NavigationBar(page);
    await checkout.open();
    await expect(checkout.subtotal).toHaveText('$40.00');

    await checkout.pay('4000000000000002');
    await expect(checkout.paymentError).toContainText(/declined/i);
    expect(await api.ordersWith(a.id), 'no order after the decline').toHaveLength(0);
    expect(await api.quantityOf(a.id)).toBe(2);
    expect(await api.quantityOf(b.id)).toBe(1);
    await expect(nav.cartBadge).toHaveText('3');

    await checkout.pay('4242424242424242');
    await expect.poll(async () => (await api.ordersWith(a.id)).length).toBe(1);
    const [order] = await api.ordersWith(a.id);
    expect(order.orderItems.map((i) => [i.bookId, i.quantity]).sort()).toEqual([[a.id, 2], [b.id, 1]].sort());
    expect(order.subtotal, 'order subtotal equals the cart subtotal').toBe(40);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.root).toContainText('Your cart is empty');
    await expect(nav.cartBadge).toHaveCount(0);
    await checkout.open();
    await expect(checkout.emptyText).toBeVisible();
    await expect(checkout.placeOrderButton).toBeDisabled();
  });

  test('@regression a cart that fails to load is not shown as empty', async ({ page, newBook }) => {
    const book = await newBook(4, 5);
    await new ShopApi(page.request).put(book.id, 1);
    await page.route('**/api/cart', (route) => route.fulfill({ status: 500, json: { error: 'QA forced failure' } }));
    const cartPage = new CartPage(page);
    await cartPage.open();

    await expect(new NavigationBar(page).notifications.filter({ hasText: /failed/i }), 'the shopper is told').toBeVisible();
    await expect(cartPage.root, 'the cart is not shown as empty').not.toContainText('Your cart is empty');
  });
});
