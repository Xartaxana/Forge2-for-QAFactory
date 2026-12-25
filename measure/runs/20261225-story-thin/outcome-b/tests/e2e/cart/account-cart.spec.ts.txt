import { BrowserContext } from '@playwright/test';
import { test, expect, Shopper } from '../../../core/fixtures/shop.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { HomePage } from '../../../core/pages/HomePage';

const money = (n: number) => `$${n.toFixed(2)}`;

// Gives the browser the account's session without typing the form (the form sign-in itself is CHK-20).
const openAs = async (context: BrowserContext, user: Shopper) => {
  await context.addCookies((await user.ctx.storageState()).cookies);
};

// The cart page and the badge for an account. The books and accounts are the test's own (core/fixtures/shop.fixture.ts).
test.describe('E2E: account cart', () => {
  for (const c of [
    { variant: 'the account cart is empty', userQty: 0, guestQty: 2, expected: 2 },
    { variant: 'the same book is in the account cart with a higher quantity', userQty: 3, guestQty: 2, expected: 3 },
  ]) {
    test(`@e2e @cart @regression CHK-20 guest fills the cart in the browser, signs in with the form (${c.variant}): badge, cart page and server cart agree`, async ({ page, shop }) => {
      const book = await shop.makeBook(10.5, 9);
      const user = await shop.newUser();
      if (c.userQty) await user.cart.add({ bookId: book.id, quantity: c.userQty });
      const detail = new BookDetailPage(page);
      const cart = new CartPage(page);
      const login = new LoginPage(page);
      const home = new HomePage(page);

      await detail.open(book.id);
      await detail.setQuantity(c.guestQty);
      await detail.clickAddToCart();
      await expect(detail.cartBadge, 'CHK-20 base: the guest badge shows the guest quantity').toHaveText(String(c.guestQty));

      await login.login(user.email, user.password);
      await expect(login.successToast, 'CHK-20 base: the sign-in and the merge are done').toBeVisible();
      await expect(home.navProfileButton, 'CHK-20 base: the browser is signed in').toBeVisible();
      await expect(cart.cartBadge, `CHK-20.1 after sign-in the badge shows ${c.expected}`).toHaveText(String(c.expected));
      await cart.open();
      const line = cart.lineByTitle(book.title);
      await expect(line, 'CHK-20.1 the cart page has one line for the book').toHaveCount(1);
      await expect(cart.quantityOf(line), `CHK-20.1 the cart page shows quantity ${c.expected}`).toHaveValue(String(c.expected));
      await expect(cart.cartBadge, 'CHK-20.1 the badge on the cart page agrees').toHaveText(String(c.expected));
      expect(await user.cart.quantityOf(book.id), 'CHK-20.1 the server cart of the account holds the same quantity').toBe(c.expected);
    });
  }

  test('@e2e @cart @regression CHK-13 cart page shows book price, subtotal per line and a total equal to the sum', async ({ page, context, shop }) => {
    const items = [
      { book: await shop.makeBook(19.99, 9), quantity: 3 },
      { book: await shop.makeBook(0.1, 9), quantity: 3 },
    ];
    const user = await shop.newUser();
    for (const i of items) await user.cart.add({ bookId: i.book.id, quantity: i.quantity });
    await openAs(context, user);
    const cart = new CartPage(page);

    await cart.open();
    for (const i of items) {
      const line = cart.lineByTitle(i.book.title);
      await expect(line, 'CHK-13.1 the line shows the book price').toContainText(`${money(i.book.price)} each`);
      await expect(cart.subtotalOf(line), 'CHK-13.1 the subtotal is quantity x price').toContainText(money(i.book.price * i.quantity));
    }
    const sum = items.reduce((s, i) => s + Math.round(i.book.price * 100) * i.quantity, 0) / 100;
    await expect(cart.total, 'CHK-13.1 the page total is the sum of the lines').toHaveText(money(sum));
    expect(await user.cart.total(), 'CHK-13.1 the page total equals the server total').toBe(sum);
  });

  test('@e2e @cart @regression CHK-16 a book the admin deleted is gone from the cart page, which still loads with the rest', async ({ page, context, shop }) => {
    const doomed = await shop.makeBook(12, 5);
    const kept = await shop.makeBook(8, 5);
    const user = await shop.newUser();
    await user.cart.add({ bookId: doomed.id, quantity: 2 });
    await user.cart.add({ bookId: kept.id, quantity: 1 });
    await openAs(context, user);
    expect((await (await shop.books()).remove(doomed.id)).status(), 'CHK-16 base: the admin deletes the book').toBe(200);
    const cart = new CartPage(page);

    await cart.open();
    await expect(cart.root, 'CHK-16.1 the cart page loads').toBeVisible();
    await expect(cart.lineByTitle(doomed.title), 'CHK-16.1 the deleted book has no line').toHaveCount(0);
    await expect(cart.lineByTitle(kept.title), 'CHK-16.1 the other book is there').toHaveCount(1);
    await expect(cart.total, 'CHK-16.1 the total counts the remaining book').toHaveText(money(8));
    await expect(cart.cartBadge, 'CHK-16.1 the badge counts the remaining book').toHaveText('1');
  });

  test('@e2e @cart @regression CHK-26 price raised by the admin: the cart page shows the new price and total', async ({ page, context, shop }) => {
    const book = await shop.makeBook(10, 5);
    const user = await shop.newUser();
    await user.cart.add({ bookId: book.id, quantity: 2 });
    await openAs(context, user);
    expect((await (await shop.books()).update(book.id, { price: 12.5 })).status(), 'CHK-26 base: the admin raises the price').toBe(200);
    const cart = new CartPage(page);

    await cart.open();
    const line = cart.lineByTitle(book.title);
    await expect(line, 'CHK-26.1 the line shows the new price').toContainText(`${money(12.5)} each`);
    await expect(cart.subtotalOf(line), 'CHK-26.1 the subtotal uses the new price').toContainText(money(25));
    await expect(cart.total, 'CHK-26.1 the total uses the new price').toHaveText(money(25));
  });
});
