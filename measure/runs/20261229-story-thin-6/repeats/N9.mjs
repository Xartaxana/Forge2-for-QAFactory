// card: L-698CWD -- walk N9: a cart line above 999 copies added in parts or merged (d 19). Base: Q10.
import { run, log, need, sleep, Client, account, call, lines, bossPut, env } from '../../20261228-story-thin-5/repeats/q.mjs';

const D = 'd 19-cart-line-over-999.md';
const BOOK = 3;

const held = async (client) => (await lines(client)).find(([b]) => b === BOOK)?.[1] ?? 0;

// Adds the parts one after another; returns the statuses and the line after each.
async function addParts(client, parts) {
  const statuses = [];
  for (const quantity of parts) {
    statuses.push((await call(client, 'POST', '/api/cart', { bookId: BOOK, quantity })).status);
    log(`  line holds ${await held(client)}`);
  }
  return statuses;
}

await run('N9', [D], async (variant) => {
  for (const parts of [[998, 1, 1], [500, 500]]) {
    await variant([D], `stock 1500, adds of ${parts.join(', ')}`, async (part) => {
      await bossPut(BOOK, { stockQuantity: 1500 });
      const guest = new Client();
      const statuses = await addParts(guest, parts);
      part('every add is accepted', statuses.every((s) => s === 201));
      part('the line is 1000, above 999', await held(guest) === 1000);
    });
  }
  // d 19 gives no size for the guest cart. 999 is the walk list's reading of "999+999"; the bug's own red test and
  // evidence build a guest line of 999 + 999 first, which needs more stock than 1500 (its test has 2500). Both walked.
  for (const [stock, parts] of [[1500, [999]], [2500, [999, 999]]]) {
    await variant([D], `stock ${stock}, a guest cart of ${parts.join(' + ')} merged into an account line of 999`, async (part) => {
      await bossPut(BOOK, { stockQuantity: stock });
      const { email, client } = await account();
      log('  -- the account');
      await addParts(client, [999]);
      need(await held(client) === 999, 'the account line is not 999');
      log('  -- the guest');
      const guest = new Client();
      await addParts(guest, parts);
      await sleep(500);
      await guest.login(email, env.USER_PASSWORD);
      const merged = await call(guest, 'POST', '/api/cart/merge');
      need(merged.status === 200, `the merge answered ${merged.status}`);
      const after = await held(guest);
      log(`  after the merge the account line holds ${after}`);
      part('after the merge the line is above 999', after > 999);
    });
  }
});
