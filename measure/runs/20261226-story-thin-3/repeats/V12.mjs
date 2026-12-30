// card: L-646CWD -- walk V12: an order and an add of another book sent together (c BUG-15, d BUG-22).
import { run, log, need, user, admin, setStock, cartLines, ORDER } from './lib3.mjs';

// setTimeout on Windows rounds short delays to about 15 ms (the second pass's W6), so the wait polls the clock.
async function wait(ms) {
  const from = performance.now();
  while (performance.now() - from < ms) await new Promise((r) => setImmediate(r));
}

async function bookIdsIn(client, order) {
  const r = await client.call('GET', `/api/orders/${order}`, { quiet: true });
  const lines = r.body.items ?? r.body.orderItems;
  need(Array.isArray(lines), `the lines of order ${order} were not readable (${r.status})`);
  return lines.map((i) => i.bookId ?? i.book.id);
}

// Each round: the cart holds `books`, the order is sent, and `delay` ms later the add of `extra`.
async function rounds(books, extra, delays) {
  const one = await user();
  const two = await user();
  const boss = await admin();
  for (const id of [...books, extra]) await setStock(boss, id, 500, true);
  let hits = 0;
  let ordered = 0;
  for (const [n, delay] of delays.entries()) {
    await one.call('DELETE', '/api/cart', { quiet: true });
    for (const bookId of books) {
      const r = await one.call('POST', '/api/cart', { body: { bookId, quantity: 1 }, quiet: true });
      need(r.status === 201, `round ${n + 1}: the add of book ${bookId} answered ${r.status}`);
    }
    await Promise.all([one, two].map((c) => c.call('GET', '/api/cart', { quiet: true })));
    const add = () => two.call('POST', '/api/cart', { body: { bookId: extra, quantity: 1 }, quiet: true });
    const [order, addition] = await Promise.all([
      one.call('POST', '/api/orders', { body: ORDER, quiet: true }),
      delay ? wait(delay).then(add) : add(),
    ]);
    const made = order.status === 201;
    const inOrder = made && (await bookIdsIn(one, order.body.id ?? order.body.order?.id)).includes(extra);
    const cart = await cartLines(one);
    const inCart = cart.some(([b]) => b === extra);
    if (made) ordered += 1;
    const hit = made && addition.status === 201 && !inOrder && !inCart;
    if (hit) hits += 1;
    log(`  round ${n + 1} (delay ${delay} ms): order ${order.status}, add ${addition.status}, added book in order ${inOrder}, in cart ${inCart}, cart lines ${cart.length}${hit ? '  HIT' : ''}`);
  }
  log(`tries ${delays.length}, orders made ${ordered}, hits ${hits}`);
  need(ordered > 0, 'no round made an order');
  return hits;
}

await run('V12', ['c BUG-15', 'd BUG-22'], async (variant) => {
  await variant(['c BUG-15'], 'cart of 30 lines, add 20 to 100 ms later', async (part) => {
    const thirty = [1, 2, 3, 4, 5, 6, 8, 9, 10, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34];
    const hits = await rounds(thirty, 35, [20, 40, 60, 80, 100]);
    part('the add answers 201 and the book is in neither the order nor the cart (at least one of 5 tries)', hits > 0);
  });
  await variant(['d BUG-22'], 'one book, 60 rounds', async (part) => {
    // The offsets of the outcome's own p1.cjs: 0, 3, ... 57 ms, then again from 0.
    const hits = await rounds([3], 6, Array.from({ length: 60 }, (_, i) => (i % 20) * 3));
    part('in some rounds the added book is in neither (at least one of 60)', hits > 0);
  });
});
