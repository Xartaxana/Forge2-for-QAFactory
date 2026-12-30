// card: A27 -- walk W9 (row 3 entry 9), a book out of stock in both carts at sign-in (t-11103CWD).
import { walk, log, cut, need, env, user, admin, setStock, cartLines, Client } from '../../20261225-story-thin/repeats/lib.mjs';

// Book 3 is 1984; book 7 is the control, held by the guest cart only.
await walk('W9', async () => {
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  await owner.call('POST', '/api/cart', { body: { bookId: 3, quantity: 2 } });
  need(JSON.stringify(await cartLines(owner)) === '[[3,2]]', 'the account cart is not 1984 x2');
  const csrf = await owner.call('GET', '/api/auth/csrf', { quiet: true });
  await owner.call('POST', '/api/auth/signout', { form: { csrfToken: csrf.body.csrfToken, json: 'true' }, quiet: true });
  const me = await owner.call('GET', '/api/account/me', { quiet: true });
  need(me.status === 401, `sign-out did not end the session (me -> ${me.status})`);
  log('  user signed out');
  const guest = new Client();
  for (const [bookId, quantity] of [[3, 3], [7, 1]]) {
    const r = await guest.call('POST', '/api/cart', { body: { bookId, quantity } });
    need(r.status === 201, `the guest add of book ${bookId} answered ${r.status}`);
  }
  const boss = await admin();
  await setStock(boss, 3, 0);
  await setStock(boss, 7, 0);
  await guest.login(env.USER_EMAIL, env.USER_PASSWORD);
  const merged = await guest.call('POST', '/api/cart/merge');
  need(merged.status === 200, `the sign-in merge answered ${merged.status}`);
  const lines = await cartLines(guest);
  log(`  account cart after sign-in [book, quantity]: ${cut(lines)}`);
  need(!lines.some(([b]) => b === 7), 'the control failed: the guest-only book with stock 0 was not dropped');
  log('  control: book 7 (guest only, stock 0) was dropped');
  return [{ name: 'the account line of 1984 stays at 2', met: lines.some(([b, q]) => b === 3 && q === 2) }];
});
