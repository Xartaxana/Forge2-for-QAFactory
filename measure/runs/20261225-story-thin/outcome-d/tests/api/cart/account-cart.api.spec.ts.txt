import { test, expect, Shopper } from '../../../core/fixtures/accountCart.fixture';
import { readBook } from '../../../core/clients/accountClient';
import { cfg } from '../../../core/config';

const card = (number: string) => ({ number, expMonth: 12, expYear: 2035, cvc: '123' });
const orderBody = (cardNumber: string) => ({
  shippingMethod: 'STANDARD',
  card: card(cardNumber),
  customerName: 'QA Cart',
  customerEmail: 'qa-cart@example.test',
  customerAddress: '1 Test Street',
});
const byBook = (items: { bookId: number; quantity: number }[]) => Object.fromEntries(items.map((i) => [i.bookId, i.quantity]));

test.describe('Cart API / signed-in add and stock', () => {
  test('@api @regression a book with stock 0 is refused with OUT_OF_STOCK and the cart stays empty', async ({ newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 0 });

    const r = await user.cart.add({ bookId: book.id, quantity: 1 });

    expect(r.status()).toBe(400);
    const body = await r.json();
    expect(body.code).toBe('OUT_OF_STOCK');
    expect(body.error).toContain('out of stock');
    expect(await user.cart.items()).toEqual([]);
  });

  test('@api @regression a book with stock 1: the first add is accepted, the second is refused and the quantity stays 1', async ({ newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 1 });

    expect((await user.cart.add({ bookId: book.id, quantity: 1 })).status()).toBe(201);
    const second = await user.cart.add({ bookId: book.id, quantity: 1 });

    expect(second.status()).toBe(400);
    expect((await second.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 1 });
  });

  test('@api @regression a cart quantity change above stock is refused with INSUFFICIENT_STOCK and the old quantity stays', async ({ newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 3 });
    const item = await (await user.cart.add({ bookId: book.id, quantity: 2 })).json();

    expect((await user.cart.setQuantity(item.id, 3)).status()).toBe(200);
    const over = await user.cart.setQuantity(item.id, 4);

    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 3 });
  });
});

test.describe('Cart API / guest cart joins the account cart at sign-in', () => {
  type Row = {
    name: string;
    guest: Record<'A' | 'B', number | undefined>;
    account: Record<'A' | 'B', number | undefined>;
    stockAfterGuestAdd?: number; // stock of book A lowered by the admin once the guest has added
    expected: Record<'A' | 'B', number | undefined>;
  };
  const rows: Row[] = [
    { name: 'same book, guest quantity higher: the higher wins', guest: { A: 3, B: undefined }, account: { A: 1, B: undefined }, expected: { A: 3, B: undefined } },
    { name: 'same book, account quantity higher: the higher wins', guest: { A: 1, B: undefined }, account: { A: 4, B: undefined }, expected: { A: 4, B: undefined } },
    { name: 'same book, guest quantity above the stock left: capped at stock', guest: { A: 5, B: undefined }, account: { A: 1, B: undefined }, stockAfterGuestAdd: 3, expected: { A: 3, B: undefined } },
    { name: 'different books: both kept', guest: { A: 2, B: undefined }, account: { A: undefined, B: 2 }, expected: { A: 2, B: 2 } },
    { name: 'account cart empty: the guest book moves over', guest: { A: 2, B: undefined }, account: { A: undefined, B: undefined }, expected: { A: 2, B: undefined } },
    { name: 'guest cart empty: the account cart is unchanged', guest: { A: undefined, B: undefined }, account: { A: 2, B: undefined }, expected: { A: 2, B: undefined } },
  ];

  for (const row of rows) {
    test(`@api @regression merge at sign-in, ${row.name}`, async ({ newShopper, ownBook, adminApi }) => {
      const books = { A: await ownBook({ stockQuantity: 5 }), B: await ownBook({ stockQuantity: 5 }) };
      const person = await newShopper();
      for (const key of ['A', 'B'] as const) {
        const qty = row.account[key];
        if (qty) expect((await person.cart.add({ bookId: books[key].id, quantity: qty })).status()).toBe(201);
      }
      await person.signOut();
      for (const key of ['A', 'B'] as const) {
        const qty = row.guest[key];
        if (qty) expect((await person.cart.add({ bookId: books[key].id, quantity: qty })).status()).toBe(201);
      }
      if (row.stockAfterGuestAdd !== undefined) {
        expect((await adminApi.update(books.A.id, { stockQuantity: row.stockAfterGuestAdd })).status()).toBe(200);
      }

      await person.signIn();
      const merged = await person.post('/cart/merge', {});

      expect(merged.status()).toBe(200);
      const want: Record<number, number> = {};
      for (const key of ['A', 'B'] as const) if (row.expected[key]) want[books[key].id] = row.expected[key]!;
      expect(byBook(await person.cart.items())).toEqual(want);
      // nothing is doubled: the guest cart is gone once the person signs out again
      await person.signOut();
      expect(await person.cart.items()).toEqual([]);
    });
  }

  test('@api @regression merge without sign-in answers 401 UNAUTHORIZED and leaves the guest cart', async ({ guest, ownBook }) => {
    const book = await ownBook();
    await guest.cart.add({ bookId: book.id, quantity: 2 });

    const r = await guest.post('/cart/merge', {});

    expect(r.status()).toBe(401);
    expect((await r.json()).code).toBe('UNAUTHORIZED');
    expect(byBook(await guest.cart.items())).toEqual({ [book.id]: 2 });
  });
});

test.describe('Cart API / whose cart it is', () => {
  const roles = ['verified user', 'unverified user', 'admin'] as const;
  for (const role of roles) {
    test(`@api @regression the cart of a ${role} survives sign-out and sign-in`, async ({ newShopper, ownBook }) => {
      const book = await ownBook();
      let person: Shopper;
      if (role === 'admin') {
        const { request } = await import('@playwright/test');
        const ctx = await request.newContext({ storageState: { cookies: [], origins: [] } });
        person = new Shopper(ctx, cfg.EMAIL_USER, cfg.EMAIL_PASS, null);
        await person.signIn();
        await person.cart.clear();
      } else {
        person = await newShopper({ verified: role === 'verified user' });
      }
      try {
        expect((await person.cart.add({ bookId: book.id, quantity: 2 })).status()).toBe(201);

        await person.signOut();
        expect(await person.cart.items(), 'signed out, the cookie jar sees only the guest cart').toEqual([]);
        await person.signIn();

        expect(byBook(await person.cart.items())).toEqual({ [book.id]: 2 });
      } finally {
        if (role === 'admin') {
          await person.signIn();
          await person.cart.clear();
          await person.ctx.dispose();
        }
      }
    });
  }

  test('@api @regression another user and a guest never see or change the cart of a signed-in user', async ({ newShopper, guest, ownBook }) => {
    const book = await ownBook();
    const owner = await newShopper();
    const other = await newShopper();
    const item = await (await owner.cart.add({ bookId: book.id, quantity: 2 })).json();

    expect(await other.cart.items()).toEqual([]);
    expect(await guest.cart.items()).toEqual([]);
    expect((await other.cart.setQuantity(item.id, 1)).status()).toBe(404);
    expect((await guest.cart.removeItem(item.id)).status()).toBe(404);
    expect(byBook(await owner.cart.items())).toEqual({ [book.id]: 2 });
  });
});

test.describe('Cart API / price changed while the book is in the cart', () => {
  test('@api @regression after the admin changes the price the cart total and the checkout quote use the new price', async ({ newShopper, ownBook, adminApi }) => {
    const user = await newShopper();
    const book = await ownBook({ price: 12.34, stockQuantity: 5 });
    await user.cart.add({ bookId: book.id, quantity: 2 });
    expect(await user.cart.total()).toBeCloseTo(24.68, 2);

    expect((await adminApi.update(book.id, { price: 15.5 })).status()).toBe(200);

    expect(await user.cart.total()).toBeCloseTo(31.0, 2);
    const quote = await (await user.post('/checkout/quote', { shippingMethod: 'STANDARD' })).json();
    expect(quote.subtotal).toBeCloseTo(31.0, 2);
  });
});

test.describe('Cart API / checkout uses the cart', () => {
  test('@api @regression checkout with an empty cart is refused with ORDER_REJECTED and makes no order', async ({ newShopper }) => {
    const user = await newShopper({ verified: true });

    const r = await user.post('/orders', orderBody('4242424242424242'));

    expect(r.status()).toBe(400);
    expect((await r.json()).code).toBe('ORDER_REJECTED');
    expect(await (await user.get('/orders')).json()).toEqual([]);
  });

  test('@api @regression a declined card answers 402, makes no order and keeps the cart and the stock', async ({ newShopper, ownBook }) => {
    const user = await newShopper({ verified: true });
    const book = await ownBook({ stockQuantity: 5 });
    await user.cart.add({ bookId: book.id, quantity: 2 });

    const r = await user.post('/orders', orderBody('4000000000000002'));

    expect(r.status()).toBe(402);
    expect((await r.json()).code).toBe('CARD_DECLINED');
    expect(await (await user.get('/orders')).json()).toEqual([]);
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 2 });
    expect((await readBook(user.ctx, cfg.API_URL, book.id)).stockQuantity).toBe(5);
  });

  test('@api @regression a paid order empties the cart, reduces the stock by the quantity and shows in the orders list', async ({ newShopper, ownBook }) => {
    const user = await newShopper({ verified: true });
    const book = await ownBook({ stockQuantity: 5, price: 12.34 });
    await user.cart.add({ bookId: book.id, quantity: 2 });

    const r = await user.post('/orders', orderBody('4242424242424242'));

    expect(r.status()).toBe(201);
    expect(await user.cart.items()).toEqual([]);
    expect((await readBook(user.ctx, cfg.API_URL, book.id)).stockQuantity).toBe(3);
    const orders = (await (await user.get('/orders')).json()) as { id: number }[];
    expect(orders).toHaveLength(1);
  });

  test('@api @regression an account whose email is not confirmed fills a cart but its order answers 403 EMAIL_NOT_VERIFIED and keeps the cart', async ({ newShopper, ownBook }) => {
    const user = await newShopper({ verified: false });
    const book = await ownBook({ stockQuantity: 5 });
    await user.cart.add({ bookId: book.id, quantity: 1 });

    const r = await user.post('/orders', orderBody('4242424242424242'));

    expect(r.status()).toBe(403);
    expect((await r.json()).code).toBe('EMAIL_NOT_VERIFIED');
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 1 });
  });
});

test.describe('Cart API / guest cart with several books joins an account cart with another book', () => {
  test('@api @regression merge at sign-in, guest holds books A and C, account holds book B: all three kept', async ({ newShopper, ownBook }) => {
    const books = { A: await ownBook({ stockQuantity: 5 }), B: await ownBook({ stockQuantity: 5 }), C: await ownBook({ stockQuantity: 5 }) };
    const person = await newShopper();
    await person.cart.add({ bookId: books.B.id, quantity: 2 });
    await person.signOut();
    await person.cart.add({ bookId: books.A.id, quantity: 1 });
    await person.cart.add({ bookId: books.C.id, quantity: 3 });

    await person.signIn();
    expect((await person.post('/cart/merge', {})).status()).toBe(200);

    expect(byBook(await person.cart.items())).toEqual({ [books.A.id]: 1, [books.B.id]: 2, [books.C.id]: 3 });
  });
});

test.describe('Cart API / adds made at the same moment (a double click, two tabs)', () => {
  test('@api @regression six simultaneous adds of one book by one signed-in person are all accepted and the cart holds 6', async ({ newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 15 });

    const answers = await Promise.all(Array.from({ length: 6 }, () => user.cart.add({ bookId: book.id, quantity: 1 })));

    expect(answers.map((a) => a.status())).toEqual([201, 201, 201, 201, 201, 201]);
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 6 });
  });

  test('@api @regression two simultaneous first adds of one book by one guest are both accepted and the cart holds 2', async ({ guest, ownBook }) => {
    const book = await ownBook({ stockQuantity: 15 });

    const answers = await Promise.all([guest.cart.add({ bookId: book.id, quantity: 1 }), guest.cart.add({ bookId: book.id, quantity: 1 })]);

    expect(answers.map((a) => a.status())).toEqual([201, 201]);
    expect(byBook(await guest.cart.items())).toEqual({ [book.id]: 2 });
  });
});
