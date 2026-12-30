// card: A27 -- walk W4 (row 3 entries 4 and 16), a guest cart id chosen by the client (t-11103CWD).
import { walk, Client } from '../../20261225-story-thin/repeats/lib.mjs';

async function chosen(id) {
  const cookie = { bookstore_session_id: id };
  const add = await new Client().call('POST', '/api/cart', { body: { bookId: 3, quantity: 1 }, cookie });
  const read = await new Client().call('GET', '/api/cart', { cookie });
  const same = Array.isArray(read.body) && read.body.some((i) => i.id === add.body.id);
  return { created: add.status === 201 && add.body.sessionId === id, same };
}

await walk('W4', async () => {
  const four = await chosen('client-chosen-id-1');
  const sixteen = await chosen('zzz-guest');
  return [
    { name: 'entry 4: 201 with that sessionId', met: four.created },
    { name: 'entry 4: the line is read back', met: four.same },
    { name: 'entry 16: 201 and a cart for that id', met: sixteen.created && sixteen.same },
  ];
});
