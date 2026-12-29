import { test, expect } from '@playwright/test';
import { cfg } from '../../../core/config';
import {
  BOOKS, ORDER, addToCart, cartLines, orders, registerUser, verifyEmail,
} from '../../../core/fixtures/cart.fixture';

test.use({ storageState: { cookies: [], origins: [] } });

test.describe('Cart / API', () => {
  test('@api @regression refuses invalid quantity and books without stock', async ({ request }) => {
    const post = (data: object) => request.post(`${cfg.API_URL}/cart`, { data });
    for (const quantity of [0, -1, 1.5, 1000]) {
      expect((await post({ bookId: BOOKS.gatsby.id, quantity })).status()).toBe(400);
    }
    expect((await (await post({ bookId: BOOKS.outOfStock.id, quantity: 1 })).json()).code).toBe('OUT_OF_STOCK');
    await addToCart(request, BOOKS.lastCopy.id);
    expect((await (await post({ bookId: BOOKS.lastCopy.id, quantity: 1 })).json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await cartLines(request)).toEqual([{ bookId: BOOKS.lastCopy.id, quantity: 1 }]);
  });

  test('@api @regression another guest cannot change or remove a cart item', async ({ request, playwright }) => {
    await addToCart(request, BOOKS.gatsby.id, 2);
    const [item] = await (await request.get(`${cfg.API_URL}/cart`)).json();
    const stranger = await playwright.request.newContext();
    expect((await stranger.put(`${cfg.API_URL}/cart/${item.id}`, { data: { quantity: 1 } })).status()).toBe(404);
    expect((await stranger.delete(`${cfg.API_URL}/cart/${item.id}`)).status()).toBe(404);
    await stranger.dispose();
    expect(await cartLines(request)).toEqual([{ bookId: BOOKS.gatsby.id, quantity: 2 }]);
  });

  test('@api @regression BUG-06 simultaneous adds are all counted', async ({ request }) => {
    await cartLines(request); // gets the guest session cookie first
    const responses = await Promise.all(
      Array.from({ length: 6 }, () =>
        request.post(`${cfg.API_URL}/cart`, { data: { bookId: BOOKS.hobbit.id, quantity: 1 } })));
    expect.soft(responses.map((response) => response.status())).toEqual(Array(6).fill(201));
    expect(await cartLines(request)).toEqual([{ bookId: BOOKS.hobbit.id, quantity: 6 }]);
  });

  test('@api @regression a changed quantity is stored and counted in the cart total', async ({ request }) => {
    await addToCart(request, BOOKS.gatsby.id);
    const [item] = await (await request.get(`${cfg.API_URL}/cart`)).json();
    await expect(await request.put(`${cfg.API_URL}/cart/${item.id}`, { data: { quantity: 3 } })).toBeOK();
    expect(await cartLines(request)).toEqual([{ bookId: BOOKS.gatsby.id, quantity: 3 }]);
    const total = await (await request.get(`${cfg.API_URL}/cart/total`)).json();
    expect(total).toBeCloseTo(BOOKS.gatsby.price * 3, 2);
  });

  test('@api @regression BUG-12 one cart is ordered only once', async ({ request }) => {
    const user = await registerUser(request);
    await verifyEmail(request, user.email);
    const csrf = await (await request.get(`${cfg.API_URL}/auth/csrf`)).json();
    await request.post(`${cfg.API_URL}/auth/callback/credentials`, {
      form: { csrfToken: csrf.csrfToken, email: user.email, password: user.password, json: 'true' },
    });
    await addToCart(request, BOOKS.hobbit.id);
    const data = { ...ORDER, customerEmail: user.email };
    await Promise.all([1, 2].map(() => request.post(`${cfg.API_URL}/orders`, { data })));
    expect(await orders(request)).toHaveLength(1);
  });
});

