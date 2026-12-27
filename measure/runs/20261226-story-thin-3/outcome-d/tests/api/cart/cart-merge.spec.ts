import { test, expect, Store } from '../../../core/fixtures/store.fixture';
import { Book } from '../../../core/clients/storeClient';

/** A guest fills a cart and signs in; the account may already hold lines from another session. */
async function guestThenSignIn(store: Store, guestLines: Array<[Book, number]>, accountLines: Array<[Book, number]>) {
  const account = await store.newAccount;
  if (accountLines.length) {
    const earlier = await store.signedIn(account);
    for (const [book, quantity] of accountLines) await expect(await earlier.add(book.id, quantity)).toBeOK;
  }
  const client = await store.guest;
  for (const [book, quantity] of guestLines) await expect(await client.add(book.id, quantity)).toBeOK;
  await client.signIn(account.email, account.password);
  return client;
}

test.describe('API / Cart merge at sign-in',  => {
  test('@api @regression guest books arrive in an account cart that holds another book', async ({ store }) => {
    const [own, a, b] = [await store.newBook, await store.newBook, await store.newBook];
    const client = await guestThenSignIn(store, [[a, 2], [b, 1]], [[own, 1]]);
    await expect(await client.merge).toBeOK;
    expect(await client.quantities).toEqual({ [own.id]: 1, [a.id]: 2, [b.id]: 1 });
  });

  test('@api @regression guest books all arrive in an empty account cart', async ({ store }) => {
    const [a, b] = [await store.newBook, await store.newBook];
    const client = await guestThenSignIn(store, [[a, 2], [b, 1]], []);
    await expect(await client.merge).toBeOK;
    expect(await client.quantities).toEqual({ [a.id]: 2, [b.id]: 1 });
  });

  for (const [name, guest, account] of [['guest higher', 3, 1], ['account higher', 2, 5]] as const) {
    test(`@api @regression the same book in both carts keeps the higher quantity: ${name}`, async ({ store }) => {
      const book = await store.newBook;
      const client = await guestThenSignIn(store, [[book, guest]], [[book, account]]);
      await expect(await client.merge).toBeOK;
      expect(await client.quantities).toEqual({ [book.id]: Math.max(guest, account) });
    });
  }

  test('@api @regression the merged quantity is capped at the stock', async ({ store }) => {
    const book = await store.newBook(10);
    const client = await guestThenSignIn(store, [[book, 6]], [[book, 2]]);
    await store.changeBook(book.id, { stockQuantity: 4 });
    await expect(await client.merge).toBeOK;
    expect(await client.quantities).toEqual({ [book.id]: 4 });
  });

  test('@api @regression two merges at once keep every guest item once', async ({ store }) => {
    const [a, b] = [await store.newBook, await store.newBook];
    for (let round = 1; round <= 5; round++) {
      const client = await guestThenSignIn(store, [[a, 2], [b, 1]], []);
      const answers = await Promise.all([client.merge, client.merge]);
      expect(answers.filter((answer) => answer.ok).length, `round ${round}`).toBeGreaterThan(0);
      for (const answer of answers) expect(answer.status, `round ${round}`).toBeLessThan(500);
      expect(await client.quantities, `round ${round}`).toEqual({ [a.id]: 2, [b.id]: 1 });
    }
  });
});
