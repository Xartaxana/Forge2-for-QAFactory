import { test, expect, cartOf, quantities, addViaBrowser, browserCall } from '../../../core/fixtures/cart.fixture';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import type { Page } from '@playwright/test';

const orders = async (page: Page) => (await page.request.get('/api/orders')).json;
const stockOf = async (page: Page, id: number) => (await (await page.request.get(`/api/books/${id}`)).json).stockQuantity;

test.describe('E2E: From cart to order',  => {
  test.beforeEach(async ({ page, shop }) => {
    await shop.signedIn(page);
  });

  test('@smoke @regression @e2e @cart @checkout the order holds the cart, which empties; a declined card keeps it', async ({ page, shop }) => {
    const first = await shop.book({ stockQuantity: 10, price: 10 });
    const second = await shop.book({ stockQuantity: 10, price: 5 });
    await addViaBrowser(page, first.id, 2);
    await addViaBrowser(page, second.id, 1);
    const checkout = new CheckoutPage(page);
    await checkout.open;

    await checkout.pay('4000000000000002');
    await expect(checkout.paymentError).toBeVisible;
    expect(await orders(page)).toEqual([]);
    expect(quantities(await cartOf(page))).toEqual({ [first.id]: 2, [second.id]: 1 });
    expect(await stockOf(page, first.id)).toBe(10);

    await checkout.cardNumber.fill('4242424242424242');
    await checkout.placeOrderButton.click;
    await expect(checkout.toast('Order placed successfully')).toBeVisible;
    const [order] = await orders(page);
    const items = Object.fromEntries(order.orderItems.map((i: { bookId: number; quantity: number }) => [i.bookId, i.quantity]));
    expect(items).toEqual({ [first.id]: 2, [second.id]: 1 });
    expect(await cartOf(page)).toEqual([]);
    expect(await stockOf(page, first.id)).toBe(8);
    await expect(checkout.cartBadge).toBeHidden;
  });

  for (const left of [1, 0]) {
    test(`@regression @e2e @cart @checkout with ${left} copies left no order is made and the refusal names the book and the copies`, async ({ page, shop }) => {
      const book = await shop.book({ stockQuantity: 5 });
      await addViaBrowser(page, book.id, 3);
      const checkout = new CheckoutPage(page);
      await checkout.open;
      await shop.update(book.id, { stockQuantity: left });
      await checkout.pay('4242424242424242');
      const refusal = checkout.toast(book.title);
      await expect(refusal.first).toBeVisible;
      expect(await orders(page)).toEqual([]);
      await expect(refusal.first).toContainText(left ? /\b1\b.*(left|in stock|available)|(only|left|available)\D*\b1\b/i : /out of stock|\b0\b/i);
    });
  }

  test('@regression @api @cart @checkout a price changed after the add is what the cart, the quote and the order use', async ({ page, shop }) => {
    const book = await shop.book({ price: 10 });
    await addViaBrowser(page, book.id, 2);
    await shop.update(book.id, { price: 12.5 });
    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.root).toContainText('$12.50 each');
    await expect(cart.total).toHaveText('$25.00');
    expect((await browserCall(page, 'GET', '/api/cart/total')).body).toBe(25);
    expect((await browserCall(page, 'POST', '/api/checkout/quote', { shippingMethod: 'STANDARD' })).body.subtotal).toBe(25);
    const order = await browserCall(page, 'POST', '/api/orders', orderBody);
    expect(order.status, JSON.stringify(order.body)).toBe(201);
    expect(order.body.orderItems[0].price).toBe(12.5);
  });

  test('@regression @api @cart @checkout two orders sent at once for one cart make one order', async ({ page, shop }) => {
    const book = await shop.book({ stockQuantity: 10 });
    await addViaBrowser(page, book.id, 1);
    const statuses = await page.evaluate(async (body) => Promise.all([0, 1].map(async  =>
      (await fetch('/api/orders', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })).status,
    )), orderBody);
    expect.soft(statuses.filter((s) => s === 201), `answers ${statuses}`).toHaveLength(1);
    expect(await orders(page)).toHaveLength(1);
    expect(await stockOf(page, book.id)).toBe(9);
  });
});

const orderBody = {
  shippingMethod: 'STANDARD',
  customerName: 'QA Cart',
  customerEmail: 'qa-cart@example.test',
  customerAddress: '1 Test Street, Testville',
  card: { number: '4242424242424242', expMonth: 12, expYear: 2030, cvc: '123' },
};
