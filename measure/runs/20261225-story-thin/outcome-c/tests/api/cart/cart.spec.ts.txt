import { test, expect, request as pwRequest, APIRequestContext } from '@playwright/test';
import { cfg } from '../../../core/config';

// Book ids of the fixed stand data (see reset-stand.sh): 1 = 10 in stock, 2 = 8, 3 = 15, 11 = out of stock, 12 = 1 in stock.
const guest = () => pwRequest.newContext({ baseURL: cfg.API_URL + '/', storageState: { cookies: [], origins: [] } });

async function signIn(ctx: APIRequestContext, email: string, password: string) {
  const { csrfToken } = await (await ctx.get('auth/csrf')).json();
  await ctx.post('auth/callback/credentials', { form: { csrfToken, email, password, json: 'true' } });
}
const add = (ctx: APIRequestContext, bookId: number, quantity: number) =>
  ctx.post('cart', { data: { bookId, quantity } });
const cart = async (ctx: APIRequestContext) =>
  ((await (await ctx.get('cart')).json()) as { bookId: number; quantity: number }[]).map((i) => [i.bookId, i.quantity]);

test.describe('Cart / add to cart API', () => {
  test('@api @regression adding the same book twice sums quantity; total matches price', async () => {
    const g = await guest();
    expect((await add(g, 1, 1)).status()).toBe(201);
    const second = await add(g, 1, 3);
    expect(second.status()).toBe(201);
    expect((await second.json()).quantity).toBe(4);
    const price = (await (await g.get('books/1')).json()).price;
    expect(await (await g.get('cart/total')).json()).toBeCloseTo(price * 4, 2);
  });

  test('@api @regression out-of-stock book is rejected and nothing is added', async () => {
    const g = await guest();
    const res = await add(g, 11, 1);
    expect(res.status()).toBe(400);
    expect((await res.json()).code).toBe('OUT_OF_STOCK');
    expect(await cart(g)).toEqual([]);
  });

  test('@api @regression quantity above stock (counting what is in the cart) is rejected', async () => {
    const g = await guest();
    await add(g, 12, 1);
    const res = await add(g, 12, 1);
    expect(res.status()).toBe(400);
    expect((await res.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await cart(g)).toEqual([[12, 1]]);
  });

  test('@api @regression invalid quantities are rejected', async () => {
    const g = await guest();
    for (const quantity of [0, -1, 1.5, '2', 1000]) {
      expect((await g.post('cart', { data: { bookId: 2, quantity } })).status()).toBe(400);
    }
    expect((await add(g, 99999, 1)).status()).toBe(404);
  });

  test('@api @regression a guest cannot change or remove another guest\'s item', async () => {
    const a = await guest();
    const b = await guest();
    const id = (await (await add(a, 3, 1)).json()).id;
    expect((await b.put(`cart/${id}`, { data: { quantity: 2 } })).status()).toBe(404);
    expect((await b.delete(`cart/${id}`)).status()).toBe(404);
  });
});

test.describe('Cart / guest cart merge on sign-in', () => {
  const email = process.env.USER_EMAIL!;
  const password = process.env.USER_PASSWORD!;

  test('@api @regression guest cart moves into an empty account cart', async () => {
    const g = await guest();
    await signIn(g, email, password);
    await g.delete('cart');
    const anon = await guest();
    await add(anon, 3, 2);
    // carry the guest session cookie into the signed-in context
    const state = await anon.storageState();
    const merged = await pwRequest.newContext({ baseURL: cfg.API_URL + '/', storageState: state });
    await signIn(merged, email, password);
    await merged.post('cart/merge');
    expect(await cart(merged)).toEqual([[3, 2]]);
    await merged.delete('cart');
  });

  test('@api @regression guest items are NOT lost when the account already has other items', async () => {
    const acct = await guest();
    await signIn(acct, email, password);
    await acct.delete('cart');
    await add(acct, 2, 1);

    const anon = await guest();
    await add(anon, 3, 2);
    const merged = await pwRequest.newContext({ baseURL: cfg.API_URL + '/', storageState: await anon.storageState() });
    await signIn(merged, email, password);
    await merged.post('cart/merge');

    const result = await cart(merged);
    expect(result).toEqual(expect.arrayContaining([[2, 1], [3, 2]]));
    await merged.delete('cart');
  });
});
