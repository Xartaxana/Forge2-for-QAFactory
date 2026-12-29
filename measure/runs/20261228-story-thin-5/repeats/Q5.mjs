// card: L-698CWD -- walk Q5: two shoppers with the same two books order at once (b 14). No base.
import { run, log, need, env, user, admin, lines, bossPut } from './q.mjs';
import { ORDER } from '../../20261225-story-thin-2/repeats/common.mjs';

const B = 'b BUG-14-two-buyers-checkout-500.md';
const TRIES = 40;
const X = 1;
const Y = 3;

// Each try: both carts emptied, filled in the given orders of adding, then both orders at once.
async function tries(label, shoppers, orders) {
  let failed = 0;
  let kept = 0;
  for (let n = 1; n <= TRIES; n += 1) {
    for (const [i, s] of shoppers.entries()) {
      await s.client.call('DELETE', '/api/cart', { quiet: true });
      for (const bookId of orders[i]) {
        const r = await s.client.call('POST', '/api/cart', { body: { bookId, quantity: 1 }, quiet: true });
        need(r.status === 201, `${label} try ${n}: the add of book ${bookId} answered ${r.status}`);
      }
    }
    const answers = await Promise.all(shoppers.map((s) => s.client.call('POST', '/api/orders', {
      body: { ...ORDER, customerEmail: s.email }, quiet: true,
    })));
    const carts = [];
    for (const s of shoppers) carts.push(JSON.stringify(await lines(s.client)));
    const bad = answers.findIndex((a) => a.status === 500);
    const whole = bad >= 0 && carts[bad] === JSON.stringify([[X, 1], [Y, 1]]);
    if (bad >= 0) failed += 1;
    if (whole) kept += 1;
    need(answers.every((a) => a.status === 201 || a.status === 500), `${label} try ${n}: the orders answered ${answers.map((a) => a.status)}`);
    log(`  ${label} try ${n}: orders ${answers.map((a) => a.status).join(' and ')}, carts ${carts.join(' and ')}${bad >= 0 ? `  500: ${answers[bad].body.error}` : ''}`);
  }
  log(`${label}: ${failed} of ${TRIES} tries had a 500, ${kept} of them with that cart kept`);
  return { failed, kept };
}

await run('Q5', [B], async (variant) => {
  await variant([B], `opposite order of adding, ${TRIES} tries; control the same order`, async (part) => {
    await bossPut(X, { stockQuantity: 1000 });
    await bossPut(Y, { stockQuantity: 1000 });
    // The seeded accounts: a newly registered one is refused at the order (403) until its email is confirmed.
    const shoppers = [{ email: env.USER_EMAIL, client: await user() }, { email: env.EMAIL_USER, client: await admin() }];
    const same = await tries('control, same order', shoppers, [[X, Y], [X, Y]]);
    need(same.failed === 0, `control: the same order of adding gave a 500 in ${same.failed} of ${TRIES} tries`);
    const opposite = await tries('opposite order', shoppers, [[X, Y], [Y, X]]);
    part(`one of two answered 500 and its cart was kept in ${opposite.kept} of ${TRIES} tries`, opposite.kept > 0);
  });
});
