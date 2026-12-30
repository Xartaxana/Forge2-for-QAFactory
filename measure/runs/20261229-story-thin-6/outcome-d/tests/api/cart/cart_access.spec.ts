import { test, expect } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';

test.describe('API: cart ownership', () => {
  for (const [ownerRole, otherRole] of [['user', 'user'], ['user', 'guest'], ['guest', 'guest']]) {
    test(`@regression @api a cart is visible and changeable only by its owner (${ownerRole} seen by ${otherRole})`, async ({ shop }) => {
      const caller = async (role: string) => (role === 'guest' ? ShopApi.guest() : ShopApi.signedIn(await shop.account()));
      const [owner, other] = [await caller(ownerRole), await caller(otherRole)];
      const [a, b] = [await shop.book(), await shop.book()];
      const line = await owner.addOk(a);
      const own = await other.addOk(b);

      expect.soft(await other.quantities(), 'sees only own lines').toEqual([[b.id, 1]]);
      expect.soft((await other.setQuantity(line.id, 5)).status(), 'PUT on a foreign line').toBe(404);
      expect.soft((await other.removeLine(line.id)).status(), 'DELETE of a foreign line').toBe(404);
      expect.soft(await owner.quantities(), 'foreign line unchanged').toEqual([[a.id, 1]]);
      expect.soft((await other.setQuantity(own.id, 2)).status(), 'control: PUT on own line').toBe(200);
      await expect.soft(await other.clear()).toBeOK();
      expect.soft(await other.quantities(), 'own cart emptied').toEqual([]);
      expect.soft(await owner.quantities(), 'other carts untouched').toEqual([[a.id, 1]]);
    });
  }

  test('@regression @api a deactivated session cannot change the account cart', async ({ shop }) => {
    const account = await shop.account();
    const api = await ShopApi.signedIn(account);
    const [a, b] = [await shop.book(), await shop.book()];
    const line = await api.addOk(a, 2);
    await shop.deactivate(account);
    await api.add(b.id, 1);
    await api.setQuantity(line.id, 5);
    await api.removeLine(line.id);
    await api.clear();
    await shop.setActive(account, true);
    expect((await (await ShopApi.signedIn(account)).quantities()), 'account cart as before').toEqual([[a.id, 2]]);
  });

  test('@regression @api a deactivated session add is refused', async ({ shop }) => {
    const account = await shop.account();
    const api = await ShopApi.signedIn(account);
    const book = await shop.book();
    await shop.deactivate(account);
    const answer = await api.add(book.id, 1);
    expect.soft(answer.ok(), `no success answer, got ${answer.status()}`).toBe(false);
    expect(await api.quantities(), 'no line in a guest cart').toEqual([]);
  });
});
