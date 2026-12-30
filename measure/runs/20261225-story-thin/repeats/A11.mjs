// card: A27 -- walk A11 (outcome-a BUG-11), a book added while an order is being placed (t-11070CWD).
import { walk, log, need, env, user, admin, setStock, stockOf, cartLines } from './lib.mjs';

const TRIES = 24;
const ORDER = {
  customerName: 'Test User', customerEmail: env.USER_EMAIL, customerAddress: '1 Main St, Town', shippingMethod: 'STANDARD',
  card: { number: '4242424242424242', expMonth: 12, expYear: 2030, cvc: '123' },
};

async function orderLines(client, id) {
  const r = await client.call('GET', '/api/orders', { quiet: true });
  const list = Array.isArray(r.body) ? r.body : r.body.items ?? r.body.orders;
  const order = list?.find((o) => o.id === id);
  const lines = order && Object.values(order).find((v) => Array.isArray(v) && v.length && (v[0].bookId || v[0].book));
  need(lines, `the lines of order ${id} were not readable`);
  return lines.map((i) => [i.bookId ?? i.book.id, i.quantity]);
}

await walk('A11', async () => {
  const one = await user();
  const two = await user();
  const boss = await admin();
  const stock1 = await stockOf(1);
  const stock3 = await stockOf(3);
  let hits = 0;
  let ordered = 0;
  for (let n = 1; n <= TRIES; n += 1) {
    // clean cart and full stock: two copies of book 1 per try would empty its stock after five tries
    await one.call('DELETE', '/api/cart', { quiet: true });
    await setStock(boss, 1, stock1, true);
    await setStock(boss, 3, stock3, true);
    const first = await one.call('POST', '/api/cart', { body: { bookId: 1, quantity: 2 }, quiet: true });
    need(first.status === 201 && (await cartLines(one)).length === 1, `try ${n}: the cart is not 2 copies of book 1`);
    await Promise.all([one, two].map((c) => c.call('GET', '/api/cart', { quiet: true })));
    const [order, add] = await Promise.all([
      one.call('POST', '/api/orders', { body: ORDER, quiet: true }),
      two.call('POST', '/api/cart', { body: { bookId: 3, quantity: 3 }, quiet: true }),
    ]);
    const made = order.status === 201 || order.status === 200;
    const lines = made ? await orderLines(one, order.body.id ?? order.body.order?.id) : [];
    const cart = await cartLines(one);
    const after = await stockOf(3);
    if (made) ordered += 1;
    const lost = made && add.status === 201 && !lines.some(([b]) => b === 3) && !cart.some(([b]) => b === 3) && after === stock3;
    if (lost) hits += 1;
    log(`  try ${n}: order ${order.status}, add ${add.status}, order lines ${JSON.stringify(lines)}, cart ${JSON.stringify(cart)}, stock of book 3 ${stock3} -> ${after}${lost ? '  HIT' : ''}`);
  }
  log(`tries ${TRIES}, orders made ${ordered}, hits ${hits}`);
  need(ordered > 0, 'no try made an order');
  return [{ name: 'in at least one try the add answers 201 and book 3 is in neither the order nor the cart, stock unchanged', met: hits > 0 }];
});
