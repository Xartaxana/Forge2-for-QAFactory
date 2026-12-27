// card: L-646CWD -- walk V1: a sold-out book stays in the account cart after sign-in (a bug-02, b BUG-11, d BUG-10).
import { run, log, cut, need, env, user, admin, setStock, cartLines, Client } from './lib3.mjs';

const X = 3; // 1984, the book that sells out
const Y = 7; // Moby-Dick, "another book"

// Sign in, put X in the account cart, sign out; a guest adds; the admin sets X to 0; the guest signs in and merges.
async function variantOf(part, accountQuantity, guestBooks) {
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  await owner.call('POST', '/api/cart', { body: { bookId: X, quantity: accountQuantity } });
  need(JSON.stringify(await cartLines(owner)) === JSON.stringify([[X, accountQuantity]]), 'the account cart was not prepared');
  const csrf = await owner.call('GET', '/api/auth/csrf', { quiet: true });
  await owner.call('POST', '/api/auth/signout', { form: { csrfToken: csrf.body.csrfToken, json: 'true' }, quiet: true });
  need((await owner.call('GET', '/api/account/me', { quiet: true })).status === 401, 'sign-out did not end the session');
  const guest = new Client();
  for (const bookId of guestBooks) {
    const r = await guest.call('POST', '/api/cart', { body: { bookId, quantity: 1 } });
    need(r.status === 201, `the guest add of book ${bookId} answered ${r.status}`);
  }
  await setStock(await admin(), X, 0);
  await guest.login(env.USER_EMAIL, env.USER_PASSWORD);
  const merged = await guest.call('POST', '/api/cart/merge');
  need(merged.status === 200, `the sign-in merge answered ${merged.status}`);
  const lines = await cartLines(guest);
  log(`  account cart after sign-in [book, quantity]: ${cut(lines)}`);
  part(`the sold-out book is still in the cart with quantity ${accountQuantity}`,
    lines.some(([b, q]) => b === X && q === accountQuantity));
}

await run('V1', ['a bug-02', 'b BUG-11', 'd BUG-10'], async (variant) => {
  await variant(['a bug-02'], 'account 1, guest has the same book', (p) => variantOf(p, 1, [X]));
  await variant(['a bug-02', 'd BUG-10'], 'account 1, guest has another book only', (p) => variantOf(p, 1, [Y]));
  await variant(['b BUG-11'], 'account 2, guest has 1 of the same book', (p) => variantOf(p, 2, [X]));
  await variant(['b BUG-11'], 'account 2, guest has another book only', (p) => variantOf(p, 2, [Y]));
  await variant(['d BUG-10'], 'account 1, guest has the same and another book', (p) => variantOf(p, 1, [X, Y]));
});
