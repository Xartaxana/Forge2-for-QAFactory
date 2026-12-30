import { test, expect, PlaywrightWorkerArgs } from '@playwright/test';
import { CartApi, MadeBook, guestCookieOf } from '../../../core/clients/cartApi';

// Requirement: AUTH.md "After sign-in the login page calls POST /api/cart/merge; the higher quantity
// wins when both carts hold the same book, capped at stock", and the person's answer 3: both books
// stay, the guest cart moves into the account, a guest book that vanishes at sign-in is a bug.

test.describe('API: guest cart merged into the account at sign-in (POST /api/cart/merge)', () => {
  let admin: CartApi;
  const made: number[] = [];

  async function makeBook(tag: string, stock: number, price = 9.5): Promise<MadeBook> {
    const book = await admin.createBook(tag, stock, price);
    made.push(book.id);
    return book;
  }

  // A guest who built a cart, then signs in as a fresh account and calls merge, as the login page does.
  async function signInWithGuestCart(playwright: PlaywrightWorkerArgs["playwright"], guestAdds: Array<[MadeBook, number]>, accountAdds: Array<[MadeBook, number]>) {
    const { api: accountOnly, email } = await CartApi.registerAccount(playwright, 'merge');
    for (const [book, qty] of accountAdds) expect((await accountOnly.add(book.id, qty)).status()).toBe(201);
    const guest = await CartApi.newShopper(playwright);
    for (const [book, qty] of guestAdds) expect((await guest.add(book.id, qty)).status()).toBe(201);
    return { guest, accountOnly, email };
  }

  async function mergeAsTheLoginPageDoes(guest: CartApi, email: string) {
    const guestCookie = await guestCookieOf(guest);
    await guest.signIn(email, 'Passw0rdQA1'); // same context: the guest cookie goes along, as in the browser
    const res = await guest.merge();
    expect(res.status()).toBe(200);
    return guestCookie;
  }

  test.beforeAll(async ({ playwright }) => {
    admin = await CartApi.newShopper(playwright);
    await admin.signInAsAdmin();
  });

  test.afterAll(async () => {
    for (const id of made) await admin.deleteBook(id);
    await admin.dispose();
  });

  test('@api @cart @merge account cart empty: the guest book moves into the account with its quantity', async ({ playwright }) => {
    const a = await makeBook('merge-a', 10);
    const { guest, email } = await signInWithGuestCart(playwright, [[a, 3]], []);
    await mergeAsTheLoginPageDoes(guest, email);
    const lines = await guest.lines();
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[a.id, 3]]);
  });

  test('@api @cart @merge account holds book B, guest holds book A: both books stay in the account', async ({ playwright }) => {
    const a = await makeBook('merge-a', 10);
    const b = await makeBook('merge-b', 10);
    const { guest, email } = await signInWithGuestCart(playwright, [[a, 2]], [[b, 1]]);
    await mergeAsTheLoginPageDoes(guest, email);
    const lines = await guest.lines();
    expect(lines.map((l) => [l.bookId, l.quantity]).sort()).toEqual([[a.id, 2], [b.id, 1]].sort());
  });

  test('@api @cart @merge same book, guest quantity higher: the higher quantity wins, one line', async ({ playwright }) => {
    const a = await makeBook('merge-same', 10);
    const { guest, email } = await signInWithGuestCart(playwright, [[a, 4]], [[a, 2]]);
    await mergeAsTheLoginPageDoes(guest, email);
    const lines = await guest.lines();
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[a.id, 4]]);
  });

  test('@api @cart @merge same book, guest quantity lower: the higher (account) quantity wins, one line', async ({ playwright }) => {
    const a = await makeBook('merge-same', 10);
    const { guest, email } = await signInWithGuestCart(playwright, [[a, 1]], [[a, 5]]);
    await mergeAsTheLoginPageDoes(guest, email);
    const lines = await guest.lines();
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[a.id, 5]]);
  });

  test('@api @cart @merge guest quantity above the stock (stock lowered after the add): the line is capped at stock', async ({ playwright }) => {
    const a = await makeBook('merge-cap', 10);
    const { guest, email } = await signInWithGuestCart(playwright, [[a, 6]], []);
    await admin.setBook(a.id, { stockQuantity: 3 });
    await mergeAsTheLoginPageDoes(guest, email);
    const lines = await guest.lines();
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[a.id, 3]]);
  });

  test('@api @cart @merge guest book that went out of stock is dropped, the other guest book stays', async ({ playwright }) => {
    const gone = await makeBook('merge-gone', 5);
    const kept = await makeBook('merge-kept', 5);
    const { guest, email } = await signInWithGuestCart(playwright, [[gone, 2], [kept, 1]], []);
    await admin.setBook(gone.id, { stockQuantity: 0 });
    await mergeAsTheLoginPageDoes(guest, email);
    const lines = await guest.lines();
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[kept.id, 1]]);
  });

  test('@api @cart @merge after the merge the old guest cookie holds an empty guest cart', async ({ playwright }) => {
    const a = await makeBook('merge-empty', 10);
    const { guest, email } = await signInWithGuestCart(playwright, [[a, 2]], []);
    const cookies = await mergeAsTheLoginPageDoes(guest, email);
    const ctx = await playwright.request.newContext({ storageState: { cookies, origins: [] } });
    const asGuest = new CartApi(ctx);
    expect(await asGuest.lines()).toEqual([]);
  });
});
