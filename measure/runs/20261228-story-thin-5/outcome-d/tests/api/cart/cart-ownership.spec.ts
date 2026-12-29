import { test, expect } from '../../../core/fixtures/shop.fixture';

test.describe('Cart API / Owners', () => {
  test('@api @regression each owner sees and changes only their own cart', async ({ newShopper, user, admin, makeBook }) => {
    const first = await newShopper();
    const second = await newShopper();
    const book = await makeBook(10);
    expect((await first.api.add(book.id, 1)).status, 'a guest adds without signing in').toBe(201);
    await second.api.add(book.id, 2);
    await user.api.add(book.id, 3);
    expect(await first.api.quantitiesOf(book.id)).toEqual([1]);
    await first.page.goto('/');
    await first.page.reload();
    expect(await first.api.quantitiesOf(book.id), 'the guest cart survives navigation and reload').toEqual([1]);
    expect(await second.api.cart()).toHaveLength(1);
    expect(await user.api.quantitiesOf(book.id)).toEqual([3]);

    const [firstLine] = await first.api.cart();
    const [userLine] = await user.api.cart();
    const attempts = [
      ['guest on guest', second.api, firstLine.id],
      ['guest on user', second.api, userLine.id],
      ['user on guest', user.api, firstLine.id],
      ['admin on user', admin, userLine.id],
    ] as const;
    for (const [label, api, id] of attempts) {
      for (const answer of [await api.update(id, 9), await api.remove(id)]) {
        expect.soft([answer.status, answer.body.code], label).toEqual([404, 'CART_ITEM_NOT_FOUND']);
      }
    }
    expect(await first.api.quantitiesOf(book.id)).toEqual([1]);
    expect(await user.api.quantitiesOf(book.id)).toEqual([3]);
    expect((await user.api.update(userLine.id, 4)).status, 'control: the owner can change the line').toBe(200);

    await second.api.clearCart();
    expect(await second.api.cart()).toEqual([]);
    expect(await first.api.quantitiesOf(book.id), 'emptying one cart leaves the others').toEqual([1]);
    expect(await user.api.quantitiesOf(book.id)).toEqual([4]);
  });
});
