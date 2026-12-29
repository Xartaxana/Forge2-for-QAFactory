import { APIRequestContext, request as playwrightRequest } from '@playwright/test';
import { ShopApi } from '../../../core/api/ShopApi';
import { cfg } from '../../../core/config';
import { expect, Shop, test } from '../../../core/fixtures/shop.fixture';

test.use({ storageState: { cookies: [], origins: [] } });

async function signedIn(shop: Shop, context: APIRequestContext, verified = false): Promise<ShopApi> {
  const account = await shop.createShopper([], { verified });
  const api = new ShopApi(context);
  await api.signIn(account.email, account.password);
  return api;
}

for (const role of ['guest', 'user'] as const) {
  test(`@api @regression  ${role}: adds accumulate up to stock and no further`, async ({ request, shop }) => {
    const [a, b] = [await shop.createBook('api A', 10), await shop.createBook('api B', 5)];
    const cart = role === 'user' ? await signedIn(shop, request) : new ShopApi(request);
    for (const [quantity, line] of [[1, 1], [2, 3]]) {
      const response = await new ShopApi(request).tryAdd(a.id, quantity);
      expect(response.status()).toBe(201);
      expect((await response.json()).quantity).toBe(line);
    }
    expect((await new ShopApi(request).tryAdd(b.id, 1)).status()).toBe(201);
    expect((await cart.cartLines()).map((l) => [l.bookId, l.quantity])).toEqual([[a.id, 3], [b.id, 1]]);
    expect((await new ShopApi(request).tryAdd(a.id, 7)).status(), 'up to exactly the stock').toBe(201);
    const over = await new ShopApi(request).tryAdd(a.id, 1);
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await cart.quantityOf(a.id)).toBe(10);
  });
}

const refusals = [
  { name: 'quantity 0', stock: 10, quantity: 0, status: 400, code: 'VALIDATION_ERROR' },
  { name: 'quantity 1.5', stock: 10, quantity: 1.5, status: 400, code: 'VALIDATION_ERROR' },
  { name: 'quantity "abc"', stock: 10, quantity: 'abc', status: 400, code: 'VALIDATION_ERROR' },
  { name: 'quantity 1000', stock: 2000, quantity: 1000, status: 400, code: 'VALIDATION_ERROR' },
  { name: 'quantity missing', stock: 10, quantity: undefined, status: 400, code: 'VALIDATION_ERROR' },
  { name: '999 over a stock of 5', stock: 5, quantity: 999, status: 400, code: 'INSUFFICIENT_STOCK' },
  { name: 'out of stock book', stock: 0, quantity: 1, status: 400, code: 'OUT_OF_STOCK' },
  { name: 'unknown book', stock: 10, quantity: 1, status: 404, code: 'BOOK_NOT_FOUND', unknown: true },
];

for (const { name, stock, quantity, status, code, unknown } of refusals) {
  test(`@api @regression   refused: ${name}`, async ({ request, shop }) => {
    const book = await shop.createBook('refusal', stock);
    const response = await new ShopApi(request).tryAdd(unknown ? 999_999_999 : book.id, quantity);
    expect(response.status()).toBe(status);
    const body = await response.json();
    expect(body.code).toBe(code);
    expect(body.error, 'readable message').toBeTruthy();
    expect(await new ShopApi(request).cartLines()).toEqual([]);
  });
}

test('@api @regression  a line holds 999 and no more', async ({ request, shop }) => {
  const book = await shop.createBook('big', 2000);
  const cart = new ShopApi(request);
  await cart.addToCart(book.id, 998);
  await cart.addToCart(book.id, 1);
  expect(await cart.quantityOf(book.id)).toBe(999);
  const response = await new ShopApi(request).tryAdd(book.id, 1);
  expect.soft(response.status(), 'an add that passes 999 is refused').toBe(400);
  expect.soft(await cart.quantityOf(book.id), 'the line stays at 999').toBe(999);
  const other = await shop.createBook('big halves', 2000);
  await cart.addToCart(other.id, 500);
  expect.soft((await cart.tryAdd(other.id, 500)).status(), '500 plus 500 is refused').toBe(400);
  expect(await cart.quantityOf(other.id), 'the line stays at 500').toBe(500);
});

test('@api @regression  a change of a line to a bad quantity is refused', async ({ request, shop }) => {
  const book = await shop.createBook('change', 2000);
  const cart = new ShopApi(request);
  await cart.addToCart(book.id, 5);
  const [line] = await cart.cartLines();
  for (const quantity of [0, 1.5, 1000]) {
    const response = await cart.updateLine(line.id, quantity);
    expect.soft(response.status(), `quantity ${quantity}`).toBe(400);
  }
  expect(await cart.quantityOf(book.id)).toBe(5);
});

// Six adds of one owner sent together; three rounds, because the overlap is not forced
for (const { name, before } of [{ name: 'first add of a book', before: 0 }, { name: 'book already in the cart', before: 1 }]) {
  test(`@api @regression  adds sent at once, ${name}`, async ({ request, shop }) => {
    const cart = await signedIn(shop, request);
    for (let round = 1; round <= 3; round++) {
      const book = await shop.createBook('at once', 50);
      if (before) await cart.addToCart(book.id, before);
      const responses = await Promise.all(Array.from({ length: 6 }, () => new ShopApi(request).tryAdd(book.id, 1)));
      const accepted = responses.filter((r) => r.status() === 201).length;
      const messages = await Promise.all(responses.filter((r) => r.status() !== 201).map(async (r) => (await r.json()).error));
      expect.soft(await cart.quantityOf(book.id), `round ${round}: every accepted add is counted`).toBe(before + accepted);
      expect.soft(messages, `round ${round}: a refusal is in a shopper's words`).not.toContain('Already exists');
      expect.soft((await cart.cartLines()).filter((l) => l.bookId === book.id), `round ${round}: one line`).toHaveLength(1);
    }
  });
}

test('@api @regression  adds sent at once never pass the stock', async ({ request, shop }) => {
  const cart = await signedIn(shop, request);
  const book = await shop.createBook('last copy', 1);
  await Promise.all(Array.from({ length: 6 }, () => new ShopApi(request).tryAdd(book.id, 1)));
  expect(await cart.quantityOf(book.id)).toBe(1);
});

test('@api @regression  another owner cannot touch or see a cart line', async ({ request, shop }) => {
  const book = await shop.createBook('owned', 10);
  const owner = await signedIn(shop, request);
  await owner.addToCart(book.id, 2);
  const [line] = await owner.cartLines();
  for (const role of ['other user', 'guest']) {
    const context = await playwrightRequest.newContext();
    const other = role === 'guest' ? new ShopApi(context) : await signedIn(shop, context);
    const attempts = [
      await other.updateLine(line.id, 5),
      await other.removeLine(line.id),
    ];
    for (const response of attempts) {
      expect(response.status(), role).toBe(404);
      expect((await response.json()).code).toBe('CART_ITEM_NOT_FOUND');
    }
    expect(await other.cartLines(), `${role} sees only their own lines`).toEqual([]);
    expect((await other.clearCart()).status(), `${role} empties their own cart only`).toBe(200);
    await context.dispose();
  }
  expect(await owner.quantityOf(book.id)).toBe(2);
});

test('@api @regression  a deactivated session cannot change the account cart', async ({ request, shop }) => {
  const book = await shop.createBook('blocked', 10);
  const account = await shop.createShopper([[book, 2]]);
  await new ShopApi(request).signIn(account.email, account.password);
  await shop.admin.setActive(account.email, false);
  await new ShopApi(request).tryAdd(book.id, 1);
  await shop.admin.setActive(account.email, true);
  const context = await playwrightRequest.newContext();
  const cart = new ShopApi(context);
  await cart.signIn(account.email, account.password);
  expect(await cart.quantityOf(book.id)).toBe(2);
  await context.dispose();
});

test('@api @regression  a declined card keeps the cart and the stock', async ({ request, shop }) => {
  const book = await shop.createBook('declined', 10);
  const cart = await signedIn(shop, request, true);
  await cart.addToCart(book.id, 2);
  const response = await cart.order('4000000000000002');
  expect(response.ok()).toBeFalsy();
  expect((await response.json()).error).toMatch(/declined/i);
  expect(await cart.quantityOf(book.id)).toBe(2);
  expect(await cart.stockOf(book.id)).toBe(10);
  expect(await cart.orders()).toEqual([]);
});

test('@api @regression  an unverified user is refused an order and keeps the cart', async ({ request, shop }) => {
  const book = await shop.createBook('unverified', 10);
  const cart = await signedIn(shop, request);
  await cart.addToCart(book.id, 2);
  const response = await cart.order('4242424242424242');
  expect(response.status()).toBe(403);
  expect(await cart.quantityOf(book.id)).toBe(2);
});

test('@api @regression  sign-in merge respects stock, and repeating it changes nothing', async ({ request, shop }) => {
  const [x, y] = [await shop.createBook('merge X', 10), await shop.createBook('merge Y', 5)];
  const account = await shop.createShopper([[x, 1]]);
  const cart = new ShopApi(request);
  await cart.addToCart(x.id, 4);
  await cart.addToCart(y.id, 1);
  await shop.admin.setStock(x.id, 2);
  await shop.admin.setStock(y.id, 0);
  await cart.signIn(account.email, account.password);
  for (const attempt of ['first merge', 'repeated merge']) {
    expect((await cart.merge()).status()).toBe(200);
    expect.soft((await cart.cartLines()).map((l) => [l.bookId, l.quantity]), attempt).toEqual([[x.id, 2]]);
  }
});

// Four rounds, because the overlap of the two requests is not forced
test('@api @regression  two merges at once lose no line', async ({ shop }) => {
  for (let round = 1; round <= 4; round++) {
    const [c, z] = [await shop.createBook('twice C', 10), await shop.createBook('twice Z', 10)];
    const account = await shop.createShopper();
    const context = await playwrightRequest.newContext();
    const cart = new ShopApi(context);
    await cart.addToCart(c.id, 2);
    await cart.addToCart(z.id, 4);
    await shop.admin.setStock(z.id, 2);
    await cart.signIn(account.email, account.password);
    await Promise.all([cart.merge(), cart.merge()]);
    expect.soft([await cart.quantityOf(c.id), await cart.quantityOf(z.id)], `round ${round}`).toEqual([2, 2]);
    await context.dispose();
  }
});
