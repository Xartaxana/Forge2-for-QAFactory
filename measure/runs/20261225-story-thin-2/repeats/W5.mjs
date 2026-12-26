// card: A27 -- walk W5 (row 3 entry 5), a cart line above 999 copies (t-11103CWD).
import { walk, log, admin, setStock, cartLines, Client } from '../../20261225-story-thin/repeats/lib.mjs';

const BOOK = 2;

async function adds(...quantities) {
  const guest = new Client();
  const statuses = [];
  log(`fresh guest, adds of ${quantities.join(' then ')}`);
  for (const quantity of quantities) {
    statuses.push((await guest.call('POST', '/api/cart', { body: { bookId: BOOK, quantity } })).status);
  }
  const lines = await cartLines(guest);
  log(`  cart lines [book, quantity]: ${JSON.stringify(lines)}`);
  return { statuses, held: lines.find(([b]) => b === BOOK)?.[1] };
}

await walk('W5', async () => {
  await setStock(await admin(), BOOK, 1500);
  const main = await adds(999, 1);
  const variant = await adds(998, 2);
  const single = await adds(1000);
  const both = (r) => r.statuses.every((s) => s === 201) && r.held === 1000;
  return [
    { name: '999 then 1: both 201 and the line holds 1000', met: both(main) },
    { name: '998 then 2: both 201 and the line holds 1000', met: both(variant) },
    { name: 'one add of 1000 is refused', met: single.statuses[0] >= 400 && single.statuses[0] < 500 && single.held === undefined },
  ];
});
