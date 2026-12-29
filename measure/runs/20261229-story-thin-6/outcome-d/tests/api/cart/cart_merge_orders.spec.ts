import { test, expect } from '../../../core/fixtures/shop.fixture';
import { Account, ShopApi, ShopData } from '../../../core/clients/shopApi';

async function accountWithCart(shop: ShopData) {
  const account = await shop.account();
  const user = await ShopApi.signedIn(account);
  const [a, b, c, e] = [await shop.book(), await shop.book(), await shop.book(), await shop.book()];
  await user.addOk(a, 1);
  await user.addOk(b, 3);
  await user.addOk(e, 1);
  return { account, a, b, c, e };
}

async function mergeAs(account: Account, guest: ShopApi) {
  await guest.signIn(account);
  await expect(await guest.merge()).toBeOK();
  return new Map(await guest.quantities());
}

test.describe('API: merge and order', () => {
  test('@regression @api merge keeps guest-only books beside an account cart', async ({ shop }) => {
    const { account, c } = await accountWithCart(shop);
    const guest = await ShopApi.guest();
    await guest.addOk(c, 2);
    expect((await mergeAs(account, guest)).get(c.id), 'guest-only book is in the account cart').toBe(2);
  });

  test('@regression @api merge of carts sharing books takes the higher quantity and keeps account books', async ({ shop }) => {
    const { account, a, b, e } = await accountWithCart(shop);
    const guest = await ShopApi.guest();
    await guest.addOk(b, 1);
    await guest.addOk(e, 4);
    const cart = await mergeAs(account, guest);
    expect.soft(cart.get(b.id), 'account quantity higher').toBe(3);
    expect.soft(cart.get(e.id), 'guest quantity higher').toBe(4);
    expect.soft(cart.get(a.id), 'account-only book stays').toBe(1);
    const again = await mergeAs(account, await ShopApi.guest());
    expect.soft([...again], 'empty guest cart changes nothing').toEqual([...cart]);
  });

  test('@regression @api failed payment keeps the cart and the stock', async ({ shop }) => {
    const account = await shop.account();
    const user = await ShopApi.signedIn(account);
    const book = await shop.book({ stockQuantity: 10 });
    await user.addOk(book, 2);
    for (const [name, card] of [['declined', '4000000000000002'], ['timeout', '4000000000000341']]) {
      expect.soft((await user.order(account.email, card)).status(), `${name} payment`).toBe(402);
      expect.soft(await user.quantities(), `${name}: cart kept`).toEqual([[book.id, 2]]);
      expect.soft((await user.book(book.id)).stockQuantity, `${name}: stock kept`).toBe(10);
    }
    expect(await user.orders(), 'no order').toEqual([]);
  });

  test('@regression @api an order takes exactly the cart and empties it', async ({ shop }) => {
    const account = await shop.account();
    const user = await ShopApi.signedIn(account);
    const a = await shop.book({ stockQuantity: 10, price: 19.99 });
    const b = await shop.book({ stockQuantity: 5, price: 0.1 });
    await user.addOk(a, 2);
    await user.addOk(b, 3);
    expect.soft((await (await user.quote()).json()).subtotal, 'quote prices the cart').toBe(40.28);
    const answer = await user.order(account.email);
    expect(answer.status(), await answer.text()).toBe(201);
    const [order] = await user.orders();
    expect.soft(order.orderItems.map((i) => [i.bookId, i.quantity, i.price]).sort(), 'order lines')
      .toEqual([[a.id, 2, 19.99], [b.id, 3, 0.1]].sort());
    expect.soft(await user.quantities(), 'cart empty').toEqual([]);
    expect.soft((await user.book(a.id)).stockQuantity, 'stock of A').toBe(8);
    expect.soft((await user.book(b.id)).stockQuantity, 'stock of B').toBe(2);
    const empty = await user.order(account.email);
    expect.soft((await empty.json()).code, 'empty cart is refused').toBe('ORDER_REJECTED');
    expect.soft((await user.orders()).length, 'no second order').toBe(1);
    await user.addOk(a, 1);
    expect(await user.quantities(), 'added anew as one line of 1').toEqual([[a.id, 1]]);
  });

  test('@regression @api two order requests at once make one order', async ({ shop }) => {
    const account = await shop.account();
    const user = await ShopApi.signedIn(account);
    const book = await shop.book({ stockQuantity: 10 });
    await user.addOk(book, 2);
    const answers = await Promise.all([user.order(account.email), user.order(account.email)]);
    expect.soft((await user.orders()).length, `one order (answers ${answers.map((r) => r.status())})`).toBe(1);
    expect((await user.book(book.id)).stockQuantity, 'stock lowered once').toBe(8);
  });
});
