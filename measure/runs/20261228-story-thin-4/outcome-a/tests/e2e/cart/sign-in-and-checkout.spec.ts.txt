import { test, expect } from '../../../core/fixtures/books.fixture';
import { HomePage } from '../../../core/pages/HomePage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { RegisterPage } from '../../../core/pages/RegisterPage';
import { ResetPasswordPage } from '../../../core/pages/ResetPasswordPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { CartClient } from '../../../core/clients/cartClient';
import { signIn } from '../../../core/clients/authClient';
import { randomUUID } from 'crypto';
import { StoreClient } from '../../../core/clients/storeClient';

test.use({ storageState: { cookies: [], origins: [] } });

test.describe('E2E: guest cart through each road to sign-in', () => {
  for (const road of ['login page', 'redirect from /checkout', 'registration', 'password reset'] as const) {
    test(`@regression guest book arrives once through ${road} and stays with that account`, async ({ page, shop, newRequest }) => {
      const book = await shop.book();
      const cart = new CartClient(page.request);
      await cart.put(book.id);
      // what the account must hold afterwards, in book order
      const held = [{ bookId: book.id, quantity: 1 }];
      const login = new LoginPage(page);
      const home = new HomePage(page);
      let email: string;
      let password: string;
      if (road === 'registration') {
        email = `qa-cart-${randomUUID().slice(0, 12)}@example.com`;
        password = `Qa!${randomUUID().slice(0, 12)}`;
        await new RegisterPage(page).open();
        await new RegisterPage(page).register(email, password);
        await expect(login.emailInput.or(home.navLogoutButton)).toBeVisible();
      } else {
        ({ email, password } = await shop.account());
        if (road === 'login page') {
          // this account already holds another book
          const own = await shop.book();
          const setup = await newRequest();
          await signIn(setup, email, password);
          await new CartClient(setup).put(own.id);
          held.push({ bookId: own.id, quantity: 1 });
        }
        if (road === 'password reset') {
          await new StoreClient(page.request).forgotPassword(email);
          password = `Qa!${randomUUID().slice(0, 12)}`;
          await new ResetPasswordPage(page).reset(await shop.mailedPath(email, 'reset-password'), password);
          await expect(login.emailInput).toBeVisible();
        } else {
          await page.goto(road === 'login page' ? '/login' : '/checkout');
        }
      }
      if (await login.emailInput.isVisible()) await login.submitCredentials(email, password);
      await expect(home.navLogoutButton).toBeVisible();
      await expect.soft(home.cartCountBadge).toHaveText(String(held.length));
      const arrived = await cart.content();
      expect.soft(arrived, 'guest book and account books').toEqual(held);

      await home.clickLogoutButton();
      await expect(home.navLoginButton).toBeVisible();
      await page.goto('/login');
      await login.submitCredentials(email, password);
      await expect(home.navLogoutButton).toBeVisible();
      expect(await cart.content(), 'not merged twice').toEqual(arrived);

      await home.clickLogoutButton();
      await expect(home.navLoginButton).toBeVisible();
      const other = await shop.account();
      await page.goto('/login');
      await login.submitCredentials(other.email, other.password);
      await expect(home.navLogoutButton).toBeVisible();
      expect(await cart.content(), 'not handed to the next account').toEqual([]);
    });
  }
});

test.describe('E2E: sign-in merge tells what it changed', () => {
  // guest and account copies of the book, its stock at sign-in, copies expected; other = a second guest book that merges
  for (const row of [
    { name: 'a lowered quantity', guest: 4, mine: 0, stock: 2, expected: 2, other: false, told: /\b2\b/ },
    { name: 'a lowered account line', guest: 1, mine: 4, stock: 2, expected: 2, other: false, told: /\b2\b/ },
    { name: 'a left-out book', guest: 4, mine: 0, stock: 0, expected: 0, other: true, told: /out of stock/i },
    { name: 'nothing changed', guest: 4, mine: 0, stock: 10, expected: 4, other: false, told: null },
  ]) {
    test(`@regression sign-in after ${row.name}`, async ({ page, shop, newRequest }) => {
      const book = await shop.book(10);
      const other = await shop.book(10);
      const account = await shop.account();
      if (row.mine) {
        const setup = await newRequest();
        await signIn(setup, account.email, account.password);
        await new CartClient(setup).put(book.id, row.mine);
      }
      const cart = new CartClient(page.request);
      await cart.put(book.id, row.guest);
      if (row.other) await cart.put(other.id);
      await shop.update(book.id, { stockQuantity: row.stock });
      const login = new LoginPage(page);
      await page.goto('/login');
      await login.submitCredentials(account.email, account.password);
      await expect(new HomePage(page).navLogoutButton).toBeVisible();
      const notice = new HomePage(page).noticeAbout(book.title);
      if (!row.told) await expect(notice).toHaveCount(0);
      else await expect.soft(notice, 'the shopper is told which book').toContainText(row.told);
      expect(await cart.content()).toEqual([
        ...(row.expected ? [{ bookId: book.id, quantity: row.expected }] : []),
        ...(row.other ? [{ bookId: other.id, quantity: 1 }] : []),
      ]);
    });
  }
});

test.describe('E2E: sign-in merge that fails', () => {
  test('@regression a failed merge is told and the guest book never goes to the next account', async ({ page, shop }) => {
    const book = await shop.book();
    const account = await shop.account();
    const cart = new CartClient(page.request);
    await cart.put(book.id, 2);
    await page.route('**/api/cart/merge', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    const login = new LoginPage(page);
    const home = new HomePage(page);
    await page.goto('/login');
    await login.submitCredentials(account.email, account.password);
    await expect(home.navLogoutButton).toBeVisible();
    if ((await cart.content()).length === 0) {
      const notice = page.locator('[data-sonner-toast], [role="alert"]').filter({ hasText: /cart/i });
      await expect.soft(notice, 'the shopper is told the guest cart did not arrive').toBeVisible();
    }
    await page.unroute('**/api/cart/merge');
    await home.clickLogoutButton();
    await expect(home.navLoginButton).toBeVisible();
    const other = await shop.account();
    await page.goto('/login');
    await login.submitCredentials(other.email, other.password);
    await expect(home.navLogoutButton).toBeVisible();
    expect(await cart.content(), 'not handed to the next account').toEqual([]);
  });
});

test.describe('E2E: checkout with the added books', () => {
  test('@regression guest sent to sign in from the cart returns to checkout with the books', async ({ page, shop }) => {
    const book = await shop.book();
    const account = await shop.account();
    const cart = new CartClient(page.request);
    await cart.put(book.id);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await cartPage.checkoutButton.click();
    const login = new LoginPage(page);
    await login.submitCredentials(account.email, account.password);
    await expect(new HomePage(page).navLogoutButton).toBeVisible();
    await expect(new CheckoutPage(page).checkoutPage, 'back on checkout').toBeVisible();
    expect(await cart.content()).toEqual([{ bookId: book.id, quantity: 1 }]);
  });

  for (const row of [
    { name: 'the price rose', price: 20, extra: 0 },
    { name: 'copies were added elsewhere', price: 10, extra: 3 },
  ]) {
    test(`@regression Place Order after ${row.name} warns and charges only on confirmation`, async ({ page, shop }) => {
      const book = await shop.book(10, 10);
      const account = await shop.account(true);
      await signIn(page.request, account.email, account.password);
      const cart = new CartClient(page.request);
      await cart.put(book.id);
      const checkout = new CheckoutPage(page);
      await checkout.open();
      await expect(checkout.subtotal, 'the total the shopper sees').toContainText('$10.00');
      if (row.extra) await cart.put(book.id, row.extra);
      else await shop.update(book.id, { price: row.price });
      await checkout.pay('4242424242424242');
      await expect(checkout.changeNotice.or(checkout.orderPlaced).first()).toBeVisible();
      const store = new StoreClient(page.request);
      expect(await store.orders(), 'nothing charged before the shopper confirms').toEqual([]);
      await expect(checkout.changeNotice.first(), 'the shopper is told').toBeVisible();
      await expect(checkout.subtotal, 'the new total is shown').toContainText(`$${(row.price * (1 + row.extra)).toFixed(2)}`);
      await checkout.placeOrderButton.click();
      await expect.poll(async () => (await store.orders()).length).toBe(1);
      expect((await store.orders())[0].orderItems).toMatchObject([{ bookId: book.id, quantity: 1 + row.extra, price: row.price }]);
    });
  }

  test('@regression declined payment keeps the cart; paid order holds the books and empties it', async ({ page, shop }) => {
    const [a, b] = [await shop.book(5, 13.99), await shop.book(5, 10.99)];
    const account = await shop.account(true);
    await signIn(page.request, account.email, account.password);
    const cart = new CartClient(page.request);
    await cart.put(a.id, 2);
    await cart.put(b.id, 1);
    const stock = (id: number) => new StoreClient(page.request).stock(id);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await checkout.pay('4000000000000002');
    await expect(checkout.paymentError).toContainText(/declined/i);
    expect(await cart.content()).toEqual([{ bookId: a.id, quantity: 2 }, { bookId: b.id, quantity: 1 }]);
    expect([await stock(a.id), await stock(b.id)]).toEqual([5, 5]);
    await checkout.pay('4242424242424242');
    await expect.poll(() => cart.content()).toEqual([]);
    await expect(new HomePage(page).cartCountBadge).toHaveCount(0);
    expect((await new StoreClient(page.request).orders())[0].orderItems).toMatchObject([
      { bookId: a.id, quantity: 2, price: 13.99 },
      { bookId: b.id, quantity: 1, price: 10.99 },
    ]);
    expect([await stock(a.id), await stock(b.id)]).toEqual([3, 4]);
  });
});
