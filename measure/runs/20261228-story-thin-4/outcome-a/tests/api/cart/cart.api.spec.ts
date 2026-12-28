import { test, expect, Shop, OwnBook } from '../../../core/fixtures/books.fixture';
import { CartClient } from '../../../core/clients/cartClient';
import { signIn, signOut } from '../../../core/clients/authClient';
import { APIRequestContext } from '@playwright/test';
import { StoreClient } from '../../../core/clients/storeClient';

const line = (book: OwnBook, quantity: number) => ({ bookId: book.id, quantity });

async function member(shop: Shop, request: APIRequestContext, verified = false) {
  const account = await shop.account(verified);
  await signIn(request, account.email, account.password);
  return { account, cart: new CartClient(request) };
}

test.describe('API: sign-in merge', () => {
  // guest and account quantities of book A, stock of A at sign-in, expected quantity; B is another account book
  const rows = [
    { name: 'account empty', guest: 2, mine: 0, other: false, stock: 10, expected: 2 },
    { name: 'account holds only another book', guest: 2, mine: 0, other: true, stock: 10, expected: 2 },
    { name: 'same book, guest higher', guest: 3, mine: 1, other: false, stock: 10, expected: 3 },
    { name: 'same book, account higher', guest: 1, mine: 3, other: false, stock: 10, expected: 3 },
    { name: 'same book, sum above stock', guest: 3, mine: 3, other: false, stock: 4, expected: 3 },
    { name: 'stock lowered below both', guest: 4, mine: 1, other: false, stock: 2, expected: 2 },
    { name: 'guest book out of stock', guest: 1, mine: 0, other: true, stock: 0, expected: 0 },
  ];
  for (const row of rows) {
    test(`@api @regression merge: ${row.name}`, async ({ shop, newRequest }) => {
      const a = await shop.book(10);
      const b = await shop.book(10);
      const request = await newRequest();
      const account = await shop.account();
      const setup = await newRequest();
      await signIn(setup, account.email, account.password);
      if (row.mine) await new CartClient(setup).put(a.id, row.mine);
      if (row.other) await new CartClient(setup).put(b.id, 1);
      const cart = new CartClient(request);
      await cart.put(a.id, row.guest);
      await shop.update(a.id, { stockQuantity: row.stock });

      await signIn(request, account.email, account.password);
      await cart.merge();

      const expected = [...(row.expected ? [line(a, row.expected)] : []), ...(row.other ? [line(b, 1)] : [])];
      expect(await cart.content(), 'account cart after the merge').toEqual(expected);
    });
  }
});

test.describe('API: stock limits on adding', () => {
  for (const owner of ['guest', 'member'] as const) {
    test(`@api @regression ${owner}: adding never passes stock and says why`, async ({ shop, newRequest }) => {
      const book = await shop.book(5);
      const request = await newRequest();
      const cart = owner === 'guest' ? new CartClient(request) : (await member(shop, request)).cart;

      const over = await cart.add({ bookId: book.id, quantity: 6 });
      expect(over.status()).toBe(400);
      expect(await over.json()).toMatchObject({ code: 'INSUFFICIENT_STOCK', error: expect.stringContaining('5') });
      expect(await cart.content()).toEqual([]);

      await cart.put(book.id, 3);
      await cart.put(book.id, 2);
      expect(await cart.content(), 'one line, exactly the stock').toEqual([line(book, 5)]);

      const extra = await cart.add({ bookId: book.id, quantity: 1 });
      expect(await extra.json()).toMatchObject({ code: 'INSUFFICIENT_STOCK', error: expect.stringContaining('5') });
      expect(await cart.content()).toEqual([line(book, 5)]);

      await cart.remove((await cart.lines())[0].id);
      await shop.update(book.id, { stockQuantity: 0 });
      const none = await cart.add({ bookId: book.id, quantity: 1 });
      expect(await none.json()).toMatchObject({ code: 'OUT_OF_STOCK' });
      expect(await cart.content()).toEqual([]);
    });
  }
});

test.describe('API: parallel adds', () => {
  const rows = [
    { name: 'a new line', stock: 100, before: 0, parallel: 10 },
    { name: 'an existing line', stock: 100, before: 1, parallel: 5 },
    { name: 'stock 3', stock: 3, before: 0, parallel: 10 },
  ];
  for (const row of rows) {
    for (const owner of ['guest', 'member'] as const) {
      test(`@api @regression ${owner}: parallel adds on ${row.name}: one line, never above stock, every accepted copy stored`, async ({ shop, newRequest }) => {
        const anchor = await shop.book(10);
        const request = await newRequest();
        const cart = owner === 'guest' ? new CartClient(request) : (await member(shop, request)).cart;
        await cart.put(anchor.id);
        for (let round = 0; round < 5; round++) {
          const book = await shop.book(row.stock);
          if (row.before) await cart.put(book.id, row.before);
          const responses = await Promise.all(
            Array.from({ length: row.parallel }, () => cart.add({ bookId: book.id, quantity: 1 })),
          );
          const statuses = responses.map((r) => r.status());
          const accepted = statuses.filter((s) => s < 300).length;
          const stored = (await cart.lines()).filter((l) => l.bookId === book.id);
          expect(statuses.filter((s) => s >= 500), 'no server error').toEqual([]);
          expect.soft(statuses.filter((s) => s === 409), 'no add refused as already existing').toEqual([]);
          expect(stored.length, 'one line per book').toBeLessThanOrEqual(1);
          expect(stored[0]?.quantity ?? 0, 'never above stock').toBeLessThanOrEqual(row.stock);
          // With stock 3 only the limits are asserted: the lost copies are the other two rows' subject
          if (row.stock >= row.before + row.parallel) {
            expect(stored[0]?.quantity ?? 0, `every accepted add is stored, statuses ${statuses}`).toBe(row.before + accepted);
          }
        }
      });
    }
  }
});

test.describe('API: add interface input', () => {
  const rows: { name: string; body: (id: number) => unknown; status: number; code: string }[] = [
    { name: 'quantity 0', body: (id) => ({ bookId: id, quantity: 0 }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'quantity -1', body: (id) => ({ bookId: id, quantity: -1 }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'quantity 1.5', body: (id) => ({ bookId: id, quantity: 1.5 }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'quantity 1000', body: (id) => ({ bookId: id, quantity: 1000 }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'quantity as text', body: (id) => ({ bookId: id, quantity: '2' }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'quantity missing', body: (id) => ({ bookId: id }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'quantity 999 reaches the stock check', body: (id) => ({ bookId: id, quantity: 999 }), status: 400, code: 'INSUFFICIENT_STOCK' },
    { name: 'bookId missing', body: () => ({ quantity: 1 }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'bookId as text', body: () => ({ bookId: 'abc', quantity: 1 }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'bookId 1.5', body: () => ({ bookId: 1.5, quantity: 1 }), status: 400, code: 'VALIDATION_ERROR' },
    { name: 'unknown bookId', body: () => ({ bookId: 999999, quantity: 1 }), status: 404, code: 'BOOK_NOT_FOUND' },
  ];
  for (const row of rows) {
    test(`@api @regression refused: ${row.name}`, async ({ shop, newRequest }) => {
      const book = await shop.book(5);
      const cart = new CartClient(await newRequest());
      const response = await cart.add(row.body(book.id));
      expect(response.status()).toBe(row.status);
      expect(await response.json()).toMatchObject({ code: row.code });
      expect(await cart.content(), 'cart unchanged').toEqual([]);
    });
  }

  test('@api @regression refused: a book deleted by the admin', async ({ shop, newRequest }) => {
    const book = await shop.book(5);
    await shop.remove(book.id);
    const cart = new CartClient(await newRequest());
    const response = await cart.add({ bookId: book.id, quantity: 1 });
    expect(response.status()).toBe(404);
    expect(await response.json()).toMatchObject({ code: 'BOOK_NOT_FOUND' });
    expect(await cart.content()).toEqual([]);
  });

  test('@api @regression refused without a server error: bookId larger than any id', async ({ newRequest }) => {
    const cart = new CartClient(await newRequest());
    const response = await cart.add({ bookId: 2147483648, quantity: 1 });
    expect(response.status(), 'a 4xx answer').toBeGreaterThanOrEqual(400);
    expect(response.status(), 'a 4xx answer, never 5xx').toBeLessThan(500);
    expect(await cart.content()).toEqual([]);
  });
});

test.describe('API: cart ownership and account state', () => {
  test('@api @regression only the owner reads, changes or removes a line', async ({ shop, newRequest }) => {
    const book = await shop.book(10);
    const ownerMember = (await member(shop, await newRequest())).cart;
    const ownerGuest = new CartClient(await newRequest());
    const otherMember = (await member(shop, await newRequest())).cart;
    const otherGuest = new CartClient(await newRequest());
    for (const owner of [ownerMember, ownerGuest]) {
      await owner.put(book.id);
      const { id } = (await owner.lines())[0];
      for (const stranger of [otherMember, otherGuest]) {
        for (const response of [await stranger.setQuantity(id, 3), await stranger.remove(id)]) {
          expect(await response.json()).toMatchObject({ code: 'CART_ITEM_NOT_FOUND' });
        }
        expect(await stranger.content(), 'stranger sees no line').toEqual([]);
      }
      expect(await owner.content(), 'line unchanged').toEqual([line(book, 1)]);
      await expect(await owner.setQuantity(id, 2), 'the owner can change it').toBeOK();
      expect(await owner.content()).toEqual([line(book, 2)]);
    }
  });

  test('@api @regression after sign-out the account cart is not shown or changed', async ({ shop, newRequest }) => {
    const [a, b] = [await shop.book(), await shop.book()];
    const request = await newRequest();
    const { account, cart } = await member(shop, request);
    await cart.put(a.id);
    await signOut(request);
    expect(await cart.content()).toEqual([]);
    await cart.put(b.id);
    expect(await cart.content(), 'a guest cart').toEqual([line(b, 1)]);
    const again = await newRequest();
    await signIn(again, account.email, account.password);
    expect(await new CartClient(again).content(), 'account cart unchanged').toEqual([line(a, 1)]);
  });

  test('@api @regression a deactivated session neither gets nor changes the account cart', async ({ shop, newRequest }) => {
    const [a, b] = [await shop.book(), await shop.book()];
    const request = await newRequest();
    const { account, cart } = await member(shop, request);
    await cart.put(a.id);
    await shop.setActive(account.email, false);
    expect(await cart.content(), 'account cart not returned').not.toContainEqual(line(a, 1));
    await cart.add({ bookId: b.id, quantity: 1 });
    await shop.setActive(account.email, true);
    const again = await newRequest();
    await signIn(again, account.email, account.password);
    expect(await new CartClient(again).content(), 'equal to before').toEqual([line(a, 1)]);
  });
});

test.describe('API: orders and stock', () => {
  test('@api @regression no order is placed above stock and the short book is named', async ({ shop, newRequest }) => {
    const book = await shop.book(5);
    const request = await newRequest();
    const { account, cart } = await member(shop, request, true);
    await cart.put(book.id, 4);
    await shop.update(book.id, { stockQuantity: 2 });

    const quote = await new StoreClient(request).quote();
    expect(quote.status(), 'quote refused').toBeGreaterThanOrEqual(400);
    expect(quote.status()).toBeLessThan(500);
    expect((await quote.json()).error, 'the quote names the short book').toContain(book.title);

    const response = await new StoreClient(request).placeOrder(account.email);
    expect(response.status()).toBeGreaterThanOrEqual(400);
    expect(response.status()).toBeLessThan(500);
    expect((await response.json()).error, 'the short book is named').toContain(book.title);
    expect(await new StoreClient(request).orders(), 'no order').toEqual([]);
    expect(await new StoreClient(request).stock(book.id)).toBe(2);
    expect(await cart.content()).toEqual([line(book, 4)]);
  });

  test('@api @regression two checkouts of one cart sent at once make one order', async ({ shop, newRequest }) => {
    const book = await shop.book(10);
    const request = await newRequest();
    const { account, cart } = await member(shop, request, true);
    await cart.put(book.id);
    const store = new StoreClient(request);
    const responses = await Promise.all([store.placeOrder(account.email), store.placeOrder(account.email)]);
    expect.soft(responses.filter((r) => r.ok()).length, `accepted, statuses ${responses.map((r) => r.status())}`).toBe(1);
    expect.soft(await store.stock(book.id), 'stock reduced once').toBe(9);
    expect(await store.orders(), 'one order for one cart').toHaveLength(1);
  });

  test('@api @regression a sold-out book can be added again after the order is cancelled', async ({ shop, newRequest }) => {
    const book = await shop.book(2);
    const request = await newRequest();
    const { account, cart } = await member(shop, request, true);
    await cart.put(book.id, 2);
    const placed = await new StoreClient(request).placeOrder(account.email);
    await expect(placed, 'setup: order placed').toBeOK();
    const body = await placed.json();

    const soldOut = await cart.add({ bookId: book.id, quantity: 1 });
    expect(await soldOut.json()).toMatchObject({ code: 'OUT_OF_STOCK' });
    await expect(await new StoreClient(request).cancelOrder(body.id ?? body.order.id)).toBeOK();
    expect(await new StoreClient(request).stock(book.id)).toBe(2);
    await cart.put(book.id, 1);
    expect(await cart.content()).toEqual([line(book, 1)]);
  });
});
