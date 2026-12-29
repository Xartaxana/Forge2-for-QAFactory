import { test, expect } from '../../../core/fixtures/shop.fixture';
import { DECLINED_CARD } from '../../../core/clients/shopClient';

test.describe('Cart API / Checkout takes the cart', () => {
  test('@api @regression checkout refuses a short cart and says what is short', async ({ user, admin, makeBook }) => {
    const [first, second] = [await makeBook(10), await makeBook(10)];
    await user.api.add(first.id, 5);
    await user.api.add(second.id, 5);
    await admin.updateBook(first.id, { stockQuantity: 2 });
    await admin.updateBook(second.id, { stockQuantity: 0 });
    const ordersBefore = (await user.api.orders()).length;

    const answers = [await user.api.quote(), await user.api.order()];
    for (const answer of answers) expect([answer.status, answer.body.code]).toEqual([400, 'ORDER_REJECTED']);
    expect((await user.api.orders()).length, 'no order is made').toBe(ordersBefore);
    expect((await admin.book(first.id)).stockQuantity, 'no stock is taken').toBe(2);
    expect((await user.api.cart()).map((l) => l.quantity), 'the cart keeps its lines').toEqual([5, 5]);

    const message = answers[1].body.error ?? '';
    expect.soft(message, 'names the first short book').toContain(first.title);
    expect.soft(message, 'names the second short book').toContain(second.title);
    expect.soft(message.replace(first.title, '').replace(second.title, ''), 'says how many are left').toMatch(/\b2\b/);
  });

  test('@api @regression quote and order hold the cart; a declined card keeps it', async ({ user, makeBook }) => {
    const [first, second] = [await makeBook(10, 10.1), await makeBook(10, 0.2)];
    await user.api.add(first.id, 3);
    await user.api.add(second.id, 1);

    const quote = await user.api.quote();
    expect(quote.status).toBe(200);
    expect(quote.body.subtotal).toBe(30.5);

    expect((await user.api.order(DECLINED_CARD)).status).toBe(402);
    expect((await user.api.cart()).map((l) => l.quantity), 'cart after a failed payment').toEqual([3, 1]);

    expect((await user.api.order()).status).toBe(201);
    const [order] = await user.api.orders();
    expect(order.orderItems.map((i) => [i.bookId, i.quantity]).sort()).toEqual([[first.id, 3], [second.id, 1]].sort());
    expect(await user.api.cart(), 'cart after a successful order').toEqual([]);
  });

  test('@api @regression a book added while the order is in flight is not lost', async ({ user, makeBook }) => {
    const [first, second] = [await makeBook(10), await makeBook(10)];
    await user.api.add(first.id, 1);
    const [order, add] = await Promise.all([user.api.order(), user.api.add(second.id, 1)]);
    expect([order.status, add.status]).toEqual([201, 201]);
    const [made] = await user.api.orders();
    const ordered = made.orderItems.some((i) => i.bookId === second.id);
    expect(await user.api.quantitiesOf(second.id), 'in the order or still in the cart').toEqual(ordered ? [] : [1]);
  });

  test('@api @regression two orders sent at once from one cart make one order', async ({ user, makeBook }) => {
    const book = await makeBook(10);
    await user.api.add(book.id, 4);
    const before = (await user.api.orders()).length;
    const answers = await Promise.all([user.api.order(), user.api.order()]);
    expect.soft(answers.filter((a) => a.status === 201), 'one request is accepted').toHaveLength(1);
    expect((await user.api.orders()).length - before, 'orders made from one cart').toBe(1);
  });
});
