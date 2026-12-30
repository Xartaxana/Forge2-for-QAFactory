import { test, expect } from '../../../core/fixtures/books.fixture';
import { HomePage } from '../../../core/pages/HomePage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { CartClient } from '../../../core/clients/cartClient';
import { signIn, signOut } from '../../../core/clients/authClient';
import { cfg } from '../../../core/config';
import { StoreClient } from '../../../core/clients/storeClient';

test.use({ storageState: { cookies: [], origins: [] } });

test.describe('E2E: cart page', () => {
  test('@regression lines and total are correct to the cent', async ({ page, shop }) => {
    const [a, b] = [await shop.book(20, 13.99), await shop.book(20, 10.99)];
    const bookPage = new BookDetailPage(page);
    await bookPage.open(a.id);
    await bookPage.typeQuantity('3');
    await bookPage.clickAddToCart();
    await expect(new HomePage(page).message('3 copies added to cart')).toBeVisible();
    const cart = new CartClient(page.request);
    await cart.put(b.id, 7);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.lines).toHaveCount(2);
    const [first, second] = await cart.lines();
    await expect(cartPage.line(first.id)).toContainText(a.title);
    await expect(cartPage.line(first.id)).toContainText('$13.99 each');
    await expect(cartPage.quantityInput(first.id)).toHaveValue('3');
    await expect(cartPage.subtotal(first.id)).toContainText('$41.97');
    await expect(cartPage.subtotal(second.id)).toContainText('$76.93');
    await expect(cartPage.total).toContainText('$118.90');
    await expect(cartPage.cartPage).toContainText('2 titles, 10 copies');
    expect(await cart.total()).toBe(118.9);
  });

  for (const row of [{ stock: 2 }, { stock: 0 }]) {
    test(`@regression stock ${row.stock} below the line quantity is said at the book`, async ({ page, shop }) => {
      const book = await shop.book(10);
      const cart = new CartClient(page.request);
      await cart.put(book.id, 4);
      await shop.update(book.id, { stockQuantity: row.stock });
      const cartPage = new CartPage(page);
      await cartPage.open();
      const [{ id }] = await cart.lines();
      await expect(cartPage.quantityInput(id), 'never changed silently').toHaveValue('4');
      await expect.soft(cartPage.line(id), 'the line says what is short').toContainText(
        row.stock ? /(only 2|2 (copies )?(are )?(available|left|in stock))/i : /out of stock/i,
      );
      if (row.stock) {
        await cartPage.quantityInput(id).fill('2');
        await expect.poll(() => cart.content()).toEqual([{ bookId: book.id, quantity: 2 }]);
      } else {
        await cartPage.clickRemove(id);
        await expect(cartPage.emptyMessage).toBeVisible();
      }
    });
  }

  test('@regression raising and lowering a line updates subtotal, total and counter', async ({ page, shop }) => {
    const book = await shop.book(30);
    const cart = new CartClient(page.request);
    await cart.put(book.id, 4);
    const cartPage = new CartPage(page);
    await cartPage.open();
    const [{ id }] = await cart.lines();
    for (const quantity of [6, 3]) {
      await cartPage.quantityInput(id).fill(String(quantity));
      await expect(cartPage.total).toContainText(`$${(quantity * 10).toFixed(2)}`);
      await expect(cartPage.subtotal(id)).toContainText(`$${(quantity * 10).toFixed(2)}`);
      await expect(new HomePage(page).cartCountBadge).toHaveText(String(quantity));
      expect(await cart.content()).toEqual([{ bookId: book.id, quantity }]);
    }
  });

  test('@regression a two-digit quantity typed over the old one is kept', async ({ page, shop }) => {
    const book = await shop.book(30);
    const cart = new CartClient(page.request);
    await cart.put(book.id, 4);
    const cartPage = new CartPage(page);
    await cartPage.open();
    const [{ id }] = await cart.lines();
    await cartPage.quantityInput(id).press('Control+A');
    await page.keyboard.type('12', { delay: 500 });
    await expect(cartPage.quantityInput(id)).toHaveValue('12');
    await expect.poll(() => cart.content()).toEqual([{ bookId: book.id, quantity: 12 }]);
  });

  for (const row of [{ value: '31', reason: /only 30 in stock/i }, { value: '0', reason: /at least 1|invalid|quantity must/i }]) {
    test(`@regression quantity ${row.value} on the cart page is refused with a reason`, async ({ page, shop }) => {
      const book = await shop.book(30);
      const cart = new CartClient(page.request);
      await cart.put(book.id, 4);
      const cartPage = new CartPage(page);
      await cartPage.open();
      const [{ id }] = await cart.lines();
      await cartPage.quantityInput(id).fill(row.value);
      await expect.soft(new HomePage(page).messageLike(row.reason), 'a reason is given').toBeVisible();
      await cartPage.open();
      await expect(cartPage.quantityInput(id), 'shown value equals the stored one').toHaveValue('4');
      expect(await cart.content()).toEqual([{ bookId: book.id, quantity: 4 }]);
    });
  }

  test('@regression removing lines empties the cart and the book can be added again', async ({ page, shop }) => {
    const [a, b] = [await shop.book(), await shop.book()];
    const cart = new CartClient(page.request);
    await cart.put(a.id);
    await cart.put(b.id);
    const cartPage = new CartPage(page);
    await cartPage.open();
    const [first, second] = await cart.lines();
    await cartPage.clickRemove(first.id);
    await expect(cartPage.lines).toHaveCount(1);
    expect(await cart.content()).toEqual([{ bookId: b.id, quantity: 1 }]);
    await cartPage.clickRemove(second.id);
    await expect(cartPage.emptyMessage).toBeVisible();
    await expect(new HomePage(page).cartCountBadge).toHaveCount(0);
    await cart.put(a.id);
    expect(await cart.content()).toEqual([{ bookId: a.id, quantity: 1 }]);
  });

  test('@regression cart and checkout show the new price and the order charges it', async ({ page, shop }) => {
    const book = await shop.book(5, 10);
    const account = await shop.account(true);
    await signIn(page.request, account.email, account.password);
    const cart = new CartClient(page.request);
    await cart.put(book.id, 2);
    await shop.update(book.id, { price: 12.5 });
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.total).toContainText('$25.00');
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await expect(checkout.subtotal).toContainText('$25.00');
    await checkout.pay('4242424242424242');
    await expect.poll(() => cart.content()).toEqual([]);
    expect((await new StoreClient(page.request).orders())[0].orderItems).toMatchObject([{ bookId: book.id, quantity: 2, price: 12.5 }]);
  });

  test('@regression a book deleted while in the cart leaves a cart that opens and can be ordered', async ({ page, shop }) => {
    const [a, b] = [await shop.book(5, 7), await shop.book(5, 10)];
    const account = await shop.account(true);
    await signIn(page.request, account.email, account.password);
    const cart = new CartClient(page.request);
    await cart.put(a.id);
    await cart.put(b.id, 2);
    await shop.remove(a.id);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.lines).toHaveCount(1);
    await expect(cartPage.total).toContainText('$20.00');
    await expect(new HomePage(page).cartCountBadge).toHaveText('2');
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await checkout.pay('4242424242424242');
    await expect.poll(() => cart.content()).toEqual([]);
  });

  test('@regression the shopper is told which deleted book left the cart', async ({ page, shop }) => {
    const [gone, kept] = [await shop.book(5, 7), await shop.book(5, 10)];
    const cart = new CartClient(page.request);
    await cart.put(gone.id, 2);
    await cart.put(kept.id);
    await shop.remove(gone.id);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await expect(cartPage.lines).toHaveCount(1);
    await expect(new HomePage(page).messageLike(new RegExp(gone.title)).first(), 'the removed book is named').toBeVisible();
  });

  test('@regression guest cart survives a reload and a reopened browser', async ({ page, shop, browser }) => {
    const book = await shop.book();
    const cart = new CartClient(page.request);
    await cart.put(book.id, 2);
    const cartPage = new CartPage(page);
    await cartPage.open();
    await page.reload();
    await expect(cartPage.lines).toHaveCount(1);
    const state = await page.context().storageState();
    expect(state.cookies.find((c) => c.name === 'bookstore_session_id')!.expires, 'not a session cookie').toBeGreaterThan(Date.now() / 1000);
    const reopened = await browser.newContext({ storageState: state, baseURL: cfg.BASE_URL });
    expect(await new CartClient(reopened.request).content()).toEqual([{ bookId: book.id, quantity: 2 }]);
    await reopened.close();
  });

  test('@regression an account cart survives sign-out and is the same on a second device; unverified and admin can add', async ({ page, shop, newRequest }) => {
    const book = await shop.book();
    const account = await shop.account();
    await signIn(page.request, account.email, account.password);
    const cart = new CartClient(page.request);
    await cart.put(book.id, 2);
    await signOut(page.request);
    await signIn(page.request, account.email, account.password);
    expect(await cart.content()).toEqual([{ bookId: book.id, quantity: 2 }]);
    const second = await newRequest();
    await signIn(second, account.email, account.password);
    expect(await new CartClient(second).content()).toEqual([{ bookId: book.id, quantity: 2 }]);
    const admin = await newRequest();
    await signIn(admin, cfg.EMAIL_USER, cfg.EMAIL_PASS);
    await new CartClient(admin).put(book.id);
    expect(await new CartClient(admin).content()).toContainEqual({ bookId: book.id, quantity: 1 });
    await new CartClient(admin).remove((await new CartClient(admin).lines()).find((l) => l.bookId === book.id)!.id);
  });
});

test.describe('E2E: add notices on a phone screen', () => {
  test.use({ viewport: { width: 375, height: 812 } });

  test('@regression notices do not hide the Cart link and its counter', async ({ page, shop }) => {
    const book = await shop.book();
    const home = new HomePage(page);
    await home.openCatalog(book.title);
    for (let copy = 1; copy <= 3; copy++) {
      await home.clickAddToCart(book.id);
      await expect(home.cartCountBadge).toHaveText(String(copy));
    }
    await expect(home.toasts).toHaveCount(3);
    await home.noticesSettled();
    expect(await home.cartLinkCovered(), 'Cart link or counter lies under a notice').toBe(false);
  });
});

test.describe('E2E: cart page that cannot load', () => {
  test('@regression a cart that failed to load is not shown as empty', async ({ page, shop }) => {
    const book = await shop.book();
    const cart = new CartClient(page.request);
    await cart.put(book.id, 2);
    await page.route('**/api/cart', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    const cartPage = new CartPage(page);
    const failed = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.status() === 500);
    await cartPage.open();
    await failed;
    await page.waitForLoadState('networkidle');
    await expect(cartPage.emptyMessage, 'the cart holds 2 copies').toHaveCount(0);
    expect(await cart.content()).toEqual([{ bookId: book.id, quantity: 2 }]);
  });
});
