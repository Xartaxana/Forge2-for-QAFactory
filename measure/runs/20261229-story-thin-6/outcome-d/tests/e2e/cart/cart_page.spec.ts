import { test, expect } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { browserApi, signInFromNavbar, openAsGuest, settle, sentQuantities } from '../../../core/utils/cartUi';

test.describe('E2E: book page quantity', () => {
  for (const { name, enter, shown } of [
    { name: 'typed over', enter: 'typeQuantity', shown: '3' },
    { name: 'erased and retyped', enter: 'eraseAndType', shown: '3' },
  ] as const) {
    test(`@regression @e2e book page adds exactly what the quantity field shows (${name})`, async ({ page, shop }) => {
      const detail = new BookDetailPage(page);
      const book = await shop.book({ stockQuantity: 20 });
      await detail.open(book.id);
      const sent = sentQuantities(page);
      await detail[enter]('3');
      await expect.soft(detail.quantityInput, 'field shows what was typed').toHaveValue(shown);
      await detail.addButton.click();
      await expect.poll(() => sent.length, { message: 'the add was sent' }).toBe(1);
      expect.soft(sent.filter((q) => !(Number.isInteger(q) && (q as number) >= 1)), 'only whole numbers of at least 1 are sent').toEqual([]);
      await expect.poll(() => browserApi(page).quantities(), { message: 'adds 3' }).toEqual([[book.id, 3]]);
    });
  }

  test('@regression @e2e a wrong quantity is rejected with a message and adds nothing', async ({ page, shop }) => {
    test.setTimeout(90_000);
    const detail = new BookDetailPage(page);
    const nav = new NavigationBar(page);
    const api = browserApi(page);
    const sent = sentQuantities(page);
    for (const value of ['0', '-1', '1.5', 'abc']) {
      const book = await shop.book({ stockQuantity: 20 });
      await api.clear();
      await detail.open(book.id);
      await detail.typeQuantity(value);
      await detail.addButton.click();
      await settle(page);
      await expect.soft(nav.errorToasts.filter({ hasText: /quantity|number/i }).first(), `${value}: rejected with a message`).toBeVisible({ timeout: 2_000 });
      expect.soft(await api.quantities(), `${value}: nothing added`).toEqual([]);
    }
    expect.soft(sent.filter((q) => !(Number.isInteger(q) && (q as number) >= 1)), 'only whole numbers of at least 1 are sent').toEqual([]);
  });
});

test.describe('E2E: cart page', () => {
  test('@regression @e2e cart amounts are exact and follow the current price', async ({ page, shop }) => {
    const account = await shop.account();
    await signInFromNavbar(page, account);
    const api = browserApi(page);
    const cent = await shop.book({ price: 0.1 });
    const many = await shop.book({ price: 19.99, stockQuantity: 999 });
    const free = await shop.book({ price: 0 });
    const dear = await shop.book({ price: 100000 });
    const lines = [await api.addOk(cent, 3), await api.addOk(many, 999), await api.addOk(free, 1), await api.addOk(dear, 1)];
    const cart = new CartPage(page);
    await cart.open();
    for (const [i, subtotal] of ['$0.30', '$19970.01', '$0.00', '$100000.00'].entries()) {
      await expect.soft(cart.subtotal(lines[i].id), 'subtotal').toContainText(subtotal);
    }
    await expect.soft(cart.total).toHaveText('$119970.31');
    expect.soft(await api.total(), 'API total').toBe(119970.31);
    expect.soft((await (await api.quote()).json()).subtotal, 'quote subtotal').toBe(119970.31);
    await shop.update(cent, { price: 0.25 });
    await page.reload();
    await expect.soft(cart.line(lines[0].id), 'current price').toContainText('$0.25 each');
    await expect.soft(cart.total).toHaveText('$119970.76');
  });

  test('@regression @e2e guest and account carts persist', async ({ page, shop, browser }) => {
    const book = await shop.book();
    const api = browserApi(page);
    await openAsGuest(page);
    await api.addOk(book, 2);
    const stored = await page.context().storageState();
    const later = await browser.newContext({ storageState: stored });
    expect.soft(await new ShopApi(later.request).quantities(), 'guest: later visit').toEqual([[book.id, 2]]);
    await later.close();
    await page.reload();
    expect.soft(await api.quantities(), 'guest: reload').toEqual([[book.id, 2]]);

    const account = await shop.account();
    const user = await ShopApi.signedIn(account);
    await user.addOk(book, 2);
    const nav = new NavigationBar(page);
    await page.context().clearCookies();
    await signInFromNavbar(page, account);
    await nav.logoutButton.click();
    await expect(nav.loginButton).toBeVisible();
    await expect.soft(nav.cartBadge, 'after sign-out: badge gone').toHaveCount(0);
    expect.soft(await api.quantities(), 'after sign-out: no account line').toEqual([]);
    await signInFromNavbar(page, account);
    await expect.soft(nav.cartBadge).toHaveText('2');
    expect((await (await ShopApi.signedIn(account)).quantities()), 'another browser').toEqual([[book.id, 2]]);
  });

  test('@regression @e2e a deleted book leaves no broken cart line', async ({ page, shop }) => {
    for (const role of ['guest', 'user'] as const) {
      if (role === 'user') await signInFromNavbar(page, await shop.account());
      else await openAsGuest(page);
      const api = browserApi(page);
      const gone = await shop.book({ price: 7 });
      const kept = await shop.book({ price: 8 });
      const lineGone = await api.addOk(gone);
      const lineKept = await api.addOk(kept);
      await shop.remove(gone);
      const cart = new CartPage(page);
      await cart.open();
      await expect.soft(cart.line(lineKept.id)).toBeVisible();
      await expect.soft(cart.line(lineGone.id), `${role}: no broken line`).toHaveCount(0);
      await expect.soft(cart.total, `${role}: total`).toHaveText('$8.00');
      await expect.soft(new NavigationBar(page).cartBadge, `${role}: badge`).toHaveText('1');
      await api.clear(); // the next role must not inherit this cart at sign-in
    }
  });

  for (const left of [1, 0]) {
    test(`@regression @e2e cart page warns when stock falls below the cart (stock ${left})`, async ({ page, shop }) => {
      const book = await shop.book();
      await openAsGuest(page);
      const line = await browserApi(page).addOk(book, 3);
      await shop.update(book, { stockQuantity: left });
      const cart = new CartPage(page);
      await cart.open();
      await expect(cart.line(line.id).getByText(/stock/i).or(new NavigationBar(page).toasts.filter({ hasText: /stock/i })).first(),
        'a warning about the short book').toBeVisible();
    });
  }

  for (const left of [1, 0]) {
  test(`@regression @e2e a short cart cannot be ordered and names the book (stock ${left})`, async ({ page, shop }) => {
    const account = await shop.account();
    await signInFromNavbar(page, account);
    const api = browserApi(page);
    const book = await shop.book();
    await api.addOk(book, 3);
    await shop.update(book, { stockQuantity: left });
    const answer = await api.order(account.email);
    const body = await answer.json();
    expect.soft(body.code).toBe('ORDER_REJECTED');
    expect.soft(body.error, 'names the book').toContain(book.title);
    expect.soft(await api.orders(), 'no order').toEqual([]);
    expect.soft(await api.quantities(), 'cart kept').toEqual([[book.id, 3]]);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    const toasts = new NavigationBar(page).toasts;
    await expect(toasts.filter({ hasText: book.title }).or(checkout.summary.filter({ hasText: book.title })).first(),
      'screen names the book').toBeVisible();
    const said = [...await toasts.allInnerTexts(), await checkout.summary.innerText()].join(' | ');
    const count = left
      ? /only 1\b|\b1 (copy |copies )?(is |are )?(left|in stock|available)|(left|stock|available):? 1\b/i
      : /out of stock|sold out|\bno (copies|stock)|\b0 (copies )?(left|in stock|available)|(left|stock|available):? 0\b/i;
    expect.soft(said, 'says how many are left').toMatch(count);
    await expect.soft(checkout.summary, 'the summary says why there is no total').toContainText(/stock/i);
    await expect.soft(checkout.summary.locator('.skeleton'), 'the summary is not left loading').toHaveCount(0);
  });
  }

  for (const price of [9999, 100000]) {
    test(`@regression @e2e checkout opens for a book priced ${price}`, async ({ page, shop }) => {
      const account = await shop.account();
      await signInFromNavbar(page, account);
      const book = await shop.book({ price });
      // A cart above $100,000 may be refused instead of priced, when the refusal says why.
      const mayBeRefused = price === 100000;
      const reason = /too (large|high)|exceed|maximum|limit/i;
      const added = await browserApi(page).add(book.id, 1);
      if (mayBeRefused && !added.ok()) {
        expect(await added.text(), 'the add is refused with a reason').toMatch(reason);
        return;
      }
      expect(added.status(), await added.text()).toBe(201);
      const checkout = new CheckoutPage(page);
      await checkout.open();
      const crashed = page.getByText('Something went wrong');
      const refusal = page.getByText(reason);
      const outcome = mayBeRefused ? checkout.summaryTotal.or(refusal) : checkout.summaryTotal;
      await expect(outcome.or(crashed).first()).toBeVisible();
      await expect(crashed, 'checkout does not crash').toHaveCount(0);
      if (mayBeRefused && (await refusal.count()) > 0) return;
      await expect(checkout.summarySubtotal).toContainText(`${price}.00`);
    });
  }

  test('@regression @e2e cart quantity change updates line, total and badge', async ({ page, shop }) => {
    const book = await shop.book({ price: 2, stockQuantity: 15 });
    await openAsGuest(page);
    const api = browserApi(page);
    const line = await api.addOk(book, 1);
    const cart = new CartPage(page);
    const nav = new NavigationBar(page);
    await cart.open();
    // The spinner's arrows: one change at a time
    for (const [key, quantity] of [['ArrowUp', 2], ['ArrowUp', 3], ['ArrowDown', 2]] as const) {
      await cart.quantity(line.id).press(key);
      await expect(cart.quantity(line.id)).toHaveValue(String(quantity));
      await expect.soft(cart.subtotal(line.id)).toContainText(`$${quantity * 2}.00`);
      await expect.soft(cart.total).toHaveText(`$${quantity * 2}.00`);
      await expect.soft(nav.cartBadge).toHaveText(String(quantity));
    }
    await page.reload();
    await expect(cart.quantity(line.id)).toHaveValue('2');
    // The bounds: all of the stock, then one copy. Set in one input, not key by key (that is its own test)
    for (const quantity of [15, 1]) {
      await cart.quantity(line.id).fill(String(quantity));
      await settle(page);
      await expect.soft(cart.quantity(line.id)).toHaveValue(String(quantity));
      await expect.soft(cart.subtotal(line.id)).toContainText(`$${quantity * 2}.00`);
      await expect.soft(cart.total).toHaveText(`$${quantity * 2}.00`);
      await expect.soft(nav.cartBadge).toHaveText(String(quantity));
      expect.soft(await api.quantities(), `cart holds ${quantity}`).toEqual([[book.id, quantity]]);
    }
  });

  for (const { name, erase, typed } of [
    { name: 'multi-digit typed over', erase: false, typed: '12' },
    { name: 'erased then typed', erase: true, typed: '3' },
  ]) {
    test(`@regression @e2e typing a cart quantity keeps what was typed (${name})`, async ({ page, shop }) => {
      const book = await shop.book({ stockQuantity: 15 });
      await openAsGuest(page);
      const api = browserApi(page);
      const line = await api.addOk(book, 1);
      const cart = new CartPage(page);
      await cart.open();
      const field = cart.quantity(line.id);
      await field.click();
      await field.press(erase ? 'End' : 'Control+a');
      if (erase) await field.press('Backspace');
      await field.pressSequentially(typed, { delay: 300 });
      await settle(page);
      await expect.soft(field, 'field keeps what was typed').toHaveValue(typed);
      await expect.soft(field, 'field keeps focus').toBeFocused();
      await expect.poll(() => api.quantities(), { message: 'cart holds it' }).toEqual([[book.id, Number(typed)]]);
    });
  }

  test('@regression @e2e an impossible cart quantity is refused and the field shows the real one', async ({ page, shop }) => {
    test.setTimeout(90_000);
    const book = await shop.book({ stockQuantity: 15 });
    await openAsGuest(page);
    const api = browserApi(page);
    const line = await api.addOk(book, 1);
    const cart = new CartPage(page);
    const nav = new NavigationBar(page);
    for (const value of ['16', '0', '-1', '1.5']) {
      await api.setQuantity(line.id, 1);
      await cart.open();
      const field = cart.quantity(line.id);
      await field.click();
      await field.press('Control+a');
      await field.pressSequentially(value, { delay: 300 });
      await settle(page);
      await expect.soft(nav.errorToasts.first(), `${value}: refused with a reason`).toBeVisible({ timeout: 2_000 });
      const held = (await api.quantities())[0][1];
      await expect.soft(field, `${value}: field shows the cart's quantity`).toHaveValue(String(held), { timeout: 2_000 });
      expect.soft(held, `${value}: cart not changed to another number`).toBe(1);
    }
  });

  for (const { name, price } of [{ name: 'raised', price: 25 }, { name: 'lowered', price: 12 }]) {
    test(`@regression @e2e a price changed after checkout showed the total is not charged unseen (${name})`, async ({ page, shop }) => {
      const account = await shop.account();
      await signInFromNavbar(page, account);
      const api = browserApi(page);
      const book = await shop.book({ price: 20 });
      await api.addOk(book, 1);
      const checkout = new CheckoutPage(page);
      await checkout.open();
      await expect(checkout.summarySubtotal).toContainText('20.00');
      const shown = Number((await checkout.summaryTotal.innerText()).replace(/[^\d.]/g, ''));
      await shop.update(book, { price });
      await checkout.fillPayment();
      const answer = page.waitForResponse((r) => r.url().endsWith('/api/orders') && r.request().method() === 'POST');
      await checkout.placeOrder.click();
      await answer;
      const orders = await api.orders();
      if (orders.length) expect(orders[0].totalAmount, 'charged what the screen showed').toBe(shown);
      else await expect(checkout.summarySubtotal, 'held back: new total shown').toContainText(`${price}.00`);
    });
  }
});
