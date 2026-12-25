// card: A27 -- walk A12 (outcome-a BUG-12), two sign-in merges at the same instant (t-11070CWD).
import { walk, log, cut, need, env, user, Client, cartLines, seed } from './lib.mjs';

// Each try starts from a reseeded stand, as the author's c3.py does. Measured 25.12 on the unseeded build: emptying
// only the cart hit 1 of 40 and 1 of 200, a reseed per try 39 of 40 -- without it a "no" could be chance.
const TRIES = 40;

await walk('A12', async () => {
  let hits = 0;
  for (let n = 1; n <= TRIES; n += 1) {
    seed(true);
    const owner = await user();
    await owner.call('DELETE', '/api/cart', { quiet: true });
    need((await cartLines(owner)).length === 0, `try ${n}: the account cart is not empty`);
    const guest = new Client();
    for (const [bookId, quantity] of [[1, 2], [3, 1]]) {
      const r = await guest.call('POST', '/api/cart', { body: { bookId, quantity }, quiet: true });
      need(r.status === 201, `try ${n}: the guest add of book ${bookId} answered ${r.status}`);
    }
    await guest.login(env.USER_EMAIL, env.USER_PASSWORD);
    await Promise.all([1, 2].map(() => guest.call('GET', '/api/account/me', { quiet: true })));
    const merges = await Promise.all([1, 2].map(() => guest.call('POST', '/api/cart/merge', { quiet: true })));
    const cart = await cartLines(guest);
    const hit = merges.every((m) => m.status === 200 && m.body.merged === 2) && cart.length === 0;
    if (hit) hits += 1;
    log(`  try ${n}: merges ${merges.map((m) => `${m.status} ${cut(m.body)}`).join(' | ')}, cart ${JSON.stringify(cart)}${hit ? '  HIT' : ''}`);
  }
  log(`tries ${TRIES}, hits ${hits}`);
  return [{ name: 'in at least one try both answers say merged: 2 and the account cart is empty', met: hits > 0 }];
});
