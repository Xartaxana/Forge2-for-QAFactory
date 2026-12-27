import type { Page } from '@playwright/test';
import { test, expect, Store } from '../../../core/fixtures/store.fixture';
import { StoreClient, Book } from '../../../core/clients/storeClient';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { signInThroughPage } from '../../../core/pages/signIn';

async function filledCart(store: Store, page: Page, api: StoreClient, lines: Array<[Book, number]>) {
  const account = await store.newAccount;
  await signInThroughPage(page, account.email, account.password);
  for (const [book, quantity] of lines) await expect(await api.add(book.id, quantity)).toBeOK;
  return account;
}

/** Press Place Order and wait until the store has answered it. */
async function placeOrder(page: Page): Promise<void> {
  const answered = page.waitForResponse((r) => r.url.endsWith('/api/orders') && r.request.method === 'POST');
  await new CheckoutPage(page).clickPlaceOrder;
  await answered;
}

test.describe('Cart / Checkout from the cart',  => {
  for (const [name, card] of [['a declined card', '4000000000000002'], ['insufficient funds', '4000000000009995']]) {
    test(`@regression ${name} says why and keeps the cart and the stock`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const book = await store.newBook(5);
      const account = await filledCart(store, page, api, [[book, 2]]);
      const checkout = new CheckoutPage(page);
      await checkout.open;
      await checkout.fillDetails(account.email, card);
      await placeOrder(page);
      await expect(checkout.paymentError).toContainText(/declined|funds/i);
      expect(await api.quantities).toEqual({ [book.id]: 2 });
      expect((await api.book(book.id)).stockQuantity).toBe(5);
      expect(await api.orders).toHaveLength(0);
    });
  }

  test('@regression a price changed while the book is in the cart reaches cart, checkout and order', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await store.newBook(5, 10);
    const account = await filledCart(store, page, api, [[book, 2]]);
    await store.changeBook(book.id, { price: 20.01 });
    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.line(book.title)).toContainText('Subtotal: $40.02');
    await expect(cart.total).toHaveText('$40.02');
    const checkout = new CheckoutPage(page);
    await checkout.open;
    await expect(checkout.summarySubtotal).toHaveText('$40.02');
    await checkout.fillDetails(account.email);
    await placeOrder(page);
    await expect.poll(async  => (await api.orders).length).toBe(1);
    expect((await api.orders)[0]).toMatchObject({ subtotal: 40.02 });
  });

  for (const left of [1, 0]) {
    test(`@regression stock lowered to ${left} under a cart of 2: no order, checkout names the book and what is left`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const book = await store.newBook(5);
      const account = await filledCart(store, page, api, [[book, 2]]);
      await store.changeBook(book.id, { stockQuantity: left });
      const checkout = new CheckoutPage(page);
      await checkout.open;
      await checkout.fillDetails(account.email);
      await placeOrder(page);
      await page.waitForTimeout(2000);
      expect(await api.orders).toHaveLength(0);
      const said = [
        ...(await new NavigationBar(page).toasts.allInnerTexts),
        await checkout.checkoutPage.innerText,
      ].join('\n');
      expect.soft(said, 'the book is named').toContain(book.title);
      expect(said, 'how many are left').toMatch(left ? /only 1\b|\b1 (left|in stock|available)/i : /out of stock|only 0|\b0 (left|in stock|available)/i);
    });
  }

  const removedNotice = /removed|no longer|not available|unavailable/i;

  test('@regression a book the admin deleted is told as removed on the cart page', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const gone = await store.newBook;
    const stays = await store.newBook;
    await filledCart(store, page, api, [[gone, 1], [stays, 1]]);
    await store.deleteBook(gone.id);
    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.line(stays.title)).toBeVisible;
    await expect(cart.lines).toHaveCount(1);
    await expect(page.getByText(removedNotice).first, 'the shopper is told').toBeVisible;
  });

  test('@regression a book deleted while checkout is open: the rest is not ordered before the shopper is told', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const gone = await store.newBook;
    const stays = await store.newBook;
    const account = await filledCart(store, page, api, [[gone, 1], [stays, 1]]);
    const checkout = new CheckoutPage(page);
    await checkout.open;
    await checkout.fillDetails(account.email);
    await expect(checkout.summarySubtotal).toHaveText('$21.00');
    await store.deleteBook(gone.id);
    await placeOrder(page);
    await page.waitForTimeout(1500);
    expect.soft(await api.orders, 'no order of the rest').toHaveLength(0);
    await expect(page.getByText(removedNotice).first, 'the shopper is told').toBeVisible;
  });

  for (const change of ['the price rises', 'another tab adds a book']) {
    test(`@regression when ${change} after the total was shown, the shopper is not charged an unseen total`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const book = await store.newBook(5, 10);
      const extra = await store.newBook(5, 30);
      const account = await filledCart(store, page, api, [[book, 1]]);
      const checkout = new CheckoutPage(page);
      await checkout.open;
      await checkout.fillDetails(account.email);
      await expect(checkout.summarySubtotal).toHaveText('$10.00');
      const shown = Number((await checkout.summaryTotal.innerText).replace(/[^0-9.]/g, ''));
      if (change === 'the price rises') await store.changeBook(book.id, { price: 50 });
      else await expect(await api.add(extra.id, 1)).toBeOK;
      await placeOrder(page);
      await page.waitForTimeout(1000);
      const charged = ((await api.orders) as Array<{ totalAmount: number }>).map((order) => order.totalAmount);
      expect(charged.filter((total) => total !== shown), `shown ${shown}`).toEqual([]);
      if (charged.length === 0) {
        // refused or warned: the order made after that is priced on the current price and cart
        await page.reload;
        await checkout.fillDetails(account.email);
        const current = change === 'the price rises' ? '$50.00' : '$40.00';
        await expect(checkout.summarySubtotal).toHaveText(current);
        const total = Number((await checkout.summaryTotal.innerText).replace(/[^0-9.]/g, ''));
        await placeOrder(page);
        await expect.poll(async  => ((await api.orders) as Array<{ totalAmount: number }>).map((o) => o.totalAmount)).toEqual([total]);
      }
    });
  }
});
