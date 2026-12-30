// card: A27 -- walk W15 (row 3 entry 15), spellings of a cart item id (t-11103CWD).
import { walk, log, need, cartLines, Client } from '../../20261225-story-thin/repeats/lib.mjs';

await walk('W15', async () => {
  const guest = new Client();
  const add = await guest.call('POST', '/api/cart', { body: { bookId: 3, quantity: 1 } });
  need(add.status === 201, `the add of book 3 answered ${add.status}`);
  const n = add.body.id;
  const parts = [];
  for (const spelling of [`0${n}`, `${n}e0`, `${n}.0`, `+${n}`, `0x${n.toString(16)}`]) {
    // back to 1 first, so the change to 2 is visible each time
    const reset = await guest.call('PUT', `/api/cart/${n}`, { body: { quantity: 1 }, quiet: true });
    need(reset.status === 200, `the reset of line ${n} answered ${reset.status}`);
    const put = await guest.call('PUT', `/api/cart/${spelling}`, { body: { quantity: 2 } });
    const lines = await cartLines(guest);
    log(`  line ${n} before 1, cart now [book, quantity] ${JSON.stringify(lines)}`);
    parts.push({ name: `PUT /api/cart/${spelling} answers 200 and line ${n} changes`, met: put.status === 200 && put.body.id === n && lines[0]?.[1] === 2 });
  }
  return parts;
});
