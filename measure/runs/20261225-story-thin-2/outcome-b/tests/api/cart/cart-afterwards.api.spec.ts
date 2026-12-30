import { test, expect } from '@playwright/test';
import { CartApi, MadeBook } from '../../../core/clients/cartApi';

// Requirements: R4 "Validate price sync with backend" (ticket XPANBFLFA-44 QA note), R17 the cart
// total and the checkout quote follow what was added; the order uses the cart and empties it.

test.describe('API: what the cart holds after items were added', () => {
  let admin: CartApi;
  const made: number[] = [];

  async function makeBook(tag: string, stock: number, price: number): Promise<MadeBook> {
    const book = await admin.createBook(tag, stock, price);
    made.push(book.id);
    return book;
  }

  test.beforeAll(async ({ playwright }) => {
    admin = await CartApi.newShopper(playwright);
    await admin.signInAsAdmin();
  });

  test.afterAll(async () => {
    for (const id of made) await admin.deleteBook(id);
    await admin.dispose();
  });

  test('@api @cart price change by admin: cart total and checkout quote follow the new price x quantity', async ({ playwright }) => {
    const book = await makeBook('price-sync', 10, 10.0);
    const { api: user } = await CartApi.registerAccount(playwright, 'price');
    expect((await user.add(book.id, 3)).status()).toBe(201);
    expect(await user.total()).toBeCloseTo(30.0, 2);

    await admin.setBook(book.id, { price: 12.5 });

    expect(await user.total()).toBeCloseTo(37.5, 2);
    const quote = await user.request.post(`${user.base}/checkout/quote`, { data: { shippingMethod: 'STANDARD' } });
    expect(quote.status()).toBe(200);
    expect((await quote.json()).subtotal).toBeCloseTo(37.5, 2);
  });

  test('@api @cart quote subtotal equals the cart total, order takes the cart, empties it and reduces stock by the quantity', async ({ playwright }) => {
    const book = await makeBook('order', 5, 20.0);
    // Ordering needs a verified address: the stand's regular user has one, a new account has not
    // (AUTH.md, EMAIL_NOT_VERIFIED). The test empties that user's cart before and after.
    const email = process.env.USER_EMAIL!;
    const user = await CartApi.newShopper(playwright);
    await user.signIn(email, process.env.USER_PASSWORD!);
    await user.clear();
    expect((await user.add(book.id, 2)).status()).toBe(201);

    const quote = await user.request.post(`${user.base}/checkout/quote`, { data: { shippingMethod: 'STANDARD' } });
    expect(quote.status()).toBe(200);
    expect((await quote.json()).subtotal).toBeCloseTo(await user.total(), 2);

    const order = await user.request.post(`${user.base}/orders`, {
      data: {
        shippingMethod: 'STANDARD',
        card: { number: '4242424242424242', expMonth: 12, expYear: 2030, cvc: '123' },
        customerName: 'QA Cart',
        customerEmail: email,
        customerAddress: '1 Test Street',
      },
    });
    expect(order.status(), await order.text()).toBe(201);
    expect(await user.lines()).toEqual([]);
    const stock = (await (await user.request.get(`${user.base}/books/${book.id}`)).json()).stockQuantity;
    expect(stock).toBe(3);
    await user.clear();
  });
});
