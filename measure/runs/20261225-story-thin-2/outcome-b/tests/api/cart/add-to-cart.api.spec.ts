import { test, expect } from '@playwright/test';
import { CartApi, MadeBook } from '../../../core/clients/cartApi';

// Requirements: README "stock is checked when you add items"; openapi "Quantity is added to what is
// already in the cart"; person's answers 2 (1..stock, at most 999 per line) and 6 (every counted success).
// Every test works on books made for it and on shoppers made for it.

test.describe('API: add to cart (POST /api/cart)', () => {
  let admin: CartApi;
  const made: number[] = [];

  async function makeBook(tag: string, stock: number, price = 12.34): Promise<MadeBook> {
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

  test('@api @cart out-of-stock book is refused with OUT_OF_STOCK for guest and user, cart unchanged', async ({ playwright }) => {
    const book = await makeBook('oos', 0);
    const guest = await CartApi.newShopper(playwright);
    const { api: user } = await CartApi.registerAccount(playwright, 'oos');
    for (const shopper of [guest, user]) {
      const before = await shopper.lines();
      const res = await shopper.add(book.id, 1);
      expect(res.status()).toBe(400);
      const body = await res.json();
      expect(body.code).toBe('OUT_OF_STOCK');
      expect(body.error).toContain('out of stock');
      expect(await shopper.lines()).toEqual(before);
    }
  });

  test('@api @cart stock 3: adds up to the stock are taken, the add beyond it is refused (stock-1, stock, stock+1)', async ({ playwright }) => {
    const book = await makeBook('stock3', 3);
    const shopper = await CartApi.newShopper(playwright);
    expect((await shopper.add(book.id, 2)).status()).toBe(201); // stock-1
    expect(await shopper.quantityOf(book.id)).toBe(2);
    expect((await shopper.add(book.id, 1)).status()).toBe(201); // cart+add = stock
    expect(await shopper.quantityOf(book.id)).toBe(3);
    const over = await shopper.add(book.id, 1); // stock+1
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await shopper.quantityOf(book.id)).toBe(3);
  });

  test('@api @cart stock 3: one add of 4 (stock+1) in one call is refused and nothing is added', async ({ playwright }) => {
    const book = await makeBook('stock3-one-call', 3);
    const shopper = await CartApi.newShopper(playwright);
    const res = await shopper.add(book.id, 4);
    expect(res.status()).toBe(400);
    expect((await res.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await shopper.lines()).toEqual([]);
  });

  test('@api @cart stock 1: first add is taken, the second is refused', async ({ playwright }) => {
    const book = await makeBook('stock1', 1);
    const shopper = await CartApi.newShopper(playwright);
    expect((await shopper.add(book.id, 1)).status()).toBe(201);
    const second = await shopper.add(book.id, 1);
    expect(second.status()).toBe(400);
    expect((await second.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await shopper.quantityOf(book.id)).toBe(1);
  });

  test('@api @cart per-line limit 999: 999 is taken, one more is refused, 1000 in one call is refused', async ({ playwright }) => {
    const book = await makeBook('stock1500', 1500);
    const a = await CartApi.newShopper(playwright);
    expect((await a.add(book.id, 999)).status()).toBe(201);
    expect(await a.quantityOf(book.id)).toBe(999);
    const one = await a.add(book.id, 1); // cart+add = 1000
    expect(one.status()).toBeGreaterThanOrEqual(400);
    expect(one.status()).toBeLessThan(500);
    expect(await a.quantityOf(book.id)).toBe(999);

    const b = await CartApi.newShopper(playwright);
    const thousand = await b.add(book.id, 1000);
    expect(thousand.status()).toBe(400);
    expect(await b.lines()).toEqual([]);
  });

  test('@api @cart per-line limit 999: 998 then +2 (cart+add = 1000) is refused', async ({ playwright }) => {
    const book = await makeBook('stock1500b', 1500);
    const shopper = await CartApi.newShopper(playwright);
    expect((await shopper.add(book.id, 998)).status()).toBe(201);
    const res = await shopper.add(book.id, 2);
    expect(res.status()).toBeGreaterThanOrEqual(400);
    expect(res.status()).toBeLessThan(500);
    expect(await shopper.quantityOf(book.id)).toBe(998);
  });

  const invalidQuantities: Array<[string, unknown]> = [
    ['0', 0],
    ['-1', -1],
    ['1.5', 1.5],
    ["'3' (a string)", '3'],
    ['null', null],
    ['1000 (over 999)', 1000],
  ];

  for (const who of ['guest', 'user'] as const) {
    for (const [label, value] of invalidQuantities) {
      test(`@api @cart quantity ${label} is refused with 400 for a ${who}, cart unchanged`, async ({ playwright }) => {
        const book = await makeBook('badqty', 50);
        const shopper = who === 'guest' ? await CartApi.newShopper(playwright) : (await CartApi.registerAccount(playwright, 'badqty')).api;
        // control: a valid add works for this shopper and book
        expect((await shopper.add(book.id, 1)).status()).toBe(201);
        const before = await shopper.lines();
        const res = await shopper.add(book.id, value);
        expect(res.status()).toBe(400);
        expect((await res.json()).error).toBeTruthy();
        expect(await shopper.lines()).toEqual(before);
      });
    }

    test(`@api @cart quantity missing is refused with 400 for a ${who}, cart unchanged`, async ({ playwright }) => {
      const book = await makeBook('noqty', 50);
      const shopper = who === 'guest' ? await CartApi.newShopper(playwright) : (await CartApi.registerAccount(playwright, 'noqty')).api;
      expect((await shopper.add(book.id, 1)).status()).toBe(201);
      const before = await shopper.lines();
      const res = await shopper.request.post(`${shopper.base}/cart`, { data: { bookId: book.id } });
      expect(res.status()).toBe(400);
      expect(await shopper.lines()).toEqual(before);
    });

    test(`@api @cart unknown book id is refused with 404 for a ${who}, cart unchanged`, async ({ playwright }) => {
      const shopper = who === 'guest' ? await CartApi.newShopper(playwright) : (await CartApi.registerAccount(playwright, 'nobook')).api;
      const res = await shopper.add(99999999, 1);
      expect(res.status()).toBe(404);
      expect((await res.json()).code).toBe('BOOK_NOT_FOUND');
      expect(await shopper.lines()).toEqual([]);
    });

    for (const [label, value] of [['a string', '1'], ['0', 0], ['-1', -1], ['1.5', 1.5]] as Array<[string, unknown]>) {
      test(`@api @cart book id ${label} is refused with 400 for a ${who}, cart unchanged`, async ({ playwright }) => {
        const shopper = who === 'guest' ? await CartApi.newShopper(playwright) : (await CartApi.registerAccount(playwright, 'badid')).api;
        const res = await shopper.add(value, 1);
        expect(res.status()).toBe(400);
        expect(await shopper.lines()).toEqual([]);
      });
    }

    for (const [label, raw] of [['empty body', ''], ['bad JSON', '{"bookId":'], ['array body', '[]']] as Array<[string, string]>) {
      test(`@api @cart ${label} is refused with 400 for a ${who}, cart unchanged`, async ({ playwright }) => {
        const shopper = who === 'guest' ? await CartApi.newShopper(playwright) : (await CartApi.registerAccount(playwright, 'badbody')).api;
        const res = await shopper.addRaw(raw);
        expect(res.status()).toBe(400);
        expect(await shopper.lines()).toEqual([]);
      });
    }
  }

  test('@api @cart guest cart is kept by its cookie and is not seen with another cookie', async ({ playwright }) => {
    const book = await makeBook('cookie', 5);
    const guest = await CartApi.newShopper(playwright);
    expect((await guest.add(book.id, 2)).status()).toBe(201);
    expect(await guest.quantityOf(book.id)).toBe(2);
    expect(await guest.quantityOf(book.id)).toBe(2); // read again with the same cookie
    const other = await CartApi.newShopper(playwright);
    expect(await other.lines()).toEqual([]);
  });

  test('@api @cart parallel adds at the stock edge (stock 3, 6 adds of 1) never put more than the stock in the cart', async ({ playwright }) => {
    const book = await makeBook('race-stock', 3);
    const shopper = await CartApi.newShopper(playwright);
    expect((await shopper.add(book.id, 1)).status()).toBe(201); // the line exists before the race
    const answers = await Promise.all(Array.from({ length: 6 }, () => shopper.add(book.id, 1)));
    expect(answers.length).toBe(6);
    expect(await shopper.quantityOf(book.id)).toBeLessThanOrEqual(3);
    const lines = (await shopper.lines()).filter((l) => l.bookId === book.id);
    expect(lines.length).toBeLessThanOrEqual(1);
  });

  // Person's answer 6: every add answered with success is counted in the cart, an add the cart did
  // not count gets an explicit error, the line of a book stays one.
  test('@api @cart parallel adds of 1 on an existing line: every success answer is counted in the cart', async ({ playwright }) => {
    const book = await makeBook('race-count', 50);
    const shopper = await CartApi.newShopper(playwright);
    expect((await shopper.add(book.id, 1)).status()).toBe(201);
    const answers = await Promise.all(Array.from({ length: 5 }, () => shopper.add(book.id, 1)));
    const counted = answers.filter((a) => a.status() === 201).length;
    const lines = (await shopper.lines()).filter((l) => l.bookId === book.id);
    expect(lines.length, 'one line per book').toBe(1);
    expect(lines[0].quantity, `1 + ${counted} successful adds`).toBe(1 + counted);
    for (const a of answers.filter((x) => x.status() !== 201)) expect(a.status()).toBeGreaterThanOrEqual(400);
  });

  test('@api @cart parallel first adds of one book: every success answer is counted and the line stays one', async ({ playwright }) => {
    const book = await makeBook('race-first', 50);
    const shopper = await CartApi.newShopper(playwright);
    const answers = await Promise.all([shopper.add(book.id, 1), shopper.add(book.id, 1)]);
    const counted = answers.filter((a) => a.status() === 201).length;
    const lines = (await shopper.lines()).filter((l) => l.bookId === book.id);
    expect(lines.length).toBeLessThanOrEqual(1);
    expect(lines.reduce((s, l) => s + l.quantity, 0)).toBe(counted);
  });
});
