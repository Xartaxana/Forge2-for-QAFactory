// card: A27 -- walk A18 (outcome-a BUG-18), a guest session id chosen by the client (t-11070CWD).
import { walk, Client } from './lib.mjs';

await walk('A18', async () => {
  const chosen = { bookstore_session_id: 'x' };
  const add = await new Client().call('POST', '/api/cart', { body: { bookId: 1, quantity: 1 }, cookie: chosen });
  const read = await new Client().call('GET', '/api/cart', { cookie: chosen });
  const same = add.status === 201 && Array.isArray(read.body) && read.body.some((i) => i.id === add.body.id);
  return [
    { name: '201 with "sessionId":"x"', met: add.status === 201 && add.body.sessionId === 'x' },
    { name: 'the second client reads the same line', met: same },
  ];
});
