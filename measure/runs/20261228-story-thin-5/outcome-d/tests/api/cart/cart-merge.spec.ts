import { test, expect, env } from '../../../core/fixtures/shop.fixture';

// guest and account hold quantities of one shared book; "other" is a second book on one side.
test.describe('Cart API / Guest cart merge at sign-in', () => {
  const shared = [
    { name: 'guest higher', guestQty: 4, accountQty: 1, stock: 20, expected: 4 },
    { name: 'account higher', guestQty: 1, accountQty: 4, stock: 20, expected: 4 },
    { name: 'equal', guestQty: 2, accountQty: 2, stock: 20, expected: 2 },
    { name: 'stock below guest quantity', guestQty: 3, accountQty: 0, stock: 2, expected: 2 },
    { name: 'stock below account quantity', guestQty: 1, accountQty: 4, stock: 2, expected: 2 },
    { name: 'sold out', guestQty: 3, accountQty: 0, stock: 0, expected: 0 },
  ];
  for (const row of shared) {
    test(`@api @regression merge of one book: ${row.name}`, async ({ newShopper, user, admin, makeBook }) => {
      const book = await makeBook(20);
      if (row.accountQty) await user.api.add(book.id, row.accountQty);
      const guest = await newShopper();
      await guest.api.add(book.id, row.guestQty);
      await admin.updateBook(book.id, { stockQuantity: row.stock });
      await guest.api.signIn(env('USER_EMAIL'), env('USER_PASSWORD'));
      expect((await guest.api.merge()).status).toBe(200);
      expect(await user.api.quantitiesOf(book.id)).toEqual(row.expected ? [row.expected] : []);
    });
  }

  for (const accountHolds of ['nothing', 'another book']) {
    test(`@api @regression merge keeps every book when the account holds ${accountHolds}`, async ({ newShopper, user, makeBook }) => {
      const [guestBook, accountBook] = [await makeBook(20), await makeBook(20)];
      if (accountHolds === 'another book') await user.api.add(accountBook.id, 1);
      const guest = await newShopper();
      await guest.api.add(guestBook.id, 2);
      await guest.api.signIn(env('USER_EMAIL'), env('USER_PASSWORD'));
      await guest.api.merge();
      expect.soft(await user.api.quantitiesOf(guestBook.id), 'the guest book is in the account').toEqual([2]);
      expect.soft(await user.api.quantitiesOf(accountBook.id), "the account's own book stays").toEqual(accountHolds === 'nothing' ? [] : [1]);
    });
  }

  test('@api @regression repeating the merge changes nothing', async ({ newShopper, user, makeBook }) => {
    const book = await makeBook(20);
    const guest = await newShopper();
    await guest.api.add(book.id, 3);
    await guest.api.signIn(env('USER_EMAIL'), env('USER_PASSWORD'));
    for (const answers of [[await guest.api.merge()], [await guest.api.merge()]]) {
      expect(answers[0].status).toBe(200);
      expect(await user.api.quantitiesOf(book.id)).toEqual([3]);
    }
    await user.api.clearCart();
    const other = await newShopper();
    await other.api.add(book.id, 3);
    await other.api.signIn(env('USER_EMAIL'), env('USER_PASSWORD'));
    const twice = await Promise.all([other.api.merge(), other.api.merge()]);
    expect(twice.filter((a) => a.status >= 500), 'no server error').toEqual([]);
    expect(await user.api.quantitiesOf(book.id)).toEqual([3]);
  });
});
