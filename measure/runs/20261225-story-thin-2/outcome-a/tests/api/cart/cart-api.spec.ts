import { test, expect, request as pwRequest, APIRequestContext } from '@playwright/test';
import { cfg } from '../../../core/config';

// Cart API on the local stand. Seed data: book 3 "1984" (stock 15, $13.99),
// book 13 "Dune" (stock 14), book 36 "Ariel" (stock 5), book 11 out of stock.
const BOOK = 3;
const OTHER_BOOK = 36;
const OUT_OF_STOCK_BOOK = 11;
const DOUBLE_ORDER_BOOK = 5;

async function newGuest(): Promise<APIRequestContext> {
  return pwRequest.newContext({ baseURL: `${cfg.API_URL}/`, storageState: undefined });
}

async function signIn(ctx: APIRequestContext) {
  const { csrfToken } = await (await ctx.get('auth/csrf')).json();
  const r = await ctx.post('auth/callback/credentials', {
    form: {
      csrfToken,
      email: process.env.USER_EMAIL ?? '',
      password: process.env.USER_PASSWORD ?? '',
      json: 'true',
    },
  });
  expect(r.status()).toBe(200);
}

test.describe('Cart / API', () => {
  test('@api @regression guest adds a book twice and quantities add up', async () => {
    const ctx = await newGuest();
    await ctx.post('cart', { data: { bookId: BOOK, quantity: 2 } });
    const r = await ctx.post('cart', { data: { bookId: BOOK, quantity: 2 } });
    expect((await r.json()).quantity).toBe(4);
    const total = await (await ctx.get('cart/total')).json();
    expect(total).toBeCloseTo(4 * 13.99, 2);
    await ctx.dispose();
  });

  for (const quantity of [0, -1, 1.5, 1000, '2']) {
    test(`@api @regression invalid quantity ${JSON.stringify(quantity)} is refused with VALIDATION_ERROR`, async () => {
      const ctx = await newGuest();
      try {
        const ok = await ctx.post('cart', { data: { bookId: BOOK, quantity: 1 } });
        expect(ok.status(), 'control: quantity 1 is accepted').toBe(201);
        const r = await ctx.post('cart', { data: { bookId: BOOK, quantity } });
        expect(r.status()).toBe(400);
        expect((await r.json()).code).toBe('VALIDATION_ERROR');
        expect((await (await ctx.get('cart')).json())[0].quantity).toBe(1);
      } finally {
        await ctx.dispose();
      }
    });
  }

  test('@api @regression stock limit and out-of-stock are refused', async () => {
    const ctx = await newGuest();
    const over = await ctx.post('cart', { data: { bookId: BOOK, quantity: 16 } });
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    const out = await ctx.post('cart', { data: { bookId: OUT_OF_STOCK_BOOK, quantity: 1 } });
    expect(out.status()).toBe(400);
    expect((await out.json()).code).toBe('OUT_OF_STOCK');
    expect(await (await ctx.get('cart')).json()).toEqual([]);
    await ctx.dispose();
  });

  test('@api @regression a guest cannot change or remove another cart item', async () => {
    const a = await newGuest();
    const b = await newGuest();
    const item = await (await a.post('cart', { data: { bookId: BOOK, quantity: 1 } })).json();
    expect((await b.put(`cart/${item.id}`, { data: { quantity: 2 } })).status()).toBe(404);
    expect((await b.delete(`cart/${item.id}`)).status()).toBe(404);
    expect((await (await a.get('cart')).json())[0].quantity).toBe(1);
    await a.dispose();
    await b.dispose();
  });

  test('@api @regression guest cart follows the user into an empty account cart at sign-in', async () => {
    const ctx = await newGuest();
    await signIn(ctx);
    await ctx.delete('cart');
    await ctx.dispose();

    const guest = await newGuest();
    await guest.post('cart', { data: { bookId: BOOK, quantity: 3 } });
    await signIn(guest);
    await guest.post('cart/merge');
    const items = await (await guest.get('cart')).json();
    expect(items.map((i: { bookId: number; quantity: number }) => [i.bookId, i.quantity])).toEqual([[BOOK, 3]]);
    await guest.delete('cart');
    await guest.dispose();
  });

  // Documented: "Guest cart that follows you into your account at sign-in" (README, AUTH.md).
  // Fails on the current build: guest items are dropped when the account cart already holds another book.
  test('@api @regression guest items are kept when the account cart already holds another book', async () => {
    const acct = await newGuest();
    await signIn(acct);
    await acct.delete('cart');
    await acct.post('cart', { data: { bookId: BOOK, quantity: 1 } });
    await acct.dispose();

    const guest = await newGuest();
    await guest.post('cart', { data: { bookId: OTHER_BOOK, quantity: 2 } });
    await signIn(guest);
    await guest.post('cart/merge');
    const items = await (await guest.get('cart')).json();
    const ids = items.map((i: { bookId: number }) => i.bookId).sort();
    expect(ids).toEqual([BOOK, OTHER_BOOK].sort());
    await guest.delete('cart');
    await guest.dispose();
  });

  test('@api @regression stock edge: exactly the stock is accepted, one more in total is refused', async () => {
    const ctx = await newGuest();
    try {
      const edge = await ctx.post('cart', { data: { bookId: BOOK, quantity: 15 } });
      expect(edge.status(), 'quantity equal to stock 15').toBe(201);
      const more = await ctx.post('cart', { data: { bookId: BOOK, quantity: 1 } });
      expect(more.status(), '15 in cart + 1').toBe(400);
      expect((await more.json()).code).toBe('INSUFFICIENT_STOCK');
      expect((await (await ctx.get('cart')).json())[0].quantity).toBe(15);
    } finally {
      await ctx.dispose();
    }
  });

  // BUG-4. Plain logic: an add answered 201 must be in the cart (or refused in words).
  // Fails on the current build: 4 parallel adds all answer 201, the quantity rises by 1.
  test('@api @regression parallel adds of one book: every accepted add is counted in the cart', async () => {
    const ctx = await newGuest();
    try {
      await ctx.post('cart', { data: { bookId: BOOK, quantity: 1 } });
      const answers = await Promise.all(
        [1, 2, 3, 4].map(() => ctx.post('cart', { data: { bookId: BOOK, quantity: 1 } })),
      );
      const accepted = answers.filter((a) => a.status() === 201).length;
      const cart = await (await ctx.get('cart')).json();
      expect(cart[0].quantity, `${accepted} of 4 parallel adds were answered 201`).toBe(1 + accepted);
    } finally {
      await ctx.dispose();
    }
  });

  // BUG-5. Plain logic: one cart is consumed once. Fails on the current build: both submits answer 201.
  test('@api @regression one cart submitted twice at once makes one order', async () => {
    const ctx = await newGuest();
    try {
      await signIn(ctx);
      await ctx.delete('cart');
      await ctx.post('cart', { data: { bookId: DOUBLE_ORDER_BOOK, quantity: 1 } });
      const body = {
        shippingMethod: 'STANDARD',
        card: { number: '4242424242424242', expMonth: 12, expYear: 2099, cvc: '123' },
        customerName: 'QA',
        customerEmail: 'qa@example.com',
        customerAddress: '1 Test St',
      };
      const answers = await Promise.all([ctx.post('orders', { data: body }), ctx.post('orders', { data: body })]);
      const created = answers.filter((a) => a.status() === 201).length;
      expect(created, 'orders created from one cart by two parallel submits').toBe(1);
    } finally {
      await ctx.delete('cart');
      await ctx.dispose();
    }
  });

  // BUG-6. openapi.json documents 400 INVALID_ID / 404 for a bad or missing id, never 500.
  for (const method of ['put', 'delete'] as const) {
    test(`@api @regression ${method.toUpperCase()} cart item id beyond the integer range is not a server error`, async () => {
      const ctx = await newGuest();
      try {
        const control = await ctx.delete('cart/2147483647');
        expect(control.status(), 'control: largest integer id').toBe(404);
        const r =
          method === 'put'
            ? await ctx.put('cart/2147483648', { data: { quantity: 1 } })
            : await ctx.delete('cart/2147483648');
        expect([400, 404], `status ${r.status()}`).toContain(r.status());
      } finally {
        await ctx.dispose();
      }
    });
  }
});

// Owner's answer 7 and 8 (answer:r-xxxxxxxx/1): sign-out must end the session; the server issues the guest id.
test.describe('Cart / API / sessions', () => {
  test('@api @regression a session token copied before sign-out stops working after sign-out', async () => {
    const ctx = await newGuest();
    try {
      await signIn(ctx);
      const cookies = (await ctx.storageState()).cookies;
      const header = cookies.map((c) => `${c.name}=${c.value}`).join('; ');
      const control = await pwRequest.newContext({ baseURL: `${cfg.API_URL}/`, extraHTTPHeaders: { cookie: header } });
      expect((await control.post('cart/merge')).status(), 'control: token works before sign-out').toBe(200);
      const { csrfToken } = await (await ctx.get('auth/csrf')).json();
      await ctx.post('auth/signout', { form: { csrfToken, json: 'true' } });
      expect((await ctx.post('cart/merge')).status(), 'the signed-out browser').toBe(401);
      expect((await control.post('cart/merge')).status(), 'the copied token').toBe(401);
      await control.dispose();
    } finally {
      await ctx.dispose();
    }
  });

  test('@api @regression a guest cart id chosen by the client is not accepted', async () => {
    const ctx = await pwRequest.newContext({
      baseURL: `${cfg.API_URL}/`,
      extraHTTPHeaders: { cookie: 'bookstore_session_id=client-chosen-id-qa' },
    });
    try {
      const r = await ctx.post('cart', { data: { bookId: BOOK, quantity: 1 } });
      expect(r.status()).toBe(201);
      expect((await r.json()).sessionId).not.toBe('client-chosen-id-qa');
    } finally {
      await ctx.delete('cart').catch(() => undefined);
      await ctx.dispose();
    }
  });
});
