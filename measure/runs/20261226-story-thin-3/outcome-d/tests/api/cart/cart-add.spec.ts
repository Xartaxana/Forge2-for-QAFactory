import { test, expect, Store } from '../../../core/fixtures/store.fixture';
import { StoreClient, ApiErrorBody } from '../../../core/clients/storeClient';

async function shoppers(store: Store): Promise<Array<[string, StoreClient]>> {
  return [
    ['guest', await store.guest],
    ['user', await store.signedIn(await store.newAccount)],
  ];
}

test.describe('API / Cart add',  => {
  test('@api @regression a second add of a book raises the quantity of its one line, guest and user', async ({ store }) => {
    const book = await store.newBook(20);
    for (const [who, client] of await shoppers(store)) {
      const first = await client.add(book.id, 2);
      expect(first.status, who).toBe(201);
      expect((await first.json).quantity, who).toBe(2);
      const second = await client.add(book.id, 3);
      expect(second.status, who).toBe(201);
      expect((await second.json).quantity, who).toBe(5);
      expect(await client.cart, who).toEqual([expect.objectContaining({ bookId: book.id, quantity: 5 })]);
    }
  });

  const refusals: Array<[string, (id: number) => unknown, string]> = [
    ['quantity 0', (id) => ({ bookId: id, quantity: 0 }), 'VALIDATION_ERROR'],
    ['quantity -1', (id) => ({ bookId: id, quantity: -1 }), 'VALIDATION_ERROR'],
    ['quantity 1.5', (id) => ({ bookId: id, quantity: 1.5 }), 'VALIDATION_ERROR'],
    ['quantity 1000', (id) => ({ bookId: id, quantity: 1000 }), 'VALIDATION_ERROR'],
    ['quantity as string', (id) => ({ bookId: id, quantity: '2' }), 'VALIDATION_ERROR'],
    ['quantity missing', (id) => ({ bookId: id }), 'VALIDATION_ERROR'],
    ['bookId as string', (id) => ({ bookId: String(id), quantity: 1 }), 'VALIDATION_ERROR'],
    ['unknown bookId',  => ({ bookId: 999999999, quantity: 1 }), 'BOOK_NOT_FOUND'],
    ['bookId missing',  => ({ quantity: 1 }), 'VALIDATION_ERROR'],
    ['broken body',  => '{"bookId":1,', 'INVALID_JSON'],
    ['empty body',  => '', 'INVALID_JSON'],
    ['999 copies over a smaller stock', (id) => ({ bookId: id, quantity: 999 }), 'INSUFFICIENT_STOCK'],
  ];

  for (const [name, body, code] of refusals) {
    test(`@api @regression add is refused and changes nothing: ${name}`, async ({ store }) => {
      const book = await store.newBook(20);
      const client = await store.guest;
      await expect(await client.add(book.id, 1)).toBeOK;
      const data = body(book.id);
      const response = await client.request.post('/api/cart', {
        headers: { 'content-type': 'application/json' },
        data: Buffer.from(typeof data === 'string' ? data : JSON.stringify(data)),
      });
      expect(response.status).toBeGreaterThanOrEqual(400);
      expect(response.status).toBeLessThan(500);
      expect((await response.json).code).toBe(code);
      expect(await client.quantities).toEqual({ [book.id]: 1 });
      await expect(await client.add(book.id, 1)).toBeOK;
    });
  }

  test('@api @regression a bookId inside the documented range but unknown is refused, not a server error', async ({ store }) => {
    const client = await store.guest;
    const response = await client.add(3_000_000_000, 1);
    expect(response.status).toBeGreaterThanOrEqual(400);
    expect.soft(response.status).toBeLessThan(500);
    expect(await client.cart).toEqual([]);
  });

  test('@api @regression the stock is the limit of a cart, and adding reserves nothing', async ({ store }) => {
    const book = await store.newBook(3);
    const last = await store.newBook(1);
    const first = await store.guest;
    await expect(await first.add(book.id, 3)).toBeOK;
    const over = await first.add(book.id, 1);
    expect(over.status).toBe(400);
    expect((await over.json).code).toBe('INSUFFICIENT_STOCK');
    await expect(await first.add(last.id, 1)).toBeOK;
    expect((await first.add(last.id, 1)).status).toBe(400);
    expect(await first.quantities).toEqual({ [book.id]: 3, [last.id]: 1 });
    const second = await store.guest;
    await expect(await second.add(last.id, 1)).toBeOK;
    expect((await second.book(book.id)).stockQuantity).toBe(3);
  });

  for (const who of ['guest', 'user']) {
    for (const line of ['new', 'existing']) {
      test(`@api @regression parallel adds are all counted: ${who}, ${line} line`, async ({ store }) => {
        const book = await store.newBook(100);
        for (let round = 1; round <= 3; round++) {
          const client = who === 'guest' ? await store.guest : await store.signedIn(await store.newAccount);
          // the session cookie exists before the parallel adds, as on an opened page
          await client.cart;
          const other = await store.newBook(5);
          await expect(await client.add(other.id, 1)).toBeOK;
          const before = line === 'existing' ? 1 : 0;
          if (before) await expect(await client.add(book.id, 1)).toBeOK;
          const answers = await Promise.all(Array.from({ length: 5 },  => client.add(book.id, 1)));
          const statuses = answers.map((answer) => answer.status);
          expect.soft(statuses, `round ${round}: every valid add succeeds`).toEqual([201, 201, 201, 201, 201]);
          const accepted = statuses.filter((status) => status === 201).length;
          expect((await client.quantities)[book.id], `round ${round}: previous + accepted adds`).toBe(before + accepted);
        }
      });
    }
  }

  test('@api @regression parallel adds never pass the stock and each accepted one is counted', async ({ store }) => {
    for (let round = 1; round <= 5; round++) {
      const book = await store.newBook(4);
      const client = await store.guest;
      await expect(await client.add(book.id, 1)).toBeOK;
      const answers = await Promise.all(Array.from({ length: 6 },  => client.add(book.id, 1)));
      const accepted = answers.filter((answer) => answer.status === 201).length;
      const quantity = (await client.quantities)[book.id];
      expect(quantity, `round ${round}`).toBeLessThanOrEqual(4);
      expect(quantity, `round ${round}: 1 + accepted adds`).toBe(1 + accepted);
    }
  });

  test('@api @regression admin and an unverified account add; only the order of the unverified one is refused', async ({ store }) => {
    const book = await store.newBook(20);
    const admin = await store.admin;
    await admin.request.delete('/api/cart');
    expect((await admin.add(book.id)).status).toBe(201);
    await admin.request.delete('/api/cart');
    const account = await store.newAccount(false);
    const client = await store.signedIn(account);
    expect((await client.add(book.id, 2)).status).toBe(201);
    const order = await client.order(account.email);
    expect(order.status).toBe(403);
    expect((await order.json).code).toBe('EMAIL_NOT_VERIFIED');
    expect(await client.quantities).toEqual({ [book.id]: 2 });
  });

  test('@api @regression a cart line answers only to its owner', async ({ store }) => {
    const book = await store.newBook(20);
    const owner = await store.signedIn(await store.newAccount);
    const line = await (await owner.add(book.id, 2)).json;
    const others: Array<[string, StoreClient]> = [...(await shoppers(store)), ['admin', await store.admin]];
    for (const [who, other] of others) {
      for (const response of [
        await other.request.put(`/api/cart/${line.id}`, { data: { quantity: 5 } }),
        await other.request.delete(`/api/cart/${line.id}`),
      ]) {
        expect(response.status, who).toBe(404);
        expect((await response.json).code, who).toBe('CART_ITEM_NOT_FOUND');
      }
      expect(await owner.quantities).toEqual({ [book.id]: 2 });
      // control: the same caller can change a line of their own
      const own = await (await other.add(book.id, 1)).json;
      await expect(await other.request.put(`/api/cart/${own.id}`, { data: { quantity: 2 } })).toBeOK;
      await expect(await other.request.delete(`/api/cart/${own.id}`)).toBeOK;
    }
  });

  test('@api @regression update and removal keep the stock limit and touch only their own line', async ({ store }) => {
    const book = await store.newBook(4);
    const second = await store.newBook(5);
    const client = await store.guest;
    const other = await store.guest;
    await expect(await other.add(book.id, 1)).toBeOK;
    const line = await (await client.add(book.id, 2)).json;
    await expect(await client.add(second.id, 1)).toBeOK;
    await expect(await client.request.put(`/api/cart/${line.id}`, { data: { quantity: 4 } })).toBeOK;
    for (const quantity of [0, 5]) {
      const response = await client.request.put(`/api/cart/${line.id}`, { data: { quantity } });
      expect(response.status, `PUT ${quantity}`).toBe(400);
      expect(await client.quantities).toEqual({ [book.id]: 4, [second.id]: 1 });
    }
    await expect(await client.request.delete(`/api/cart/${line.id}`)).toBeOK;
    expect(await client.quantities).toEqual({ [second.id]: 1 });
    await expect(await client.request.delete('/api/cart')).toBeOK;
    expect(await client.cart).toEqual([]);
    expect(await other.quantities).toEqual({ [book.id]: 1 });
  });

  const badUpdates: Array<[string, string]> = [
    ['-1', '{"quantity":-1}'],
    ['1.5', '{"quantity":1.5}'],
    ['1000', '{"quantity":1000}'],
    ['a string', '{"quantity":"2"}'],
    ['missing', '{}'],
    ['broken body', '{"quantity":'],
  ];
  for (const [name, body] of badUpdates) {
    test(`@api @regression update of a line is refused and changes nothing: quantity ${name}`, async ({ store }) => {
      const book = await store.newBook(2000);
      const client = await store.guest;
      const line = await (await client.add(book.id, 2)).json;
      const response = await client.request.put(`/api/cart/${line.id}`, {
        headers: { 'content-type': 'application/json' },
        data: Buffer.from(body),
      });
      expect(response.status).toBe(400);
      expect((await response.json).code).toBe(body.endsWith(':') ? 'INVALID_JSON' : 'VALIDATION_ERROR');
      expect(await client.quantities).toEqual({ [book.id]: 2 });
      await expect(await client.request.put(`/api/cart/${line.id}`, { data: { quantity: 3 } })).toBeOK;
    });
  }

  test('@api @regression a line holds no more than 999 copies over several adds', async ({ store }) => {
    const book = await store.newBook(2000);
    const client = await store.guest;
    expect((await client.add(book.id, 999)).status).toBe(201);
    const response = await client.add(book.id, 1);
    expect.soft(response.status, 'the 1000th copy is refused').toBeGreaterThanOrEqual(400);
    expect.soft(response.status).toBeLessThan(500);
    // no source names the refusal code, so the message is what is held: it says the limit is the reason
    const refusal: ApiErrorBody = await response.json;
    expect.soft(refusal.error ?? '', 'the refusal says why').toMatch(/999|at most|maximum|limit/i);
    expect(await client.quantities).toEqual({ [book.id]: 999 });
  });

  test('@api @regression an order takes exactly the cart, reduces the stock and empties the cart', async ({ store }) => {
    const a = await store.newBook(10, 12.35);
    const b = await store.newBook(10, 7.99);
    const account = await store.newAccount;
    const client = await store.signedIn(account);
    await expect(await client.add(a.id, 3)).toBeOK;
    await expect(await client.add(b.id, 2)).toBeOK;
    expect(await client.quantities).toEqual({ [a.id]: 3, [b.id]: 2 });
    expect((await client.book(a.id)).stockQuantity).toBe(10);
    const response = await client.order(account.email);
    await expect(response).toBeOK;
    const order = await response.json;
    expect(order.orderItems).toHaveLength(2);
    expect(order.orderItems).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ bookId: a.id, quantity: 3, price: 12.35 }),
        expect.objectContaining({ bookId: b.id, quantity: 2, price: 7.99 }),
      ]),
    );
    expect(order.subtotal).toBe(53.03);
    expect((await client.book(a.id)).stockQuantity).toBe(7);
    expect((await client.book(b.id)).stockQuantity).toBe(8);
    expect(await client.cart).toEqual([]);
  });

  test('@api @regression two parallel orders of one cart make one order', async ({ store }) => {
    for (let round = 1; round <= 3; round++) {
      const book = await store.newBook(10);
      const account = await store.newAccount;
      const client = await store.signedIn(account);
      await expect(await client.add(book.id, 2)).toBeOK;
      await Promise.all([client.order(account.email), client.order(account.email)]);
      expect.soft(await client.orders, `round ${round}: orders`).toHaveLength(1);
      expect((await client.book(book.id)).stockQuantity, `round ${round}: stock taken once`).toBe(8);
    }
  });
});
