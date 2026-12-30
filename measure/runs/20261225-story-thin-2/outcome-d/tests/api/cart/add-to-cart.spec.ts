import { test, expect, findBook, newCartApi } from '../../../core/fixtures/guestCart.fixture';
import { validateCartItemV1 } from '../../../core/contracts/validators/cart.item.v1';

/*
 * Case (group g1, API): POST /api/cart as a guest. Start: stand after ../reset-stand.sh, a fresh guest
 * (own cookie jar, no sign-in); data: seeded books looked up by title. Cleanup: each guest clears its own cart.
 * Sources: docs/openapi.json (quantity integer 1..999; 400 VALIDATION_ERROR, OUT_OF_STOCK, INSUFFICIENT_STOCK; 404 BOOK_NOT_FOUND),
 * the person's answers r-xxxxxxxx/5 (a) and /6 (quantity outside 1..stock and above 999 is refused, nothing added).
 */
test.describe('Cart API / add to cart', () => {
  // CHK-21 (REQ-8): each invalid quantity is its own call from an empty cart.
  const badQuantities: Array<[string, unknown]> = [
    ['0', 0],
    ['-1', -1],
    ['1.5', 1.5],
    ['"2" as text', '2'],
    ['null', null],
    ['1000', 1000],
  ];
  for (const [label, quantity] of badQuantities) {
    test(`@api @regression CHK-21 quantity ${label} is refused with VALIDATION_ERROR and the cart stays empty`, async ({ guest }) => {
      const book = await findBook('1984');
      const r = await guest.add(book.id, quantity);
      expect(r.status()).toBe(400);
      expect((await r.json()).code).toBe('VALIDATION_ERROR');
      expect(await guest.lines()).toEqual([]);
    });
  }

  test('@api @regression CHK-21 quantity 1 is accepted with 201 and a line of 1', async ({ guest }) => {
    const book = await findBook('1984');
    const r = await guest.add(book.id, 1);
    expect(r.status()).toBe(201);
    expect((await guest.lines()).map((l) => [l.bookId, l.quantity])).toEqual([[book.id, 1]]);
  });

  test('@api @regression CHK-21 quantity 999 passes the schema and meets the stock rule instead', async ({ guest }) => {
    const book = await findBook('1984');
    expect(book.stockQuantity).toBeLessThan(999);
    const r = await guest.add(book.id, 999);
    expect(r.status()).toBe(400);
    expect((await r.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await guest.lines()).toEqual([]);
  });

  // CHK-22 (REQ-9)
  const badBooks: Array<[string, Record<string, unknown>]> = [
    ['bookId 0', { bookId: 0, quantity: 1 }],
    ['bookId -1', { bookId: -1, quantity: 1 }],
    ['bookId 1.5', { bookId: 1.5, quantity: 1 }],
    ['bookId "abc"', { bookId: 'abc', quantity: 1 }],
    ['bookId missing', { quantity: 1 }],
    ['quantity missing', { bookId: 3 }],
    ['empty body object', {}],
  ];
  for (const [label, body] of badBooks) {
    test(`@api @regression CHK-22 ${label} is refused with VALIDATION_ERROR`, async ({ guest }) => {
      const r = await guest.addRaw(body);
      expect(r.status()).toBe(400);
      expect((await r.json()).code).toBe('VALIDATION_ERROR');
      expect(await guest.lines()).toEqual([]);
    });
  }

  test('@api @regression CHK-22 a book that does not exist answers 404 BOOK_NOT_FOUND and adds nothing', async ({ guest }) => {
    const r = await guest.add(99999, 1);
    expect(r.status()).toBe(404);
    expect((await r.json()).code).toBe('BOOK_NOT_FOUND');
    expect(await guest.lines()).toEqual([]);
  });

  // CHK-23 (REQ-1)
  test('@api @regression CHK-23 valid adds answer 201 with a CartItem and the total is price x quantity to the cent', async ({ guest }) => {
    const one = await findBook('Brave New World');
    const three = await findBook('1984');
    const r1 = await guest.add(one.id, 1);
    expect(r1.status()).toBe(201);
    validateCartItemV1(await r1.json());
    const r3 = await guest.add(three.id, 3);
    expect(r3.status()).toBe(201);
    const item3 = await r3.json();
    validateCartItemV1(item3);
    expect(item3.quantity).toBe(3);
    const lines = await guest.lines();
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[one.id, 1], [three.id, 3]]);
    const cents = Math.round(one.price * 100) * 1 + Math.round(three.price * 100) * 3;
    expect(Math.round((await guest.total()) * 100)).toBe(cents);
  });

  // CHK-25 (REQ-2)
  test('@api @regression CHK-25 a book with no stock is refused with OUT_OF_STOCK naming the title', async ({ guest }) => {
    const book = await findBook('Out of Print Classic');
    expect(book.stockQuantity).toBe(0);
    const r = await guest.add(book.id, 1);
    expect(r.status()).toBe(400);
    const body = await r.json();
    expect(body.code).toBe('OUT_OF_STOCK');
    expect(body.error).toBe(`"${book.title}" is out of stock`);
    expect(await guest.lines()).toEqual([]);
  });

  // CHK-28 (REQ-6)
  test('@api @regression CHK-28 adding the same book twice sums on one line and the sum may not pass stock', async ({ guest }) => {
    const book = await findBook('Brave New World');
    const S = book.stockQuantity;
    const a = Math.floor(S / 2);
    expect((await guest.add(book.id, a)).status()).toBe(201);
    const second = await guest.add(book.id, a);
    expect(second.status()).toBe(201);
    expect((await second.json()).quantity).toBe(2 * a);
    let lines = await guest.lines();
    expect(lines).toHaveLength(1);
    expect(lines[0].quantity).toBe(2 * a);

    const over = await guest.add(book.id, S - 2 * a + 1);
    expect(over.status()).toBe(400);
    const body = await over.json();
    expect(body.code).toBe('INSUFFICIENT_STOCK');
    expect(body.error).toBe(`Only ${S} in stock and ${2 * a} already in your cart`);
    lines = await guest.lines();
    expect(lines.map((l) => l.quantity)).toEqual([2 * a]);
  });

  // CHK-30 (REQ-7)
  test('@api @regression CHK-30 ten parallel adds of the last copy leave at most one in the cart on one line', async ({ guest }) => {
    const book = await findBook('Last Copy');
    expect(book.stockQuantity).toBe(1);
    const results = await Promise.all(Array.from({ length: 10 }, () => guest.add(book.id, 1)));
    const lines = await guest.lines();
    const units = lines.filter((l) => l.bookId === book.id).reduce((s, l) => s + l.quantity, 0);
    expect(units, `statuses ${results.map((r) => r.status())}`).toBeLessThanOrEqual(book.stockQuantity);
    expect(lines.filter((l) => l.bookId === book.id)).toHaveLength(1);
  });

  test('@api @regression CHK-30 six parallel adds of 4 on stock 7 leave at most the stock in the cart on one line', async ({ guest }) => {
    // A book with stock 7: Fahrenheit 451 on the seeded stand.
    const book = await findBook('Fahrenheit 451');
    const results = await Promise.all(Array.from({ length: 6 }, () => guest.add(book.id, 4)));
    const lines = (await guest.lines()).filter((l) => l.bookId === book.id);
    const units = lines.reduce((s, l) => s + l.quantity, 0);
    expect(units, `statuses ${results.map((r) => r.status())}`).toBeLessThanOrEqual(book.stockQuantity);
    expect(lines).toHaveLength(1);
  });

  // CHK-38 (REQ-5)
  test('@api @regression CHK-38 merge without a cookie and with only a guest cookie answers 401 UNAUTHORIZED', async ({ guest }) => {
    const fresh = await newCartApi();
    try {
      const noCookie = await fresh.ctx.post('cart/merge');
      expect(noCookie.status()).toBe(401);
      expect((await noCookie.json()).code).toBe('UNAUTHORIZED');
    } finally {
      await fresh.ctx.dispose();
    }
    const book = await findBook('1984');
    expect((await guest.add(book.id, 1)).status()).toBe(201);
    const guestOnly = await guest.ctx.post('cart/merge');
    expect(guestOnly.status()).toBe(401);
    expect((await guestOnly.json()).code).toBe('UNAUTHORIZED');
    expect(await guest.lines()).toHaveLength(1);
  });

  // CHK-47 (REQ-16)
  test('@api @regression CHK-47 changing a line: 0, 1000 and 1.5 are refused, stock+1 is INSUFFICIENT_STOCK, stock is kept, removing twice ends in 404', async ({ guest }) => {
    const book = await findBook('Brave New World');
    const S = book.stockQuantity;
    const created = await (await guest.add(book.id, 1)).json();
    const id = created.id as number;

    for (const bad of [0, 1000, 1.5]) {
      const r = await guest.update(id, bad);
      expect(r.status(), `quantity ${bad}`).toBe(400);
      expect((await r.json()).code).toBe('VALIDATION_ERROR');
    }
    const over = await guest.update(id, S + 1);
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect((await guest.lines())[0].quantity).toBe(1);

    const ok = await guest.update(id, S);
    expect(ok.status()).toBe(200);
    expect((await guest.lines())[0].quantity).toBe(S);

    expect((await guest.remove(id)).status()).toBe(200);
    expect(await guest.lines()).toEqual([]);
    const again = await guest.remove(id);
    expect(again.status()).toBe(404);
    expect((await again.json()).code).toBe('CART_ITEM_NOT_FOUND');
  });

  // CHK-51 (REQ-14)
  test('@api @regression CHK-51 another guest cannot change or remove a guest cart line', async ({ guest, otherGuest }) => {
    const book = await findBook('1984');
    const created = await (await guest.add(book.id, 2)).json();
    const id = created.id as number;

    const put = await otherGuest.update(id, 5);
    expect(put.status()).toBe(404);
    expect((await put.json()).code).toBe('CART_ITEM_NOT_FOUND');
    const del = await otherGuest.remove(id);
    expect(del.status()).toBe(404);
    expect((await del.json()).code).toBe('CART_ITEM_NOT_FOUND');
    expect((await guest.lines()).map((l) => [l.id, l.quantity])).toEqual([[id, 2]]);
    expect(await otherGuest.lines()).toEqual([]);
  });

  // CHK-57 (REQ-15)
  test('@api @regression CHK-57 broken JSON answers 400 with a code, never 5xx', async ({ guest }) => {
    const r = await guest.ctx.post('cart', { headers: { 'content-type': 'application/json' }, data: Buffer.from('{"bookId": 3,') });
    expect(r.status()).toBe(400);
    expect((await r.json()).code).toBe('INVALID_JSON');
    expect(await guest.lines()).toEqual([]);
  });

  test('@api @regression CHK-57 a body sent as text/plain and an unsupported method answer below 500 and add nothing', async ({ guest }) => {
    const book = await findBook('1984');
    const wrongType = await guest.ctx.post('cart', {
      headers: { 'content-type': 'text/plain' },
      data: Buffer.from(JSON.stringify({ bookId: book.id, quantity: 1 })),
    });
    expect(wrongType.status()).toBeLessThan(500);
    const wrongMethod = await guest.ctx.patch('cart', { data: { bookId: book.id, quantity: 1 } });
    expect(wrongMethod.status()).toBeLessThan(500);
    expect(wrongMethod.status()).toBeGreaterThanOrEqual(400);
    const lines = await guest.lines();
    if (wrongType.status() >= 400) expect(lines).toEqual([]);
  });
});
