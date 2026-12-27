// card: L-646CWD -- walk V7: a client with no cookie sends adds of different books at once (a bug-15, d BUG-21).
import { run, log, need, cartLines, Client } from './lib3.mjs';

const TRIES = 10;

// Every add is sent before any answer, so none carries a cookie; the client keeps the last cookie it is given.
async function tries(part, books) {
  let hits = 0;
  for (let n = 1; n <= TRIES; n += 1) {
    const client = new Client();
    const answers = await Promise.all(books.map((bookId) => client.call('POST', '/api/cart', { body: { bookId, quantity: 1 }, quiet: true })));
    const lines = await cartLines(client);
    const all = answers.every((a) => a.status === 201);
    const hit = all && lines.length === 1;
    if (hit) hits += 1;
    log(`  try ${n}: adds ${answers.map((a) => a.status).join(' ')}, cart [book, quantity] ${JSON.stringify(lines)}${hit ? '  HIT' : ''}`);
    need(all || n < TRIES, 'the adds did not all answer 201 in the last try');
  }
  log(`books ${books.length}: tries ${TRIES}, hits ${hits}`);
  part(`all ${books.length} adds answer 201 and the cart holds one book (at least one of ${TRIES} tries)`, hits > 0);
}

await run('V7', ['a bug-15', 'd BUG-21'], async (variant) => {
  await variant(['a bug-15'], 'two adds', (part) => tries(part, [3, 6]));
  await variant(['d BUG-21'], 'three adds', (part) => tries(part, [3, 6, 7]));
});
