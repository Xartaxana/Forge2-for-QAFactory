import { test, expect } from '../../../core/fixtures/guestCart.fixture';

const cents = (n: number) => Math.round(n * 100);

test.describe('Cart API / guest add', () => {
  test('@api @regression POST /cart quantity 1 returns 201 with the item, and a second add of the same book sums the quantities', async ({ guestApi, book }) => {
    const first = await guestApi.add({ bookId: book.id, quantity: 1 });
    expect(first.status()).toBe(201);
    expect(await first.json()).toMatchObject({ bookId: book.id, quantity: 1, userId: null }); // a guest item, owned by a session

    const second = await guestApi.add({ bookId: book.id, quantity: 2 });
    expect(second.status()).toBe(201);
    expect(await second.json()).toMatchObject({ bookId: book.id, quantity: 3 });
    expect(await guestApi.items()).toHaveLength(1);
  });

  test('@api @regression POST /cart quantity equal to stock is accepted', async ({ guestApi, book }) => {
    const r = await guestApi.add({ bookId: book.id, quantity: book.stockQuantity });
    expect(r.status()).toBe(201);
    expect(await r.json()).toMatchObject({ quantity: book.stockQuantity });
  });

  test('@api @regression POST /cart quantity stock+1 answers 400 INSUFFICIENT_STOCK and adds nothing', async ({ guestApi, book }) => {
    const r = await guestApi.add({ bookId: book.id, quantity: book.stockQuantity + 1 });
    expect(r.status()).toBe(400);
    expect(await r.json()).toMatchObject({ code: 'INSUFFICIENT_STOCK' });
    expect(await guestApi.items()).toEqual([]);
  });

  test('@api @regression POST /cart quantity 999 (top of the schema range, above stock) answers 400 INSUFFICIENT_STOCK, not a validation error', async ({ guestApi, book }) => {
    const r = await guestApi.add({ bookId: book.id, quantity: 999 });
    expect(r.status()).toBe(400);
    expect(await r.json()).toMatchObject({ code: 'INSUFFICIENT_STOCK' });
  });

  test('@api @regression a second add that pushes the sum above stock answers 400 INSUFFICIENT_STOCK and keeps the first quantity', async ({ guestApi, book }) => {
    expect((await guestApi.add({ bookId: book.id, quantity: book.stockQuantity })).status()).toBe(201);
    const r = await guestApi.add({ bookId: book.id, quantity: 1 });
    expect(r.status()).toBe(400);
    expect(await r.json()).toMatchObject({ code: 'INSUFFICIENT_STOCK' });
    const items = await guestApi.items();
    expect(items).toHaveLength(1);
    expect(items[0].quantity).toBe(book.stockQuantity);
  });

  // Each invalid quantity on its own: the schema says an integer 1..999
  const invalidQuantities: [string, unknown][] = [
    ['0 (below the minimum)', 0],
    ['-1 (negative)', -1],
    ['1000 (above the maximum)', 1000],
    ['1.5 (not a whole number)', 1.5],
    ['"a" (text)', 'a'],
    ['"2" (number as text)', '2'],
    ['null', null],
  ];
  for (const [label, quantity] of invalidQuantities) {
    test(`@api @regression POST /cart quantity ${label} answers 400 VALIDATION_ERROR and adds nothing`, async ({ guestApi, book }) => {
      const r = await guestApi.add({ bookId: book.id, quantity });
      expect(r.status()).toBe(400);
      expect(await r.json()).toMatchObject({ code: 'VALIDATION_ERROR' });
      expect(await guestApi.items()).toEqual([]);
    });
  }

  test('@api @regression POST /cart without quantity answers 400 VALIDATION_ERROR and adds nothing', async ({ guestApi, book }) => {
    const r = await guestApi.add({ bookId: book.id });
    expect(r.status()).toBe(400);
    expect(await r.json()).toMatchObject({ code: 'VALIDATION_ERROR' });
    expect(await guestApi.items()).toEqual([]);
  });

  test('@api @regression POST /cart without bookId answers 400 VALIDATION_ERROR', async ({ guestApi }) => {
    const r = await guestApi.add({ quantity: 1 });
    expect(r.status()).toBe(400);
    expect(await r.json()).toMatchObject({ code: 'VALIDATION_ERROR' });
  });

  test('@api @regression POST /cart with a broken JSON body answers 400 VALIDATION_ERROR and adds nothing', async ({ guestApi }) => {
    const r = await guestApi.addRaw('{"bookId": 1, "quantity": ');
    expect(r.status()).toBe(400);
    expect(await r.json()).toMatchObject({ code: 'VALIDATION_ERROR' });
    expect(await guestApi.items()).toEqual([]);
  });

  test('@api @regression POST /cart for an unknown book answers 404 BOOK_NOT_FOUND', async ({ guestApi }) => {
    const r = await guestApi.add({ bookId: 99999999, quantity: 1 });
    expect(r.status()).toBe(404);
    expect(await r.json()).toMatchObject({ code: 'BOOK_NOT_FOUND' });
  });
});

test.describe('Cart API / guest changes and removes items', () => {
  test('@api @regression PUT /cart/{id} sets the quantity up to stock and refuses stock+1 with 400 INSUFFICIENT_STOCK, keeping the old quantity', async ({ guestApi, book }) => {
    const item = await (await guestApi.add({ bookId: book.id, quantity: 1 })).json();

    const atStock = await guestApi.setQuantity(item.id, book.stockQuantity);
    expect(atStock.status()).toBe(200);
    expect(await atStock.json()).toMatchObject({ quantity: book.stockQuantity });

    const over = await guestApi.setQuantity(item.id, book.stockQuantity + 1);
    expect(over.status()).toBe(400);
    expect(await over.json()).toMatchObject({ code: 'INSUFFICIENT_STOCK' });
    expect((await guestApi.items())[0].quantity).toBe(book.stockQuantity);
  });

  test('@api @regression PUT /cart/{id} with quantity 0 answers 400 VALIDATION_ERROR', async ({ guestApi, book }) => {
    const item = await (await guestApi.add({ bookId: book.id, quantity: 2 })).json();
    const r = await guestApi.setQuantity(item.id, 0);
    expect(r.status()).toBe(400);
    expect(await r.json()).toMatchObject({ code: 'VALIDATION_ERROR' });
    expect((await guestApi.items())[0].quantity).toBe(2);
  });

  test('@api @regression DELETE /cart/{id} removes the item, a second delete answers 404 CART_ITEM_NOT_FOUND', async ({ guestApi, book }) => {
    const item = await (await guestApi.add({ bookId: book.id, quantity: 1 })).json();
    expect((await guestApi.removeItem(item.id)).status()).toBe(200);
    expect(await guestApi.items()).toEqual([]);
    const again = await guestApi.removeItem(item.id);
    expect(again.status()).toBe(404);
    expect(await again.json()).toMatchObject({ code: 'CART_ITEM_NOT_FOUND' });
  });

  test('@api @regression DELETE /cart empties the cart', async ({ guestApi, catalog }) => {
    const [a, b] = catalog.filter((x) => x.stockQuantity > 0);
    await guestApi.add({ bookId: a.id, quantity: 1 });
    await guestApi.add({ bookId: b.id, quantity: 1 });
    expect(await guestApi.items()).toHaveLength(2);
    expect((await guestApi.clear()).status()).toBe(200);
    expect(await guestApi.items()).toEqual([]);
  });

  test("@api @regression another guest cannot change or remove a guest's item: 404 CART_ITEM_NOT_FOUND and the item is unchanged", async ({ guestApi, guestApi2, book }) => {
    const item = await (await guestApi.add({ bookId: book.id, quantity: 2 })).json();

    const put = await guestApi2.setQuantity(item.id, 3);
    expect(put.status()).toBe(404);
    expect(await put.json()).toMatchObject({ code: 'CART_ITEM_NOT_FOUND' });
    const del = await guestApi2.removeItem(item.id);
    expect(del.status()).toBe(404);

    expect(await guestApi2.items()).toEqual([]);
    const mine = await guestApi.items();
    expect(mine).toHaveLength(1);
    expect(mine[0].quantity).toBe(2);
  });
});

test.describe('Cart API / total', () => {
  test('@api @regression GET /cart/total is 0 for an empty cart', async ({ guestApi }) => {
    expect(await guestApi.total()).toBe(0);
  });

  test('@api @regression GET /cart/total equals the sum of price x quantity of the items to the cent', async ({ guestApi, catalog }) => {
    // books with cents in the price make a rounding slip visible
    const picks = catalog.filter((b) => b.stockQuantity >= 3 && cents(b.price) % 100 !== 0).slice(0, 3);
    expect(picks.length).toBe(3);
    const qtys = [3, 2, 1];
    let expectedCents = 0;
    for (let i = 0; i < picks.length; i++) {
      expect((await guestApi.add({ bookId: picks[i].id, quantity: qtys[i] })).status()).toBe(201);
      expectedCents += cents(picks[i].price) * qtys[i];
    }
    expect(cents(await guestApi.total())).toBe(expectedCents);
  });
});
