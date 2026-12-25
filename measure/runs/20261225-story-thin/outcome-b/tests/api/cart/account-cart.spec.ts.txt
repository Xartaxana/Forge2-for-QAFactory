import { test, expect, payment } from '../../../core/fixtures/shop.fixture';
import { cfg } from '../../../core/config';

const cents = (dollars: number) => Math.round(dollars * 100);

// A signed-in account works with its cart: quantity edits, removal, totals, price changes, deleted books and roles.
// Every test has its own books and its own account (core/fixtures/shop.fixture.ts), so nothing is shared.
test.describe('API: account cart - edit, totals, price, deleted book', () => {
  // CHK-12 quantity edit: PUT /api/cart/{id} (docs/openapi.json: "must not exceed stock"; the task text says PATCH, the product has PUT)
  for (const c of [
    { id: 'stock (5)', quantity: 5, status: 200, code: undefined, kept: 5 },
    { id: 'stock+1 (6)', quantity: 6, status: 400, code: 'INSUFFICIENT_STOCK', kept: 1 },
    { id: '0', quantity: 0, status: 400, code: 'VALIDATION_ERROR', kept: 1 },
  ]) {
    test(`@api @cart @regression CHK-12 line quantity edited to ${c.id}`, async ({ shop }) => {
      const book = await shop.makeBook(10, 5);
      const user = await shop.newUser();
      await user.cart.add({ bookId: book.id, quantity: 1 });
      const [line] = await user.cart.lines();

      const r = await user.cart.setQuantity(line.id, c.quantity);
      expect(r.status(), `CHK-12.1 the edit to ${c.id} gives ${c.status}`).toBe(c.status);
      if (c.code) expect((await r.json()).code, `CHK-12.1 the refusal names ${c.code}`).toBe(c.code);
      expect(await user.cart.quantityOf(book.id), `CHK-12.1 the cart holds ${c.kept}`).toBe(c.kept);
      expect(cents(await user.cart.total()), 'CHK-12.1 the total follows the quantity held').toBe(cents(10) * c.kept);
      expect((await user.cart.lines()).length, 'CHK-12.1 no second or ghost line').toBe(1);
    });
  }

  test('@api @cart @regression CHK-12 a line is removed, a second removal finds nothing, and the cart total follows', async ({ shop }) => {
    const kept = await shop.makeBook(10, 5);
    const gone = await shop.makeBook(4.5, 5);
    const user = await shop.newUser();
    await user.cart.add({ bookId: kept.id, quantity: 1 });
    await user.cart.add({ bookId: gone.id, quantity: 2 });
    const goneLine = (await user.cart.lines()).find((l) => l.bookId === gone.id)!;

    expect((await user.cart.removeLine(goneLine.id)).status(), 'CHK-12.1 the line is removed (200)').toBe(200);
    expect((await user.cart.lines()).map((l) => l.bookId), 'CHK-12.1 only the other book is left').toEqual([kept.id]);
    expect(cents(await user.cart.total()), 'CHK-12.1 the total follows').toBe(cents(10));
    const again = await user.cart.removeLine(goneLine.id);
    expect(again.status(), 'CHK-12.1 removing it again gives 404').toBe(404);
    expect((await again.json()).code, 'CHK-12.1 CART_ITEM_NOT_FOUND').toBe('CART_ITEM_NOT_FOUND');
  });

  test('@api @cart @regression CHK-12 clearing the cart removes every line and the total is 0', async ({ shop }) => {
    const a = await shop.makeBook(10, 5);
    const b = await shop.makeBook(4.5, 5);
    const user = await shop.newUser();
    await user.cart.add({ bookId: a.id, quantity: 1 });
    await user.cart.add({ bookId: b.id, quantity: 2 });

    await user.cart.clear();
    expect(await user.cart.lines(), 'CHK-12.1 no line is left').toEqual([]);
    expect(await user.cart.total(), 'CHK-12.1 the total is 0').toBe(0);
  });

  // CHK-13 price consistency: book price, cart total in dollars with two decimals, sum of quantity x price
  test('@api @cart @regression CHK-13 cart total is the sum of quantity x book price, to the cent', async ({ shop }) => {
    const items = [
      { book: await shop.makeBook(19.99, 9), quantity: 3 },
      { book: await shop.makeBook(0.1, 9), quantity: 3 },
      { book: await shop.makeBook(7.25, 9), quantity: 2 },
    ];
    const user = await shop.newUser();
    for (const i of items) await user.cart.add({ bookId: i.book.id, quantity: i.quantity });

    const expected = items.reduce((sum, i) => sum + cents(i.book.price) * i.quantity, 0);
    for (const i of items) {
      expect((await (await shop.books()).get(i.book.id)).price, 'CHK-13.1 the book price is the one set, in dollars').toBe(i.book.price);
    }
    expect(cents(await user.cart.total()), `CHK-13.1 total is ${expected} cents`).toBe(expected);
    expect(String(await user.cart.total()), 'CHK-13.1 dollars with at most two decimals').toMatch(/^\d+(\.\d{1,2})?$/);
    const quote = await (await user.cart.quote()).json();
    expect(cents(quote.subtotal), 'CHK-13.1 the checkout quote subtotal is the same sum').toBe(expected);
  });

  // CHK-16 a book deleted by the admin while it lies in carts
  test('@api @cart @regression CHK-16 a deleted book leaves the guest and the account cart; the rest of the cart works', async ({ shop }) => {
    const doomed = await shop.makeBook(12, 5);
    const kept = await shop.makeBook(8, 5);
    const user = await shop.newUser();
    const guest = await shop.guest();
    for (const who of [user, guest]) {
      await who.cart.add({ bookId: doomed.id, quantity: 2 });
      await who.cart.add({ bookId: kept.id, quantity: 1 });
    }

    const del = await (await shop.books()).remove(doomed.id);
    expect(del.status(), 'CHK-16 base: the admin deletes the book (200)').toBe(200);
    for (const [name, who] of [['account', user], ['guest', guest]] as const) {
      expect((await who.cart.lines()).map((l) => l.bookId), `CHK-16.1 the ${name} cart has no line of the deleted book`).toEqual([kept.id]);
      expect(cents(await who.cart.total()), `CHK-16.1 the ${name} total counts the remaining book only`).toBe(cents(8));
    }
    const quote = await user.cart.quote();
    expect(quote.status(), 'CHK-16.1 the checkout quote still works').toBe(200);
    expect(cents((await quote.json()).subtotal), 'CHK-16.1 the quote counts the remaining book only').toBe(cents(8));
  });

  // CHK-26 price change by the admin on a book that already lies in a cart (person's answer r-xxxxxxxx/3: the cart follows the price)
  for (const c of [
    { id: 'raised', from: 10, to: 12.5 },
    { id: 'lowered', from: 10, to: 8.75 },
  ]) {
    test(`@api @cart @regression CHK-26 price ${c.id} by the admin: cart total and checkout quote show the new price`, async ({ shop }) => {
      const book = await shop.makeBook(c.from, 5);
      const user = await shop.newUser();
      await user.cart.add({ bookId: book.id, quantity: 2 });
      expect(cents(await user.cart.total()), 'CHK-26 base: the total is at the old price').toBe(cents(c.from) * 2);

      const r = await (await shop.books()).update(book.id, { price: c.to });
      expect(r.status(), 'CHK-26 base: the admin changes the price (200)').toBe(200);
      expect((await (await shop.books()).get(book.id)).price, 'CHK-26.1 the book shows the new price').toBe(c.to);
      expect(cents(await user.cart.total()), 'CHK-26.1 the cart total shows the new price').toBe(cents(c.to) * 2);
      const quote = await (await user.cart.quote()).json();
      expect(cents(quote.subtotal), 'CHK-26.1 the checkout quote subtotal shows the new price').toBe(cents(c.to) * 2);
    });
  }
});

// CHK-27 roles: POST /api/cart per role and what each role may do with the cart afterwards
test.describe('API: cart by role', () => {
  test('@api @cart @regression CHK-27 an unverified account fills its cart and gets a quote, but cannot place an order', async ({ shop }) => {
    const book = await shop.makeBook(10, 5);
    const user = await shop.newUser();
    const me = await (await user.ctx.get(`${cfg.API_URL}/account/me`)).json();
    expect(me.emailVerified, 'CHK-27 base: the new account is not verified').toBe(false);

    expect((await user.cart.add({ bookId: book.id, quantity: 2 })).status(), 'CHK-27.2 the unverified account can fill the cart (201)').toBe(201);
    expect((await user.cart.quote()).status(), 'CHK-27.2 and get a checkout quote (200)').toBe(200);
    const order = await user.cart.placeOrder(payment(user.email));
    expect(order.status(), 'CHK-27.2 placing the order is refused (403)').toBe(403);
    expect((await order.json()).code, 'CHK-27.2 the refusal is EMAIL_NOT_VERIFIED').toBe('EMAIL_NOT_VERIFIED');
    expect(await user.cart.quantityOf(book.id), 'CHK-27.2 the cart is kept').toBe(2);
    expect((await (await shop.books()).get(book.id)).stockQuantity, 'CHK-27.2 stock is not reduced').toBe(5);
  });

  test('@api @cart @regression CHK-27 the admin adds to the cart and checks out like a regular user', async ({ shop }) => {
    const book = await shop.makeBook(10, 5);
    const admin = await shop.admin();
    await admin.cart.clear();
    try {
      expect((await admin.cart.add({ bookId: book.id, quantity: 2 })).status(), 'CHK-27.1 the admin adds (201)').toBe(201);
      expect(await admin.cart.quantityOf(book.id), 'CHK-27.1 the cart holds 2').toBe(2);
      const quote = await admin.cart.quote();
      expect(quote.status(), 'CHK-27.1 the admin gets a checkout quote (200)').toBe(200);
      expect(cents((await quote.json()).subtotal), 'CHK-27.1 the quote subtotal is 2 x price').toBe(cents(20));

      const order = await admin.cart.placeOrder(payment(admin.email));
      expect(order.status(), 'CHK-27.1 the admin places the order (201)').toBe(201);
      expect(await admin.cart.lines(), 'CHK-27.1 the cart is emptied after the paid order').toEqual([]);
      expect((await (await shop.books()).get(book.id)).stockQuantity, 'CHK-27.1 stock is reduced by 2').toBe(3);
    } finally {
      await admin.cart.clear();
    }
  });

  for (const role of ['guest', 'verified user', 'unverified user', 'admin'] as const) {
    test(`@api @cart @regression CHK-27 ${role}: POST /api/cart adds the book`, async ({ shop }) => {
      const book = await shop.makeBook(10, 5);
      const who =
        role === 'guest' ? await shop.guest()
        : role === 'verified user' ? await shop.seededUser()
        : role === 'unverified user' ? await shop.newUser()
        : await shop.admin();
      if (role === 'verified user' || role === 'admin') await who.cart.clear();
      try {
        const r = await who.cart.add({ bookId: book.id, quantity: 1 });
        expect(r.status(), `CHK-27.1 ${role} can add (201)`).toBe(201);
        expect(await who.cart.quantityOf(book.id), `CHK-27.1 ${role} cart holds the book`).toBe(1);
      } finally {
        if (role === 'verified user' || role === 'admin') await who.cart.clear();
      }
    });
  }
});
