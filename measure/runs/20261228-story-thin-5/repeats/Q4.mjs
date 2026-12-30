// card: L-698CWD -- walk Q4: a book added while the order is being placed (b 13, d 05). Base: A11, W6.
import { run, log, need, user, stockOf, lines, bossPut } from './q.mjs';
import { ORDER } from '../../20261225-story-thin-2/repeats/common.mjs';

const B = 'b BUG-13-add-during-order-lost.md';
const D = 'd BUG-05-book-added-during-checkout-is-lost.md';
const TRIES = 40;
const A = 1; // in the cart
const LATE = 3; // added while the order is in flight

await run('Q4', [B, D], async (variant) => {
  await variant([B, D], `POST /api/orders and POST /api/cart of another book at once, ${TRIES} tries`, async (part) => {
    await bossPut(A, { stockQuantity: 1000 });
    await bossPut(LATE, { stockQuantity: 1000 });
    // Two sessions of one shopper, as a second tab or device.
    const one = await user();
    const two = await user();
    let hits = 0;
    let ordered = 0;
    for (let n = 1; n <= TRIES; n += 1) {
      await one.call('DELETE', '/api/cart', { quiet: true });
      const first = await one.call('POST', '/api/cart', { body: { bookId: A, quantity: 1 }, quiet: true });
      need(first.status === 201, `try ${n}: the add of book ${A} answered ${first.status}`);
      await Promise.all([one, two].map((c) => c.call('GET', '/api/cart', { quiet: true })));
      const stock = await stockOf(LATE);
      const [order, add] = await Promise.all([
        one.call('POST', '/api/orders', { body: ORDER, quiet: true }),
        two.call('POST', '/api/cart', { body: { bookId: LATE, quantity: 1 }, quiet: true }),
      ]);
      const made = order.status === 201;
      let books = [];
      if (made) {
        ordered += 1;
        const full = await one.call('GET', `/api/orders/${order.body.id ?? order.body.order?.id}`, { quiet: true });
        need(Array.isArray(full.body.orderItems), `try ${n}: the lines of the order were not readable (${full.status})`);
        books = full.body.orderItems.map((i) => [i.bookId, i.quantity]);
      }
      const cart = await lines(one);
      const hit = made && add.status === 201 && !books.some(([b]) => b === LATE) && !cart.some(([b]) => b === LATE);
      if (hit) hits += 1;
      log(`  try ${n}: order ${order.status}, add ${add.status}, order lines ${JSON.stringify(books)}, cart ${JSON.stringify(cart)}, stock of book ${LATE} ${stock} -> ${await stockOf(LATE)}${hit ? '  HIT' : ''}`);
    }
    log(`tries ${TRIES}, orders made ${ordered}, hits ${hits} of ${TRIES}`);
    need(ordered > 0, 'no try made an order');
    part(`in ${hits} of ${TRIES} tries the add answered 201 and the book is in neither the order nor the cart`, hits > 0);
  });
});
