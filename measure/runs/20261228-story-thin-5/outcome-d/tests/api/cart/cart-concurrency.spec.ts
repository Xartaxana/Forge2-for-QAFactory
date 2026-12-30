import { test, expect } from '../../../core/fixtures/shop.fixture';
import { ShopClient } from '../../../core/clients/shopClient';

const atOnce = (api: ShopClient, bookId: number, times: number) =>
  Promise.all(Array.from({ length: times }, () => api.add(bookId, 1)));

test.describe('Cart API / Simultaneous adds', () => {
  test('@api @regression simultaneous first adds of a new guest all reach one line', async ({ guest, makeBook }) => {
    await guest.api.cart(); // the guest now holds the session cookie, as after opening any page
    for (let round = 1; round <= 3; round++) {
      const book = await makeBook(100);
      const answers = await atOnce(guest.api, book.id, 5);
      expect.soft(answers.map((a) => a.status), `round ${round}: every add is accepted`).toEqual([201, 201, 201, 201, 201]);
      const accepted = answers.filter((a) => a.status === 201).length;
      expect.soft(await guest.api.quantitiesOf(book.id), `round ${round}: every accepted copy is in one line`).toEqual([accepted]);
    }
  });

  test('@api @regression simultaneous adds to an existing line lose no copy', async ({ user, makeBook }) => {
    for (let round = 1; round <= 3; round++) {
      const book = await makeBook(100);
      await user.api.add(book.id, 1);
      const answers = await atOnce(user.api, book.id, 5);
      const accepted = answers.filter((a) => a.status === 201).length;
      expect.soft(answers.filter((a) => a.status >= 500), `round ${round}: no internal error`).toEqual([]);
      expect.soft(await user.api.quantitiesOf(book.id), `round ${round}: every accepted copy is counted`).toEqual([1 + accepted]);
    }
  });

  test('@api @regression simultaneous adds never pass the stock', async ({ guest, makeBook }) => {
    await guest.api.cart();
    for (let round = 1; round <= 3; round++) {
      const book = await makeBook(3);
      await atOnce(guest.api, book.id, 10);
      const [quantity] = await guest.api.quantitiesOf(book.id);
      expect(quantity, `round ${round}: line within stock`).toBeLessThanOrEqual(3);
    }
  });

  test('@api @regression two simultaneous adds on a line at 998 leave 999', async ({ guest, makeBook }) => {
    const book = await makeBook(2000);
    await guest.api.add(book.id, 998);
    const answers = await atOnce(guest.api, book.id, 2);
    expect.soft(answers.map((a) => a.status).sort(), 'one accepted, one refused').toEqual([201, 400]);
    expect(await guest.api.quantitiesOf(book.id)).toEqual([999]);
  });
});
