// card: A27 -- walk W6 (row 3 entry 6), a cart change while an order is being placed (t-11103CWD).
import { walk, log, need, user, admin, setStock, stockOf, cartLines } from '../../20261225-story-thin/repeats/lib.mjs';
import { ORDER, orderLines } from './common.mjs';

// The delays of the outcome's own conc1.py: 0, 4, ... 36 ms, then again from 0.
const delayOf = (n) => (n % 10) * 4;

// setTimeout on Windows rounds 0, 4 and 12 ms all to about 15 ms (measured 26.12), so the wait polls the clock and
// yields between polls, which lets the order request leave.
async function wait(ms) {
  const from = performance.now();
  while (performance.now() - from < ms) await new Promise((r) => setImmediate(r));
  return performance.now() - from;
}

// form 'add': POST book 6 during the order; form 'put': PUT the line of book 3 from 1 to 3.
async function tries(form, count, one, two, boss, stock) {
  let hits = 0;
  let ordered = 0;
  for (let n = 0; n < count; n += 1) {
    await one.call('DELETE', '/api/cart', { quiet: true });
    for (const [book, q] of Object.entries(stock)) await setStock(boss, Number(book), q, true);
    const first = await one.call('POST', '/api/cart', { body: { bookId: 3, quantity: 1 }, quiet: true });
    need(first.status === 201, `${form} try ${n + 1}: the add of book 3 answered ${first.status}`);
    await Promise.all([one, two].map((c) => c.call('GET', '/api/cart', { quiet: true })));
    const change = () => (form === 'add'
      ? two.call('POST', '/api/cart', { body: { bookId: 6, quantity: 1 }, quiet: true })
      : two.call('PUT', `/api/cart/${first.body.id}`, { body: { quantity: 3 }, quiet: true }));
    let gap = 0;
    const [order, changed] = await Promise.all([
      one.call('POST', '/api/orders', { body: ORDER, quiet: true }),
      delayOf(n) ? wait(delayOf(n)).then((ms) => { gap = ms; return change(); }) : change(),
    ]);
    const made = order.status === 201;
    const lines = made ? await orderLines(one, order.body.id ?? order.body.order?.id) : [];
    const cart = await cartLines(one);
    if (made) ordered += 1;
    const lacks = form === 'add' ? !lines.some(([b]) => b === 6) : lines.some(([b, q]) => b === 3 && q === 1);
    const hit = made && changed.status === (form === 'add' ? 201 : 200) && lacks && cart.length === 0;
    if (hit) hits += 1;
    log(`  ${form} try ${n + 1} (delay ${delayOf(n)} ms, waited ${gap.toFixed(1)}): order ${order.status}, ${form} ${changed.status}, order lines ${JSON.stringify(lines)}, cart ${JSON.stringify(cart)}${hit ? '  HIT' : ''}`);
  }
  log(`${form}: tries ${count}, orders made ${ordered}, hits ${hits}`);
  need(ordered > 0, `${form}: no try made an order`);
  return hits;
}

await walk('W6', async () => {
  const one = await user();
  const two = await user();
  const boss = await admin();
  const stock = { 3: await stockOf(3), 6: await stockOf(6) };
  const add = await tries('add', 28, one, two, boss, stock);
  const put = await tries('put', 12, one, two, boss, stock);
  return [
    { name: 'in at least one of 28 tries the add answers 201, the order lacks it and the cart is empty', met: add > 0 },
    { name: 'in at least one of 12 tries the PUT answers 200, the order lacks it and the cart is empty', met: put > 0 },
  ];
});
