import { test, expect, verifiedUser } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { APIRequest } from '@playwright/test';

/** A session of its own: a guest with an established cart cookie, or a signed-in user. */
async function session(request: APIRequest, account?: { email: string; password: string }) {
  const context = await request.newContext({ storageState: { cookies: [], origins: [] } });
  const api = new ShopApi(context);
  if (account) await api.signIn(account.email, account.password);
  await api.cart();
  return { api, dispose: () => context.dispose() };
}

test.describe('API: cart limits', () => {
  for (const [row, stock, existing] of [['existing line', 100, 1], ['no line yet', 100, 0], ['stock 3', 3, 0]] as const) {
    test(`@api @regression simultaneous adds are each counted or refused: ${row}`, async ({ playwright, newBook }) => {
      const book = await newBook(1, stock);
      const { api, dispose } = await session(playwright.request);
      // the first add of another book gives the guest its cart cookie
      await api.put((await newBook(1, 5)).id, 1);
      if (existing) await api.put(book.id, existing);

      const answers = await Promise.all(Array.from({ length: 10 }, () => api.add(book.id, 1)));
      const statuses = answers.map((r) => r.status());
      const accepted = statuses.filter((s) => s === 201).length;
      const lines = (await api.cart()).filter((l) => l.bookId === book.id);
      const bodies = await Promise.all(answers.filter((r) => r.status() !== 201).map((r) => r.json()));

      expect.soft(lines.length, 'one line per book').toBe(1);
      expect.soft(lines[0]?.quantity, `grows by the number of 201 answers (${statuses.join(',')})`).toBe(existing + accepted);
      expect.soft(lines[0]?.quantity ?? 0, 'never above stock').toBeLessThanOrEqual(stock);
      expect(
        bodies.filter((b) => !['INSUFFICIENT_STOCK', 'OUT_OF_STOCK'].includes(b.code)).map((b) => b.error),
        'every refusal has a reason the shopper can act on',
      ).toEqual([]);
      await dispose();
    });
  }

  test('@api @regression cart quantity cannot exceed stock on add and on change', async ({ playwright, newBook }) => {
    const book = await newBook(1, 5);
    const { api, dispose } = await session(playwright.request);
    const over = await api.add(book.id, 6);
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await api.quantityOf(book.id)).toBe(0);
    const line = await api.put(book.id, 5);
    expect((await (await api.add(book.id, 1)).json()).code).toBe('INSUFFICIENT_STOCK');
    expect((await (await api.change(line.id, 6)).json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await api.quantityOf(book.id)).toBe(5);
    expect((await api.change(line.id, 5)).status()).toBe(200);
    await dispose();
  });

  for (const [bookId, status] of [[999999, 404], [99999999999, 400]] as const) {
    test(`@api @regression adding an unknown book is refused: ${bookId}`, async ({ playwright }) => {
      const { api, dispose } = await session(playwright.request);
      const r = await api.add(bookId, 1);
      if (status === 404) {
        expect(r.status()).toBe(404);
        expect((await r.json()).code).toBe('BOOK_NOT_FOUND');
      } else {
        // the exact code for an oversized id is stated nowhere: any client error, not a 500
        expect(r.status(), 'an oversized id is refused, not a server error').toBeGreaterThanOrEqual(400);
        expect(r.status(), 'an oversized id is refused, not a server error').toBeLessThan(500);
      }
      expect(await api.cart()).toEqual([]);
      await dispose();
    });
  }

  test('@api @regression adding an out-of-stock book is refused', async ({ playwright, newBook }) => {
    const book = await newBook(1, 0);
    const { api, dispose } = await session(playwright.request);
    const r = await api.add(book.id, 1);
    expect(r.status()).toBe(400);
    expect((await r.json()).code).toBe('OUT_OF_STOCK');
    expect(await api.cart()).toEqual([]);
    await dispose();
  });

  test('@api @regression a cart line cannot exceed 999 copies by adding in parts', async ({ playwright, newBook }) => {
    const book = await newBook(1, 2000);
    const { api, dispose } = await session(playwright.request);
    await api.put(book.id, 999);
    const r = await api.add(book.id, 1);
    expect.soft(r.status(), 'the add of the 1000th copy is refused').toBe(400);
    expect(await api.quantityOf(book.id), 'the line stays at 999').toBe(999);
    await dispose();
  });

  for (const [row, owner, stranger] of [
    ['guest to guest', 'guest', 'guest'],
    ['user to user', 'user', 'user'],
    ['guest to user', 'user', 'guest'],
    ['user to guest', 'guest', 'user'],
  ] as const) {
    test(`@api @regression a cart cannot be read or changed by another guest or user: ${row}`, async ({ playwright, newBook, newUser }) => {
      const book = await newBook(2, 50);
      const other = await newBook(3, 50);
      const a = await session(playwright.request, owner === 'user' ? await newUser() : undefined);
      const b = await session(playwright.request, stranger === 'user' ? await newUser() : undefined);
      const line = await a.api.put(book.id, 2);
      await b.api.put(other.id, 1);

      expect((await b.api.change(line.id, 7)).status()).toBe(404);
      expect((await b.api.remove(line.id)).status()).toBe(404);
      expect((await b.api.cart()).map((l) => l.bookId), "only the caller's cart").toEqual([other.id]);
      expect(await b.api.cartTotal()).toBe(3);
      await b.api.clearCart();
      expect(await b.api.cart()).toEqual([]);
      expect(await a.api.cart(), "the owner's cart is unchanged").toMatchObject([{ bookId: book.id, quantity: 2 }]);
      await a.dispose();
      await b.dispose();
    });
  }
});

test.describe('API: ordering the cart', () => {
  // these tests share the one verified account: run with --workers=1
  test('@api @regression one cart placed twice at once makes one order', async ({ playwright, admin, newBook }) => {
    const book = await newBook(5, 10);
    const { api, dispose } = await session(playwright.request, verifiedUser());
    await api.clearCart();
    await api.put(book.id, 1);

    const answers = await Promise.all([api.placeOrder(), api.placeOrder()]);
    const statuses = answers.map((r) => r.status());

    expect.soft(await api.ordersWith(book.id), `one order with that book (answers ${statuses})`).toHaveLength(1);
    expect.soft(await admin.stockOf(book.id), 'stock falls once').toBe(9);
    expect(statuses.filter((s) => s >= 500), 'no server error').toEqual([]);
    await dispose();
  });

  test('@api @regression an order above the remaining stock is refused', async ({ playwright, admin, newBook }) => {
    const { api, dispose } = await session(playwright.request, verifiedUser());
    for (const stock of [1, 0]) {
      const book = await newBook(5, 10);
      await api.clearCart();
      await api.put(book.id, 3);
      await admin.updateBook(book.id, { stockQuantity: stock });

      const r = await api.placeOrder();

      expect.soft(r.status(), `stock ${stock}: refused`).toBeGreaterThanOrEqual(400);
      expect.soft(r.status(), `stock ${stock}: no server error`).toBeLessThan(500);
      expect.soft((await r.json()).error, `stock ${stock}: the reason names the stock`).toMatch(/stock/i);
      expect.soft(await api.ordersWith(book.id), `stock ${stock}: no order`).toHaveLength(0);
    }
    await api.clearCart();
    await dispose();
  });

  test('@api @regression a book added while an order is being placed is ordered or stays in the cart', async ({ playwright, newBook }) => {
    const ordered = await newBook(1, 500);
    const others = [];
    for (let i = 0; i < 4; i++) others.push(await newBook(1, 500));
    const { api, dispose } = await session(playwright.request, verifiedUser());
    const lost: string[] = [];

    // the loss needs an add to land inside the order, so several orders are placed
    for (let round = 1; round <= 5; round++) {
      await api.clearCart();
      await api.put(ordered.id, 1);
      const before = (await api.ordersWith(ordered.id)).map((o) => o.id);
      let placed = false;
      const order = api.placeOrder().finally(() => (placed = true));
      const accepted = new Map<number, number>([[ordered.id, 1]]);
      // one adder per book, each waiting for its own answer, so no two adds touch the same line at once
      await Promise.all(
        [ordered, ...others].map(async (book, n) => {
          await new Promise((done) => setTimeout(done, n * 5));
          for (let i = 0; !placed && i < 50; i++) {
            if ((await api.add(book.id, 1)).status() === 201) accepted.set(book.id, (accepted.get(book.id) ?? 0) + 1);
          }
        }),
      );
      expect((await order).status(), 'setup: the order is placed').toBe(201);
      expect(accepted.size, 'setup: adds were made while the order was being placed').toBeGreaterThan(1);

      const made = (await api.ordersWith(ordered.id)).find((o) => !before.includes(o.id))!;
      for (const [bookId, count] of accepted) {
        const found =
          (await api.quantityOf(bookId)) + made.orderItems.filter((i) => i.bookId === bookId).reduce((sum, i) => sum + i.quantity, 0);
        if (found !== count) {
          const name = bookId === ordered.id ? 'the ordered book' : 'another book';
          lost.push(`order ${round}, ${name} ${bookId}: added ${count}, ordered or in the cart ${found}`);
        }
      }
    }
    expect(lost, 'every accepted add is in the order or in the cart').toEqual([]);
    await api.clearCart();
    await dispose();
  });

  for (const [row, price, stock, quantity] of [['a free book', 0, 5, 1], ['999 copies at 100000', 100000, 2000, 999]] as const) {
    test(`@api @regression an order at a price extreme never ends in a server error: ${row}`, async ({ playwright, newBook }) => {
      const book = await newBook(price, stock);
      const { api, dispose } = await session(playwright.request, verifiedUser());
      await api.clearCart();
      await api.put(book.id, quantity);

      const r = await api.placeOrder();

      expect(r.status(), 'accepted or refused with a reason').toBeLessThan(500);
      await api.clearCart();
      await dispose();
    });
  }
});
