import { test, expect, Shopper } from '../../../core/fixtures/shop.fixture';

// Guest cart merge at sign-in: POST /api/cart/merge (docs/openapi.json, docs/AUTH.md):
// "Move the guest cart into the signed-in user cart. The higher quantity wins, capped at stock."
// Every test has its own books, its own account and its own guest, so nothing is shared with another test.
const lineOf = async (who: Shopper) =>
  Object.fromEntries((await who.cart.lines()).map((l) => [l.bookId, l.quantity]));

test.describe('API: guest cart merge at sign-in', () => {
  test('@api @cart @regression CHK-9 only the guest holds the book: it moves into the empty account cart', async ({ shop }) => {
    const book = await shop.makeBook(10.5, 5);
    const user = await shop.newUser();
    const guest = await shop.guest();
    expect((await guest.cart.add({ bookId: book.id, quantity: 2 })).status(), 'CHK-9 base: the guest adds 2').toBe(201);

    await shop.signIn(guest, user);
    const merge = await guest.cart.merge();
    expect(merge.status(), 'CHK-9 the merge call is accepted').toBe(200);
    expect(await lineOf(guest), 'CHK-9.1 the account cart holds the guest quantity').toEqual({ [book.id]: 2 });
    expect((await guest.cart.lines()).length, 'CHK-9.2 one line for the book').toBe(1);
    expect(await lineOf(await shop.signedInAs(user)), 'CHK-9.1 the same cart is seen from another device').toEqual({ [book.id]: 2 });
  });

  test('@api @cart @regression CHK-9 only the account holds the book and the guest cart is empty: nothing changes', async ({ shop }) => {
    const book = await shop.makeBook(10.5, 5);
    const user = await shop.newUser();
    await user.cart.add({ bookId: book.id, quantity: 2 });
    const guest = await shop.guest();

    await shop.signIn(guest, user);
    expect((await guest.cart.merge()).status(), 'CHK-9 the merge call is accepted').toBe(200);
    expect(await lineOf(guest), 'CHK-9.1 the account cart keeps its quantity').toEqual({ [book.id]: 2 });
    expect((await guest.cart.lines()).length, 'CHK-9.2 one line for the book').toBe(1);
  });

  for (const c of [
    { who: 'guest has more', guestQty: 4, userQty: 2, expected: 4 },
    { who: 'account has more', guestQty: 1, userQty: 3, expected: 3 },
    { who: 'both hold the same', guestQty: 2, userQty: 2, expected: 2 },
  ]) {
    test(`@api @cart @regression CHK-9 same book in both carts, ${c.who}: the higher quantity wins, one line, twice is the same`, async ({ shop }) => {
      const book = await shop.makeBook(10.5, 5);
      const user = await shop.newUser();
      await user.cart.add({ bookId: book.id, quantity: c.userQty });
      const guest = await shop.guest();
      await guest.cart.add({ bookId: book.id, quantity: c.guestQty });

      await shop.signIn(guest, user);
      expect((await guest.cart.merge()).status(), 'CHK-9 the merge call is accepted').toBe(200);
      expect(await lineOf(guest), `CHK-9.1 quantity is max(${c.guestQty}, ${c.userQty}) = ${c.expected}`).toEqual({ [book.id]: c.expected });
      expect((await guest.cart.lines()).length, 'CHK-9.2 one line for the book').toBe(1);

      expect((await guest.cart.merge()).status(), 'CHK-9.3 a second merge call is accepted').toBe(200);
      expect(await lineOf(guest), 'CHK-9.3 the second merge changes nothing').toEqual({ [book.id]: c.expected });
      expect((await guest.cart.lines()).length, 'CHK-9.3 still one line').toBe(1);
    });
  }

  test('@api @cart @regression CHK-9 stock is below both quantities: the merged quantity is capped at stock', async ({ shop }) => {
    const book = await shop.makeBook(10.5, 5);
    const user = await shop.newUser();
    await user.cart.add({ bookId: book.id, quantity: 3 });
    const guest = await shop.guest();
    await guest.cart.add({ bookId: book.id, quantity: 4 });
    const admin = await shop.books();
    expect((await admin.update(book.id, { stockQuantity: 2 })).status(), 'CHK-9 base: the admin lowers stock to 2').toBe(200);

    await shop.signIn(guest, user);
    expect((await guest.cart.merge()).status(), 'CHK-9 the merge call is accepted').toBe(200);
    expect(await lineOf(guest), 'CHK-9.1 quantity is min(max(4, 3), 2) = 2').toEqual({ [book.id]: 2 });
    expect((await guest.cart.lines()).length, 'CHK-9.2 one line for the book').toBe(1);
  });

  test('@api @cart @regression CHK-9 the guest holds a book the account cart does not have: it is moved, the account books stay', async ({ shop }) => {
    const mine = await shop.makeBook(10.5, 5);
    const theirs = await shop.makeBook(7.25, 5);
    const user = await shop.newUser();
    await user.cart.add({ bookId: mine.id, quantity: 1 });
    const guest = await shop.guest();
    await guest.cart.add({ bookId: theirs.id, quantity: 2 });

    await shop.signIn(guest, user);
    expect((await guest.cart.merge()).status(), 'CHK-9 the merge call is accepted').toBe(200);
    expect(await lineOf(guest), 'CHK-9.1 the account cart holds its own book and the moved guest book').toEqual({ [mine.id]: 1, [theirs.id]: 2 });
    expect((await guest.cart.lines()).length, 'CHK-9.2 one line per book').toBe(2);
  });
});
