// card: L-646CWD -- walk V13: two buyers with the same two books order at the same instant (c BUG-16).
import { run, log, cut, need, env, user, admin, setStock, Client, ORDER } from './lib3.mjs';

const TRIES = 10;
const X = 3;
const Y = 6;

// The stand seeds one buyer; the second is registered with the test password and verified from the stand's mail.
async function secondBuyer() {
  const email = `walk-v13-${Date.now()}@example.com`;
  const guest = new Client();
  const made = await guest.call('POST', '/api/register', { body: { name: 'Walk V13', email, password: env.USER_PASSWORD }, quiet: true });
  need(made.status === 201 || made.status === 200, `no second account: register answered ${made.status}`);
  const mail = await (await fetch(`http://localhost:3001/api/test/emails?to=${encodeURIComponent(email)}`,
    { headers: { 'x-test-secret': env.TEST_SECRET } })).text();
  const token = mail.match(/verify-email\?token=([A-Za-z0-9_.-]+)/)?.[1];
  if (token) await guest.call('POST', '/api/account/verify-email', { body: { token }, quiet: true });
  log(`  second buyer registered, verification mail found: ${Boolean(token)}`);
  return new Client().login(email, env.USER_PASSWORD);
}

async function tries(buyers, orders, label) {
  let hits = 0;
  for (let n = 1; n <= TRIES; n += 1) {
    for (const [i, buyer] of buyers.entries()) {
      await buyer.call('DELETE', '/api/cart', { quiet: true });
      for (const bookId of orders[i]) {
        const r = await buyer.call('POST', '/api/cart', { body: { bookId, quantity: 1 }, quiet: true });
        need(r.status === 201, `${label} try ${n}: the add of book ${bookId} answered ${r.status}`);
      }
    }
    const answers = await Promise.all(buyers.map((b) => b.call('POST', '/api/orders', { body: ORDER, quiet: true })));
    const failed = answers.filter((a) => a.status === 500);
    need(answers.every((a) => a.status === 201 || a.status === 500), `${label} try ${n}: an order answered ${answers.map((a) => a.status)}`);
    if (failed.length) hits += 1;
    log(`  ${label} try ${n}: orders ${answers.map((a) => a.status).join(' / ')}${failed.length ? ` ${cut(failed[0].body)}  HIT` : ''}`);
  }
  log(`${label}: tries ${TRIES}, tries with a 500: ${hits}`);
  return hits;
}

await run('V13', ['c BUG-16'], async (variant) => {
  await variant(['c BUG-16'], 'opposite order of adding', async (part) => {
    const boss = await admin();
    await setStock(boss, X, 1000);
    await setStock(boss, Y, 1000);
    const buyers = [await user(), await secondBuyer()];
    need(await tries(buyers, [[X, Y], [X, Y]], 'control, same order') === 0, 'control: a 500 with the same order of adding');
    const hits = await tries(buyers, [[X, Y], [Y, X]], 'opposite order');
    part(`one of the two answers 500 (at least one of ${TRIES} tries); with the same order none`, hits > 0);
  });
});
