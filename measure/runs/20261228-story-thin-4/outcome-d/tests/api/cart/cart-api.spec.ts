import { test, expect } from '../../../core/fixtures/cart.fixture';
import { tags } from '../../../core/utils/tags';
import { cfg } from '../../../core/config';

const t = `${tags.regression} ${tags.api}`;

test.describe('Cart / API', () => {
  test(`${t} adds stop exactly at the last copy`, async ({ newVisitor, newBook }) => {
    const book = await newBook(3);
    const shopper = await newVisitor();
    await shopper.add(book.id, 2);
    await shopper.add(book.id, 1);
    const over = await shopper.tryAdd({ bookId: book.id, quantity: 1 });
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect(await shopper.quantities()).toEqual({ [book.id]: 3 });
    const fresh = await newVisitor();
    expect((await fresh.tryAdd({ bookId: book.id, quantity: 4 })).status()).toBe(400);
    expect(await fresh.quantities()).toEqual({});
    await fresh.add(book.id, 3);
  });

  test(`${t} invalid add and update requests are refused and change nothing`, async ({ newVisitor, newBook }) => {
    const book = await newBook(5);
    const shopper = await newVisitor();
    await shopper.add(book.id, 1);
    const [line] = await shopper.lines();
    for (const quantity of [0, -1, 1000, 1.5, '2', 'abc', undefined]) {
      const added = await shopper.tryAdd({ bookId: book.id, quantity });
      expect.soft([added.status(), (await added.json()).code], `POST quantity ${quantity}`).toEqual([400, 'VALIDATION_ERROR']);
      expect.soft((await shopper.update(line.id, quantity)).status(), `PUT quantity ${quantity}`).toBe(400);
    }
    for (const [body, status, code] of [
      [{ quantity: 1 }, 400, 'VALIDATION_ERROR'],
      [{ bookId: 2147483000, quantity: 1 }, 404, 'BOOK_NOT_FOUND'],
      [Buffer.from('{bad'), 400, 'INVALID_JSON'],
    ] as const) {
      const response = await shopper.tryAdd(body);
      expect.soft([response.status(), (await response.json()).code]).toEqual([status, code]);
    }
    expect(await shopper.quantities()).toEqual({ [book.id]: 1 });
  });

  test(`${t} an id too large for the database is refused, not a server error`, async ({ newVisitor, newBook }) => {
    const book = await newBook(5);
    const shopper = await newVisitor();
    await shopper.add(book.id, 1);
    for (const id of [2147483648, 99999999999]) {
      const added = await shopper.tryAdd({ bookId: id, quantity: 1 });
      expect.soft([400, 404], `POST bookId ${id}`).toContain(added.status());
    }
    expect.soft([400, 404], 'PUT item id').toContain((await shopper.update(99999999999, 1)).status());
    expect.soft([400, 404], 'DELETE item id').toContain((await shopper.remove(99999999999)).status());
    expect(await shopper.quantities()).toEqual({ [book.id]: 1 });
  });

  test(`${t} a stranger cannot change or remove another cart line`, async ({ newVisitor, newAccount, newBook }) => {
    const book = await newBook(5);
    const owner = await newVisitor();
    await owner.add(book.id, 2);
    const [line] = await owner.lines();
    const account = await newAccount();
    const user = await newVisitor();
    await user.signIn(account.email, account.password);
    for (const stranger of [await newVisitor(), user]) {
      expect((await stranger.update(line.id, 1)).status()).toBe(404);
      expect((await stranger.remove(line.id)).status()).toBe(404);
    }
    expect(await owner.quantities()).toEqual({ [book.id]: 2 });
    expect((await owner.update(line.id, 1)).ok()).toBe(true);
    expect((await owner.remove(line.id)).ok()).toBe(true);
  });

  test(`${t} parallel adds to one line are each counted once`, async ({ newVisitor, newAccount, newBook }) => {
    for (let round = 1; round <= 5; round++) {
      const account = await newAccount();
      const shopper = await newVisitor();
      await shopper.signIn(account.email, account.password);
      const book = await newBook(5);
      await shopper.add(book.id, 3);
      const answers = await Promise.all(Array.from({ length: 6 }, () => shopper.tryAdd({ bookId: book.id, quantity: 1 })));
      const accepted = answers.filter((a) => a.ok()).length;
      expect.soft(answers.map((a) => a.status()).filter((s) => s >= 500), `round ${round}: server errors`).toEqual([]);
      const stored = await shopper.quantities();
      expect.soft(stored, `round ${round}: 3 + ${accepted} accepted adds, stock 5`).toEqual({ [book.id]: 3 + accepted });
      expect.soft(accepted, `round ${round}: only 2 more copies exist`).toBeLessThanOrEqual(2);
      expect.soft(stored[book.id], `round ${round}: never above stock`).toBeLessThanOrEqual(5);
      for (const refused of answers.filter((a) => !a.ok())) {
        expect.soft((await refused.json()).code, `round ${round}: why an add was refused`).toBe('INSUFFICIENT_STOCK');
      }
    }
  });

  test(`${t} a new account with an unconfirmed email can add`, async ({ newVisitor, newAccount, newBook }) => {
    const account = await newAccount();
    const shopper = await newVisitor();
    await shopper.signIn(account.email, account.password);
    const book = await newBook(5);
    await shopper.add(book.id, 1);
    expect(await shopper.quantities()).toEqual({ [book.id]: 1 });
  });

  test(`${t} a changed price is used by cart total and checkout quote`, async ({ newVisitor, newAccount, newBook, setBook }) => {
    const account = await newAccount();
    const shopper = await newVisitor();
    await shopper.signIn(account.email, account.password);
    const book = await newBook(5, 7);
    await shopper.add(book.id, 3);
    await setBook(book, { price: 0.1 });
    const total = await (await shopper.request.get(`${cfg.API_URL}/cart/total`)).json();
    expect(total, 'cart total').toBe(0.3);
    const quote = await (await shopper.request.post(`${cfg.API_URL}/checkout/quote`, { data: {} })).json();
    expect(quote).toMatchObject({ subtotal: 0.3 });
  });
});
