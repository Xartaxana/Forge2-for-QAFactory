import { Page } from '@playwright/test';
import { ShopApi } from '../../../core/api/ShopApi';
import { expect, test } from '../../../core/fixtures/shop.fixture';
import { BookPage } from '../../../core/pages/BookPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { HomePage } from '../../../core/pages/HomePage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { ToastList } from '../../../core/pages/ToastList';
import { WishlistPage } from '../../../core/pages/WishlistPage';

test.use({ storageState: { cookies: [], origins: [] } });

async function signInOnForm(page: Page, account: { email: string; password: string }): Promise<void> {
  const login = new LoginPage(page);
  await login.fillEmail(account.email);
  await login.fillPassword(account.password);
  await login.clickSubmitButton();
}

test('@regression  sign-in from the cart checkout button returns to checkout', async ({ page, shop }) => {
  const book = await shop.createBook('return', 10);
  const account = await shop.createShopper();
  await new ShopApi(page.request).addToCart(book.id, 2);
  const cart = new CartPage(page);
  await cart.open();
  await cart.checkoutButton.click();
  await signInOnForm(page, account);
  await expect(new HomePage(page).navLogoutButton).toBeVisible();
  await cart.expectUrl('/checkout$');
});

for (const { name, stock } of [{ name: 'a lowered quantity', stock: 2 }, { name: 'a sold-out book', stock: 0 }]) {
  test(`@regression  the shopper is told when the merge changed ${name}`, async ({ page, shop }) => {
    const book = await shop.createBook('changed', 10);
    const account = await shop.createShopper();
    await new ShopApi(page.request).addToCart(book.id, 4);
    await shop.admin.setStock(book.id, stock);
    await page.goto('/login');
    await signInOnForm(page, account);
    await expect(new LoginPage(page).successToast).toBeVisible();
    // No wording is fixed by a requirement: any notice that speaks of the change counts, now or in the cart
    const notice = /stock|cart (was|has been) (changed|updated)|(was|been) removed|no longer/i;
    const onSignIn = await new ToastList(page).message(notice).waitFor({ timeout: 3000 }).then(() => true, () => false);
    if (!onSignIn) {
      const cart = new CartPage(page);
      await cart.open();
      await expect(cart.root.getByText(notice).or(new ToastList(page).message(notice)).first()).toBeVisible({ timeout: 3000 });
    }
  });
}

// The double stands in for the network between browser and server; the server is real
for (const way of ['product page', 'card', 'wishlist'] as const) {
  for (const fault of ['server error', 'connection dropped before the server', 'connection dropped after the server'] as const) {
    test(`@regression  ${fault} while adding from the ${way}`, async ({ page, shop }) => {
      const book = await shop.createBook('fault', 10);
      const account = await shop.createShopper();
      const api = new ShopApi(page.request);
      await api.signIn(account.email, account.password);
      await api.save(book.id);
      let press: () => Promise<void>;
      if (way === 'product page') {
        const bookPage = new BookPage(page);
        await bookPage.open(book.id);
        press = () => bookPage.add();
      } else if (way === 'card') {
        const catalog = new CatalogPage(page);
        await catalog.open(`?query=${encodeURIComponent(book.title)}`);
        press = () => catalog.addButton(book.id).click();
      } else {
        const wishlist = new WishlistPage(page);
        await wishlist.open();
        press = () => wishlist.moveButton(book.id).click();
      }
      let failed = false;
      test.setTimeout(60_000);
      await page.route('**/api/cart', async (route) => {
        if (failed || route.request().method() !== 'POST') return route.continue();
        failed = true;
        if (fault === 'server error') return route.fulfill({ status: 500, json: { error: 'Internal server error' } });
        if (fault === 'connection dropped after the server') await route.fetch();
        return route.abort('internetdisconnected');
      });
      await press();
      const toasts = new ToastList(page);
      if (fault === 'server error') {
        await expect.soft(toasts.message('Internal server error')).toBeVisible();
        await expect.soft(toasts.message(/added|Moved/)).toHaveCount(0);
        await expect.soft(new HomePage(page).cartCountBadge).toHaveCount(0);
        expect.soft(await api.quantityOf(book.id)).toBe(0);
      } else {
        // The connection is back at once; the tester's window for the app to finish the add itself
        await expect.configure({ soft: true }).poll(() => api.quantityOf(book.id), { timeout: 30_000, message: 'the add is completed' }).toBe(1);
        // A blind re-send would show after the first arrival, so the line is read again
        await page.waitForTimeout(3000);
        expect.soft(await api.quantityOf(book.id), 'added once and not twice').toBeLessThanOrEqual(1);
      }
      if (way === 'wishlist') {
        const wishlist = new WishlistPage(page);
        await wishlist.open();
        await expect(wishlist.item(book.id), 'on the wishlist only while not moved').toHaveCount(fault === 'server error' ? 1 : 0);
      }
    });
  }
}

test('@regression  a failed wishlist removal does not show the book as gone', async ({ page, shop }) => {
  const book = await shop.createBook('removal', 10);
  const account = await shop.createShopper();
  const api = new ShopApi(page.request);
  await api.signIn(account.email, account.password);
  await api.save(book.id);
  const [wishlist, toasts] = [new WishlistPage(page), new ToastList(page)];
  await wishlist.open();
  await page.route('**/api/wishlist/*', (route) => route.fulfill({ status: 500, body: '' }));
  await wishlist.moveButton(book.id).click();
  await expect(toasts.all.first()).toBeVisible();
  await expect.soft(wishlist.item(book.id), 'still listed, as a reload would show it').toBeVisible({ timeout: 1000 });
  await expect(toasts.message(/fail|could not|still/i), 'the shopper is told').toBeVisible({ timeout: 2000 });
});

test('@regression  a guest cart survives reload and reopening with the saved cookies', async ({ browser, page, shop }) => {
  const book = await shop.createBook('persist', 10);
  await new ShopApi(page.request).addToCart(book.id, 2);
  const [home, cart] = [new HomePage(page), new CartPage(page)];
  await cart.open();
  await page.reload();
  await expect(home.cartCountBadge).toHaveText('2');
  const cookie = (await page.context().cookies()).find((c) => c.name === 'bookstore_session_id');
  expect(cookie?.expires ?? 0).toBeGreaterThan(Date.now() / 1000);
  const context = await browser.newContext({ storageState: await page.context().storageState() });
  expect(await new ShopApi(context.request).quantityOf(book.id)).toBe(2);
  await context.close();
});

test('@regression   the account cart follows the account and leaves the browser at sign-out', async ({ browser, page, shop }) => {
  const book = await shop.createBook('account', 10);
  const account = await shop.createShopper([[book, 2]]);
  const api = new ShopApi(page.request);
  await api.signIn(account.email, account.password);
  const home = new HomePage(page);
  await page.goto('/');
  await expect(home.cartCountBadge).toHaveText('2');
  await home.clickLogoutButton();
  await expect(home.navLoginButton).toBeVisible();
  await expect(home.cartCountBadge).toHaveCount(0);
  await api.addToCart(book.id, 1);
  const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
  const second = new ShopApi(context.request);
  await second.signIn(account.email, account.password);
  expect(await second.quantityOf(book.id), 'an add after sign-out does not reach the account').toBe(2);
  await context.close();
});

test('@regression   an order takes the current price and exactly the cart, then empties it', async ({ page, shop }) => {
  const [a, b] = [await shop.createBook('order a', 10, 20), await shop.createBook('order b', 10, 5)];
  const account = await shop.createShopper([[a, 1], [b, 3]], { verified: true });
  const api = new ShopApi(page.request);
  await api.signIn(account.email, account.password);
  await shop.admin.updateBook(a.id, { price: 25.55 });
  const cart = new CartPage(page);
  await cart.open();
  await expect.soft(cart.total).toHaveText('$40.55');
  const quote = await api.quote();
  expect.soft(quote.subtotal).toBe(40.55);
  const response = await api.order('4242424242424242');
  expect(response.status()).toBe(201);
  const [order] = await api.orders();
  expect.soft(order.orderItems.map((i) => [i.bookId, i.quantity]).sort()).toEqual([[a.id, 1], [b.id, 3]].sort());
  expect.soft([await api.stockOf(a.id), await api.stockOf(b.id)]).toEqual([9, 7]);
  expect.soft(await api.cartLines()).toEqual([]);
  await page.reload();
  await expect(new HomePage(page).cartCountBadge).toHaveCount(0);
});

test('@regression  a cart that cannot be read is not shown as empty', async ({ page, shop }) => {
  const book = await shop.createBook('unread', 5);
  await new ShopApi(page.request).addToCart(book.id, 1);
  // The server fault is the double; the cart itself is real and holds a book
  await page.route('**/api/cart', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
  const cart = new CartPage(page);
  await page.goto('/cart');
  await expect(new ToastList(page).message(/fail|error/i).first()).toBeVisible();
  await expect.soft(cart.emptyMessage, 'the shopper is not told the cart is empty').toHaveCount(0);
});

for (const change of ['a book is added', 'the price is raised'] as const) {
  test(`@regression  an order is not placed at a sum the shopper was not shown after ${change}`, async ({ page, shop }) => {
    const [first, second] = [await shop.createBook('shown', 10, 13.99), await shop.createBook('unshown', 10, 13.99)];
    const account = await shop.createShopper([[first, 1]], { verified: true });
    const api = new ShopApi(page.request);
    await api.signIn(account.email, account.password);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await expect(checkout.total).toContainText('$');
    const shown = Number((await checkout.total.innerText()).replace(/[^0-9.]/g, ''));
    if (change === 'a book is added') await api.addToCart(second.id, 1); // as another tab of the same shopper would
    else await shop.admin.updateBook(first.id, { price: 19.99 });
    const answer = page.waitForResponse((r) => r.url().endsWith('/api/orders') && r.request().method() === 'POST', { timeout: 10_000 });
    await checkout.payAndPlaceOrder();
    // A product that stops before sending the order passes too
    await answer.catch(() => undefined);
    expect((await api.orders()).filter((o) => o.totalAmount !== shown).map((o) => o.totalAmount), `shown ${shown}`).toEqual([]);
  });
}

for (const action of ['Remove', 'a quantity change'] as const) {
  test(`@regression  a stale cart tab shows the cart as it is after ${action} is refused`, async ({ page, shop }) => {
    const [gone, kept] = [await shop.createBook('stale gone', 10), await shop.createBook('stale kept', 10)];
    const api = new ShopApi(page.request);
    await api.addToCart(gone.id, 1);
    await api.addToCart(kept.id, 1);
    const [line] = await api.cartLines();
    const cart = new CartPage(page);
    await cart.open();
    await expect(cart.quantity(line.id)).toBeVisible();
    await api.removeLine(line.id); // as the first tab would
    if (action === 'Remove') await cart.removeButton(line.id).click();
    else await cart.quantity(line.id).fill('2');
    await expect(new ToastList(page).message(/fail|not found/i).first()).toBeVisible();
    await expect.soft(cart.quantity(line.id), 'the removed line leaves the page').toHaveCount(0);
    await expect(cart.total).toHaveText('$10.00');
  });
}

test('@regression  a failed merge at sign-in is told to the shopper', async ({ page, shop }) => {
  const book = await shop.createBook('unmerged', 5);
  const account = await shop.createShopper();
  await new ShopApi(page.request).addToCart(book.id, 1);
  // The server fault is the double
  await page.route('**/api/cart/merge', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
  await page.goto('/login');
  await signInOnForm(page, account);
  await expect(new LoginPage(page).successToast).toBeVisible();
  const toasts = new ToastList(page);
  // No wording is fixed: a notice that speaks of the books or the cart not being carried over counts
  await expect(toasts.message(/(book|cart|item).*(not|could|fail)|(not|could|fail).*(book|cart|item)/i).first()).toBeVisible({ timeout: 3000 });
});

test('@regression  checkout of an empty cart cannot place an order', async ({ page, shop }) => {
  const account = await shop.createShopper([], { verified: true });
  const api = new ShopApi(page.request);
  await api.signIn(account.email, account.password);
  const checkout = new CheckoutPage(page);
  await checkout.open();
  await expect(checkout.emptyMessage).toBeVisible();
  await expect.soft(checkout.placeOrderButton).toBeDisabled();
  expect.soft((await api.order('4242424242424242')).ok(), 'the order is refused').toBeFalsy();
  expect(await api.orders()).toEqual([]);
});

// The double is the server fault or the lost connection; the wishlist itself is real and holds a book
for (const fault of ['server error', 'connection lost'] as const) {
  test(`@regression  a wishlist that cannot be read (${fault}) is not shown as empty`, async ({ page, shop }) => {
    const book = await shop.createBook('unread wish', 5);
    const account = await shop.createShopper();
    const api = new ShopApi(page.request);
    await api.signIn(account.email, account.password);
    await api.save(book.id);
    await page.route('**/api/wishlist', (route) =>
      fault === 'server error'
        ? route.fulfill({ status: 500, json: { error: 'Internal server error' } })
        : route.abort('internetdisconnected'),
    );
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    const notice = /fail|error|could not|went wrong/i;
    await expect
      .soft(new ToastList(page).message(notice).or(wishlist.root.getByText(notice)).first(), 'the failed load is told')
      .toBeVisible({ timeout: 3000 });
    await expect.soft(wishlist.emptyMessage, 'the shopper is not told the wishlist is empty').toHaveCount(0);
  });
}
