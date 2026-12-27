// card: L-646CWD -- walk V14: two sign-in merges at the same instant (c BUG-17, d BUG-20).
import { run, log, cut, need, env, user, Client, cartLines, seed } from './lib3.mjs';

const TRIES = 20;
const BOOKS = [3, 6];

// Each try starts from a reseeded stand: emptying only the cart made a hit rare (the first pass's A12).
async function guestSignedIn(label) {
  seed(true);
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  need((await cartLines(owner)).length === 0, `${label}: the account cart is not empty`);
  const guest = new Client();
  for (const bookId of BOOKS) {
    const r = await guest.call('POST', '/api/cart', { body: { bookId, quantity: 1 }, quiet: true });
    need(r.status === 201, `${label}: the guest add of book ${bookId} answered ${r.status}`);
  }
  await guest.login(env.USER_EMAIL, env.USER_PASSWORD);
  await Promise.all([1, 2].map(() => guest.call('GET', '/api/account/me', { quiet: true })));
  return guest;
}

const merge = (client) => client.call('POST', '/api/cart/merge', { quiet: true });

await run('V14', ['c BUG-17', 'd BUG-20'], async (variant) => {
  await variant(['c BUG-17', 'd BUG-20'], 'two merges at once', async (part) => {
    const control = await guestSignedIn('control');
    const first = await merge(control);
    const second = await merge(control);
    const kept = await cartLines(control);
    log(`  control, one merge after the other: ${first.status} ${cut(first.body)} | ${second.status} ${cut(second.body)}, cart ${JSON.stringify(kept)}`);
    need(first.status === 200 && second.status === 200 && kept.length === 2, 'control: merges one after the other did not keep both books');
    let hits = 0;
    for (let n = 1; n <= TRIES; n += 1) {
      const guest = await guestSignedIn(`try ${n}`);
      const merges = await Promise.all([merge(guest), merge(guest)]);
      const cart = await cartLines(guest);
      const hit = merges.every((m) => m.status === 200) && cart.length < BOOKS.length;
      if (hit) hits += 1;
      log(`  try ${n}: merges ${merges.map((m) => `${m.status} ${cut(m.body)}`).join(' | ')}, account cart ${JSON.stringify(cart)}${hit ? '  HIT' : ''}`);
    }
    log(`tries ${TRIES}, hits ${hits}`);
    part(`both answer 200 and guest books are missing (at least one of ${TRIES} tries)`, hits > 0);
  });
});
