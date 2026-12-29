import { test, expect } from '../../../core/fixtures/shop.fixture';

test.describe('Cart API / Add and update', () => {
  for (const owner of ['guest', 'user'] as const) {
    test(`@api @regression add keeps the cart within stock (${owner})`, async ({ guest, user, admin, makeBook }) => {
      const { api } = owner === 'guest' ? guest : user;
      const book = await makeBook(5);

      let answer = await api.add(book.id, 6);
      expect([answer.status, answer.body.code]).toEqual([400, 'INSUFFICIENT_STOCK']);
      expect(await api.cart(), 'a refused add on an empty cart changes nothing').toEqual([]);

      expect((await api.add(book.id, 3)).status).toBe(201);
      answer = await api.add(book.id, 3);
      expect([answer.status, answer.body.code], 'sum above stock is refused').toEqual([400, 'INSUFFICIENT_STOCK']);
      expect(await api.quantitiesOf(book.id)).toEqual([3]);

      expect((await api.add(book.id, 2)).status, 'exactly the stock is accepted').toBe(201);
      expect(await api.quantitiesOf(book.id), 'one line, raised by the added quantity').toEqual([5]);

      const soldOut = await makeBook(0);
      answer = await api.add(soldOut.id, 1);
      expect([answer.status, answer.body.code]).toEqual([400, 'OUT_OF_STOCK']);

      const deleted = await makeBook(5);
      await admin.deleteBook(deleted.id);
      for (const id of [deleted.id, 999999]) {
        answer = await api.add(id, 1);
        expect([answer.status, answer.body.code]).toEqual([404, 'BOOK_NOT_FOUND']);
      }
      expect(await api.cart(), 'the refusals left the cart as it was').toHaveLength(1);
    });
  }

  const refused: [string, unknown][] = [['0', 0], ['-1', -1], ['1.5', 1.5], ['text', 'abc'], ['1000', 1000]];
  for (const [label, quantity] of refused) {
    test(`@api @regression add refuses quantity ${label}`, async ({ guest, makeBook }) => {
      const book = await makeBook(2000);
      const answer = await guest.api.add(book.id, quantity);
      expect([answer.status, answer.body.code]).toEqual([400, 'VALIDATION_ERROR']);
      expect(await guest.api.cart()).toEqual([]);
    });
  }

  test('@api @regression add refuses quantity null or missing', async ({ guest, makeBook }) => {
    const book = await makeBook(2000);
    for (const quantity of [null, undefined]) {
      const answer = await guest.api.add(book.id, quantity);
      expect.soft([answer.status, answer.body.code], `quantity ${quantity}`).toEqual([400, 'VALIDATION_ERROR']);
      expect.soft(await guest.api.cart(), `the cart after ${quantity}`).toEqual([]);
    }
  });

  for (const quantity of [1, 999]) {
    test(`@api @regression add accepts quantity ${quantity}`, async ({ guest, makeBook }) => {
      const book = await makeBook(2000);
      expect((await guest.api.add(book.id, quantity)).status).toBe(201);
      expect(await guest.api.quantitiesOf(book.id)).toEqual([quantity]);
    });
  }

  test('@api @regression a cart line never passes 999 copies', async ({ guest, makeBook }) => {
    const book = await makeBook(2000);
    await guest.api.add(book.id, 999);
    const answer = await guest.api.add(book.id, 1);
    expect.soft(answer.status, 'the add past 999 is refused').toBe(400);
    expect.soft(answer.body.error ?? '', 'the refusal says what is wrong').toMatch(/999|quantity|limit|maximum/i);
    expect(await guest.api.quantitiesOf(book.id), 'the line stays at 999').toEqual([999]);
  });

  test('@api @regression cart update refuses quantities outside 1 to 999', async ({ guest, makeBook }) => {
    const book = await makeBook(2000);
    await guest.api.add(book.id, 2);
    const [line] = await guest.api.cart();
    for (const quantity of [0, -1, 1.5, 1000]) {
      const answer = await guest.api.update(line.id, quantity);
      expect.soft(answer.status, `quantity ${quantity} is refused`).toBe(400);
      expect.soft(answer.body.error, `quantity ${quantity} has a message`).toBeTruthy();
      expect.soft(await guest.api.quantitiesOf(book.id), `the line after ${quantity}`).toEqual([2]);
    }
    expect((await guest.api.update(line.id, 999)).status).toBe(200);
    expect(await guest.api.quantitiesOf(book.id)).toEqual([999]);
  });
});
