import { test, expect } from '@playwright/test';
import { cfg } from '../../../core/config';
import { newGuestCookie } from '../../../core/utils/guest';

// Seeded stand data (bash ../reset-stand.sh): book 3 "1984" $13.99 stock 15,
// book 11 "Out of Print Classic" stock 0, book 12 "Last Copy" $20 stock 1.
const BOOK = { id: 3, price: 13.99 };
const OUT_OF_STOCK_ID = 11;
const LAST_COPY_ID = 12;

test.describe('Cart / Add to cart API', () => {
  let headers: Record<string, string>;

  test.beforeEach(() => {
    headers = { Cookie: newGuestCookie(), 'Content-Type': 'application/json' };
  });

  test('@api @regression adding the same book twice sums into one line and the total matches', async ({ request }) => {
    await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: BOOK.id, quantity: 1 } });
    const second = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: BOOK.id, quantity: 2 } });
    expect(second.status()).toBe(201);
    const cart = await (await request.get(`${cfg.API_URL}/cart`, { headers })).json();
    expect(cart).toHaveLength(1);
    expect(cart[0].quantity).toBe(3);
    const total = await (await request.get(`${cfg.API_URL}/cart/total`, { headers })).json();
    expect(total).toBeCloseTo(BOOK.price * 3, 2);
  });

  test('@api @regression out-of-stock book is refused with OUT_OF_STOCK and nothing is added', async ({ request }) => {
    const res = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: OUT_OF_STOCK_ID, quantity: 1 } });
    expect(res.status()).toBe(400);
    expect((await res.json()).code).toBe('OUT_OF_STOCK');
    expect(await (await request.get(`${cfg.API_URL}/cart`, { headers })).json()).toEqual([]);
  });

  test('@api @regression stock limit counts what is already in the cart', async ({ request }) => {
    const first = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: LAST_COPY_ID, quantity: 1 } });
    expect(first.status()).toBe(201);
    const again = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: LAST_COPY_ID, quantity: 1 } });
    expect(again.status()).toBe(400);
    expect((await again.json()).code).toBe('INSUFFICIENT_STOCK');
    const cart = await (await request.get(`${cfg.API_URL}/cart`, { headers })).json();
    expect(cart[0].quantity).toBe(1);
  });

  for (const [name, quantity, message] of [
    ['zero', 0, 'at least 1'],
    ['negative', -1, 'at least 1'],
    ['fraction', 1.5, 'whole number'],
    ['over 999', 1000, 'at most 999'],
  ] as const) {
    test(`@api @regression quantity ${name} is rejected with a validation error`, async ({ request }) => {
      const res = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: BOOK.id, quantity } });
      expect(res.status()).toBe(400);
      const body = await res.json();
      expect(body.code).toBe('VALIDATION_ERROR');
      expect(body.error).toContain(message);
    });
  }

  test('@api @regression another visitor cannot change or remove a guest cart item', async ({ request }) => {
    const created = await (await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: BOOK.id, quantity: 1 } })).json();
    const other = { Cookie: newGuestCookie(), 'Content-Type': 'application/json' };
    const put = await request.put(`${cfg.API_URL}/cart/${created.id}`, { headers: other, data: { quantity: 5 } });
    expect(put.status()).toBe(404);
    const del = await request.delete(`${cfg.API_URL}/cart/${created.id}`, { headers: other });
    expect(del.status()).toBe(404);
    const mine = await (await request.get(`${cfg.API_URL}/cart`, { headers })).json();
    expect(mine[0].quantity).toBe(1);
  });
});
