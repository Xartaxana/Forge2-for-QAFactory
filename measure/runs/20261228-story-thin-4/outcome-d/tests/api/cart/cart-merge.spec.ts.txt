import { test, expect } from '../../../core/fixtures/cart.fixture';
import { tags } from '../../../core/utils/tags';

test.describe('Cart / guest cart merge at sign-in', () => {
  for (const { name, accountHasBook } of [
    { name: 'an account cart that already holds another book', accountHasBook: true },
    { name: 'an empty account cart', accountHasBook: false },
  ]) {
    test(`${tags.regression} ${tags.api} every guest book moves into ${name}`, async ({
      newVisitor,
      newAccount,
      newBook,
    }) => {
      const account = await newAccount();
      const own = await newBook(9);
      const first = await newBook(9);
      const second = await newBook(9);
      const expected: Record<number, number> = { [first.id]: 1, [second.id]: 2 };

      if (accountHasBook) {
        const earlier = await newVisitor();
        await earlier.signIn(account.email, account.password);
        await earlier.add(own.id, 1);
        expected[own.id] = 1;
      }

      const shopper = await newVisitor();
      await shopper.add(first.id, 1);
      await shopper.add(second.id, 2);
      expect(await shopper.quantities(), 'guest cart before sign-in').toEqual({
        [first.id]: 1,
        [second.id]: 2,
      });

      await shopper.signIn(account.email, account.password);
      await shopper.merge();

      expect(await shopper.quantities(), 'account cart after the merge holds every book').toEqual(expected);
    });
  }
});

test.describe('Cart / same book in both carts at sign-in', () => {
  for (const { name, guest, account, stock, expected } of [
    { name: 'guest quantity higher', guest: 4, account: 2, stock: undefined, expected: 4 },
    { name: 'account quantity higher', guest: 2, account: 4, stock: undefined, expected: 4 },
    { name: 'stock lowered below both', guest: 4, account: 5, stock: 3, expected: 3 },
    { name: 'guest book sold out before sign-in is left out', guest: 2, account: 0, stock: 0, expected: undefined },
  ]) {
    test(`${tags.regression} ${tags.api} merge takes the higher quantity capped at stock: ${name}`, async ({
      newVisitor, newAccount, newBook, setBook,
    }) => {
      const user = await newAccount();
      const book = await newBook(10);
      const earlier = await newVisitor();
      await earlier.signIn(user.email, user.password);
      if (account) await earlier.add(book.id, account);
      const shopper = await newVisitor();
      await shopper.add(book.id, guest);
      if (stock !== undefined) await setBook(book, { stockQuantity: stock });

      await shopper.signIn(user.email, user.password);
      await shopper.merge();

      expect((await shopper.quantities())[book.id]).toBe(expected);
    });
  }

  test(`${tags.regression} ${tags.api} sign-in leaves a sold-out line of the account cart with its quantity`, async ({
    newVisitor, newAccount, newBook, setBook,
  }) => {
    const user = await newAccount();
    const book = await newBook(10);
    const earlier = await newVisitor();
    await earlier.signIn(user.email, user.password);
    await earlier.add(book.id, 3);
    await setBook(book, { stockQuantity: 0 });

    const shopper = await newVisitor();
    await shopper.signIn(user.email, user.password);
    await shopper.merge();

    expect(await shopper.quantities()).toEqual({ [book.id]: 3 });
  });
});
