import { test, expect } from '@playwright/test';
import { CartApi, userCredentials } from '../../../core/clients/cartApi';

// Seeded data of the local stand (bash ../reset-stand.sh): book 1 has stock 10, book 12 stock 1,
// book 11 stock 0. Stock is read from the API where a test depends on it.
const BOOK = 1, LAST_COPY = 12, OUT_OF_STOCK = 11, OTHER_BOOK = 2;

test.describe('Cart / API', () => {
  let guest: CartApi;
  test.beforeEach(async () => { guest = await CartApi.create(); });
  test.afterEach(async () => { await guest.dispose(); });

  test('@api @regression adding the same book twice sums the quantity and total follows the price', async () => {
    const book = await guest.book(BOOK);
    expect((await guest.add(BOOK, 1)).status()).toBe(201);
    const second = await guest.add(BOOK, 3);
    expect(second.status()).toBe(201);
    expect((await second.json()).quantity).toBe(4);
    expect(await guest.items()).toHaveLength(1);
    expect(await guest.total()).toBeCloseTo(book.price * 4, 2);
  });

  test('@api @regression quantity in the cart never exceeds stock', async () => {
    const { stockQuantity } = await guest.book(BOOK);
    expect((await guest.add(BOOK, stockQuantity)).status()).toBe(201);
    const over = await guest.add(BOOK, 1);
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect((await guest.items())[0].quantity).toBe(stockQuantity);
  });

  test('@api @regression out-of-stock book is refused and nothing is added', async () => {
    const r = await guest.add(OUT_OF_STOCK, 1);
    expect(r.status()).toBe(400);
    expect((await r.json()).code).toBe('OUT_OF_STOCK');
    expect(await guest.items()).toHaveLength(0);
  });

  for (const bad of [0, -1, 1.5, 1000, '2']) {
    test(`@api @regression quantity ${JSON.stringify(bad)} is refused with VALIDATION_ERROR`, async () => {
      const r = await guest.add(BOOK, bad);
      expect(r.status()).toBe(400);
      expect((await r.json()).code).toBe('VALIDATION_ERROR');
      expect(await guest.items()).toHaveLength(0);
    });
  }

  test('@api @regression unknown book gives 404 BOOK_NOT_FOUND', async () => {
    const r = await guest.add(999999, 1);
    expect(r.status()).toBe(404);
    expect((await r.json()).code).toBe('BOOK_NOT_FOUND');
  });

  test('@api @regression a guest cannot change or remove another guest cart item', async () => {
    const other = await CartApi.create();
    try {
      const item = await (await other.add(BOOK, 1)).json();
      expect((await guest.update(item.id, 2)).status()).toBe(404);
      expect((await guest.remove(item.id)).status()).toBe(404);
      expect((await other.items())[0].quantity).toBe(1);
    } finally { await other.dispose(); }
  });

  test('@api @regression update sets the quantity and refuses more than stock', async () => {
    const { stockQuantity } = await guest.book(BOOK);
    const item = await (await guest.add(BOOK, 1)).json();
    expect((await (await guest.update(item.id, 3)).json()).quantity).toBe(3);
    const over = await guest.update(item.id, stockQuantity + 1);
    expect(over.status()).toBe(400);
    expect((await guest.items())[0].quantity).toBe(3);
  });

  test('@api @regression simultaneous adds of one copy are all counted', async () => {
    const { stockQuantity } = await guest.book(BOOK);
    const parallel = Math.min(6, stockQuantity - 1);
    await guest.add(BOOK, 1);
    const results = await Promise.all(Array.from({ length: parallel }, () => guest.add(BOOK, 1)));
    const accepted = results.filter((r) => r.status() === 201).length;
    // every add the API accepted must show in the quantity: 1 + accepted
    expect((await guest.items())[0].quantity).toBe(1 + accepted);
  });

  test.describe('merge of the guest cart on sign-in', () => {
    let account: CartApi;
    test.beforeEach(async () => {
      account = await CartApi.create();
      const { email, password } = userCredentials();
      await account.signIn(email, password);
      await account.clear();
    });
    test.afterEach(async () => { await account.clear(); await account.dispose(); });

    test('@api @regression guest items move into an empty account cart', async () => {
      await guest.add(BOOK, 2);
      await guest.add(OTHER_BOOK, 1);
      const { email, password } = userCredentials();
      await guest.signIn(email, password);
      expect((await guest.merge()).status()).toBe(200);
      const items = (await guest.items()).map((i) => [i.bookId, i.quantity]);
      expect(items).toEqual([[BOOK, 2], [OTHER_BOOK, 1]]);
    });

    test('@api @regression the higher quantity wins when the book is in both carts', async () => {
      await account.add(BOOK, 2);
      await guest.add(BOOK, 5);
      const { email, password } = userCredentials();
      await guest.signIn(email, password);
      await guest.merge();
      expect((await guest.items()).map((i) => [i.bookId, i.quantity])).toEqual([[BOOK, 5]]);
    });

    test('@api @regression guest items are kept when the account cart already holds another book', async () => {
      await account.add(OTHER_BOOK, 1);
      await guest.add(BOOK, 2);
      const { email, password } = userCredentials();
      await guest.signIn(email, password);
      await guest.merge();
      const ids = (await guest.items()).map((i) => i.bookId).sort();
      expect(ids).toEqual([BOOK, OTHER_BOOK].sort());
    });
  });

  // Product owner (Q6): the guest session id lives in an HttpOnly cookie so page scripts cannot read it;
  // a response body that carries it defeats that.
  test('@api @regression the guest session id is not returned in a cart response body', async () => {
    const created = await guest.add(BOOK, 1);
    expect(JSON.stringify(await created.json())).not.toContain('sessionId');
    const listed = await guest.getRaw('cart');
    expect(JSON.stringify(await listed.json())).not.toContain('sessionId');
  });

  // Product owner (Q8 b): the server issues the guest session id; a value chosen by the client is not accepted.
  test('@api @regression a guest session id chosen by the client is not accepted', async () => {
    const chosen = await CartApi.createWithCookies([{ name: 'bookstore_session_id', value: 'x' }]);
    try {
      const r = await chosen.add(BOOK, 1);
      const body = await r.text();
      expect(body).not.toContain('"sessionId":"x"');
      expect(r.status()).not.toBe(201);
    } finally { await chosen.dispose(); }
  });

  // Product owner (Q11 b): a token copied before sign-out must not work after it.
  test('@api @regression a session token copied before sign-out stops working after sign-out', async () => {
    const user = await CartApi.create();
    try {
      const { email, password } = userCredentials();
      await user.signIn(email, password);
      const copied = await user.cookies();
      expect(await user.meStatus()).toBe(200);
      await user.signOut();
      const replay = await CartApi.createWithCookies(copied);
      try { expect(await replay.meStatus()).toBe(401); } finally { await replay.dispose(); }
    } finally { await user.dispose(); }
  });

  // Product owner (Q10 b): the cap of 999 is per cart line, so a line may never hold more.
  test('@api @regression a cart line never holds more than 999 copies', async () => {
    const admin = await CartApi.create();
    await admin.signIn(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
    const original = (await guest.book(13)).stockQuantity; // book 13 "Dune", a book of its own for this test
    try {
      await admin.setStock(13, 5000);
      expect((await guest.add(13, 999)).status()).toBe(201);
      await guest.add(13, 1);
      expect((await guest.items())[0].quantity).toBeLessThanOrEqual(999);
    } finally {
      await admin.setStock(13, original);
      await admin.dispose();
    }
  });

  test.describe('checkout from a cart', () => {
    // Each test that changes stock or orders uses a book of its own (tests run in parallel):
    // book 3 "1984" (stock 15) for the stock cut, book 9 "Fahrenheit 451" (stock 7) for the orders.
    const SHORT_BOOK = 3;
    const ORDER_BOOK = 9;
    let account: CartApi;
    let admin: CartApi;
    let originalStock: number;
    let orderBookStock: number;
    test.beforeEach(async () => {
      account = await CartApi.create();
      admin = await CartApi.create();
      const { email, password } = userCredentials();
      await account.signIn(email, password);
      await admin.signIn(process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
      await account.clear();
      originalStock = (await account.book(SHORT_BOOK)).stockQuantity;
      orderBookStock = (await account.book(ORDER_BOOK)).stockQuantity;
    });
    test.afterEach(async () => {
      await admin.setStock(SHORT_BOOK, originalStock);
      await admin.setStock(ORDER_BOOK, orderBookStock);
      await account.clear();
      await account.dispose();
      await admin.dispose();
    });

    // Product owner (Q7): the person must see which book is short and how many remain.
    test('@api @regression the refusal for short stock names the book and how many are left', async () => {
      await account.add(SHORT_BOOK, 2);
      expect((await admin.setStock(SHORT_BOOK, 1)).ok()).toBeTruthy();
      const r = await account.quote();
      expect(r.status()).toBe(400);
      const message: string = (await r.json()).error;
      expect(message).toContain('1984');
      expect(message).toMatch(/\b1\b/);
    });

    // Plain logic: one cart is paid once.
    test('@api @regression one cart submitted six times at once is ordered once', async () => {
      await account.add(ORDER_BOOK, 2);
      const before = await account.orderCount();
      const results = await Promise.all(Array.from({ length: 6 }, () => account.order()));
      expect(results.filter((r) => r.status() === 201 || r.status() === 200).length).toBeGreaterThan(0);
      expect(await account.orderCount() - before).toBe(1);
      expect((await account.book(ORDER_BOOK)).stockQuantity).toBe(orderBookStock - 2);
    });
  });
});
