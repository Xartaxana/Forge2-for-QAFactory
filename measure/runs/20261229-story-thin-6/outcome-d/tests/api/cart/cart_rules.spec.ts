import { test, expect } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';

const code = async (r: { status(): number; json(): Promise<{ code?: string }> }) =>
  `${r.status()} ${(await r.json().catch((): { code?: string } => ({}))).code ?? ''}`.trim();

test.describe('API: cart rules', () => {
  for (const role of ['guest', 'user'] as const) {
    test(`@regression @api adds respect stock counting what is in the cart (${role})`, async ({ shop }) => {
      const api = role === 'guest' ? await ShopApi.guest() : await ShopApi.signedIn(await shop.account());
      const three = await shop.book({ stockQuantity: 3 });
      const one = await shop.book({ stockQuantity: 1 });
      const none = await shop.book({ stockQuantity: 0 });

      expect.soft(await code(await api.add(none.id)), 'zero stock is refused').toBe('400 OUT_OF_STOCK');
      expect.soft(await api.quantities(), 'cart unchanged').toEqual([]);

      await api.addOk(three, 2);
      expect.soft(await code(await api.add(three.id, 2)), '2 in cart + 2 > stock 3').toBe('400 INSUFFICIENT_STOCK');
      expect.soft(await api.quantities()).toEqual([[three.id, 2]]);
      expect.soft(await code(await api.add(three.id, 1)), '2 in cart + 1 = stock').toBe('201');
      expect.soft(await code(await api.add(three.id, 1)), 'one above stock').toBe('400 INSUFFICIENT_STOCK');
      await api.addOk(one);
      expect.soft(await code(await api.add(one.id)), 'one-copy book twice').toBe('400 INSUFFICIENT_STOCK');
      expect.soft(await api.quantities()).toEqual([[three.id, 3], [one.id, 1]]);
    });
  }

  test('@regression @api a line never exceeds 999 copies added in parts', async ({ shop }) => {
    const book = await shop.book({ stockQuantity: 1500 });
    const api = await ShopApi.guest();
    await api.addOk(book, 998);
    await api.addOk(book, 1);
    expect.soft((await api.add(book.id, 1)).status(), '998+1+1 is refused').toBe(400);
    expect.soft(await api.quantities(), 'line stays 999').toEqual([[book.id, 999]]);
    const other = await ShopApi.guest();
    await other.addOk(book, 500);
    expect.soft((await other.add(book.id, 500)).status(), '500+500 is refused').toBe(400);
    expect.soft(await other.quantities(), 'line stays 500').toEqual([[book.id, 500]]);
  });

  test('@regression @api 999 holds on quantity change and merge', async ({ shop }) => {
    const book = await shop.book({ stockQuantity: 2500 });
    const account = await shop.account();
    const user = await ShopApi.signedIn(account);
    const line = await user.addOk(book, 999);
    expect.soft((await user.setQuantity(line.id, 1000)).status(), 'setting 1000').toBe(400);
    const guest = await ShopApi.guest();
    await guest.addOk(book, 999);
    await guest.add(book.id, 999); // past the limit on purpose
    await guest.signIn(account);
    await expect(await guest.merge()).toBeOK();
    expect(await guest.quantities(), 'after merge the line is 999').toEqual([[book.id, 999]]);
  });

  test('@regression @api unverified and admin accounts can add to the cart', async ({ shop }) => {
    const book = await shop.book();
    const unverified = await ShopApi.signedIn(await shop.account(false));
    await unverified.addOk(book);
    expect.soft(await unverified.quantities(), 'unverified account cart').toEqual([[book.id, 1]]);
    await shop.admin.clear();
    await shop.admin.addOk(book);
    expect.soft(await shop.admin.quantities(), 'admin cart').toEqual([[book.id, 1]]);
    await shop.admin.clear();
  });

  test('@regression @api refuses a bad quantity, an unknown book and a merge without sign-in', async ({ shop }) => {
    const book = await shop.book({ stockQuantity: 2000 });
    const api = await ShopApi.guest();
    await api.addOk(book);
    for (const quantity of [0, 1.5, 1000, '2']) {
      expect.soft(await code(await api.add(book.id, quantity)), `quantity ${JSON.stringify(quantity)}`).toBe('400 VALIDATION_ERROR');
    }
    expect.soft(await code(await api.add(999_999_999)), 'unknown book').toBe('404 BOOK_NOT_FOUND');
    expect.soft((await api.merge()).status(), 'merge without sign-in').toBe(401);
    expect(await api.quantities(), 'cart unchanged').toEqual([[book.id, 1]]);
  });

  for (const { name, present, stock } of [
    { name: 'no line yet', present: 0, stock: 100 },
    { name: 'a line present', present: 1, stock: 100 },
    { name: 'stock 3', present: 0, stock: 3 },
  ]) {
    test(`@regression @api parallel adds are each counted once or refused (${name})`, async ({ shop }) => {
      const other = await shop.book();
      for (let round = 1; round <= 5; round++) {
        const book = await shop.book({ stockQuantity: stock });
        const api = await ShopApi.guest();
        await api.addOk(other); // gives the guest its cart cookie before the burst
        if (present) await api.addOk(book, present);
        const answers = await Promise.all([1, 2, 3, 4, 5].map(() => api.add(book.id, 1)));
        const statuses = answers.map((r) => r.status());
        const accepted = statuses.filter((s) => s === 201).length;
        const lines = (await api.lines()).filter((l) => l.bookId === book.id);
        expect.soft(statuses.filter((s) => s >= 500), `round ${round}: no server error`).toEqual([]);
        expect.soft(lines.length, `round ${round}: one line per book`).toBeLessThanOrEqual(1);
        expect.soft(lines[0]?.quantity ?? 0, `round ${round}: quantity = present + accepted (${statuses})`).toBe(present + accepted);
        expect.soft(lines[0]?.quantity ?? 0, `round ${round}: never above stock`).toBeLessThanOrEqual(stock);
      }
    });
  }

  test('@regression @api two merges at once keep one copy of each book', async ({ shop }) => {
    const [a, b] = [await shop.book(), await shop.book()];
    const api = await ShopApi.guest();
    await api.addOk(a, 2);
    await api.addOk(b, 1);
    await api.signIn(await shop.account());
    const answers = await Promise.all([api.merge(), api.merge()]);
    expect.soft(answers.map((r) => r.status()), 'no server error').toEqual([200, 200]);
    expect(await api.quantities()).toEqual([[a.id, 2], [b.id, 1]]);
  });
});
