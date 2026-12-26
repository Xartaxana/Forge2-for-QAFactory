// card: A27 -- walk W7 (row 3 entry 7), two sign-in merges at the same instant (t-11103CWD).
import { walk, log, cut, need, env, user, Client, cartLines, seed } from '../../20261225-story-thin/repeats/lib.mjs';

const TRIES = 40;

// Each try starts from a reseeded stand (the first pass measured that emptying only the cart makes a hit rare).
async function guestSignedIn(label) {
  seed(true);
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  need((await cartLines(owner)).length === 0, `${label}: the account cart is not empty`);
  const guest = new Client();
  for (const [bookId, quantity] of [[3, 2], [6, 1], [7, 1]]) {
    const r = await guest.call('POST', '/api/cart', { body: { bookId, quantity }, quiet: true });
    need(r.status === 201, `${label}: the guest add of book ${bookId} answered ${r.status}`);
  }
  await guest.login(env.USER_EMAIL, env.USER_PASSWORD);
  await Promise.all([1, 2].map(() => guest.call('GET', '/api/account/me', { quiet: true })));
  return guest;
}

const merge = (client) => client.call('POST', '/api/cart/merge', { quiet: true });

await walk('W7', async () => {
  const control = await guestSignedIn('control');
  const single = await merge(control);
  const moved = await cartLines(control);
  log(`  control, one merge: ${single.status} ${cut(single.body)}, account cart ${JSON.stringify(moved)}`);
  need(single.status === 200 && moved.length === 3, 'the control failed: one merge did not move all three lines');
  let hits = 0;
  for (let n = 1; n <= TRIES; n += 1) {
    const guest = await guestSignedIn(`try ${n}`);
    const merges = await Promise.all([merge(guest), merge(guest)]);
    const cart = await cartLines(guest);
    const hit = merges.every((m) => m.status === 200 && m.body.merged === 3) && cart.length < 3;
    if (hit) hits += 1;
    log(`  try ${n}: merges ${merges.map((m) => `${m.status} ${cut(m.body)}`).join(' | ')}, account cart ${JSON.stringify(cart)}${hit ? '  HIT' : ''}`);
  }
  log(`tries ${TRIES}, hits ${hits}`);
  return [{ name: 'in at least one try both answers say merged: 3 and the account holds fewer than the three lines', met: hits > 0 }];
});
