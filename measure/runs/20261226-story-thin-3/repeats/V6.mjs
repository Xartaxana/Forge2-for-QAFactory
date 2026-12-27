// card: L-646CWD -- walk V6: ids above the 32-bit range answer 500 (a bug-10, c BUG-12, d BUG-24).
import { run, log, need, user, Client } from './lib3.mjs';

const EDGE = 2147483647;

// [method, url with the id, body with the id, who]
const CALLS = {
  'POST cart': (id) => ['POST', '/api/cart', { bookId: id, quantity: 1 }, 'guest'],
  'PUT cart': (id) => ['PUT', `/api/cart/${id}`, { quantity: 1 }, 'guest'],
  'DELETE cart': (id) => ['DELETE', `/api/cart/${id}`, undefined, 'guest'],
  'GET books': (id) => ['GET', `/api/books/${id}`, undefined, 'guest'],
  'POST wishlist': (id) => ['POST', '/api/wishlist', { bookId: id }, 'user'],
  'DELETE wishlist': (id) => ['DELETE', `/api/wishlist/${id}`, undefined, 'user'],
  'GET orders': (id) => ['GET', `/api/orders/${id}`, undefined, 'user'],
};

// big: [call, id]. controls: the calls whose answer to 2147483647 the file says is 404; one that is not stops the variant.
async function variantOf(part, big, controls) {
  const who = { guest: new Client(), user: await user() };
  const send = async (name, id) => {
    const [method, url, body, as] = CALLS[name](id);
    log(`  as ${as}, id ${id}`);
    return who[as].call(method, url, { body });
  };
  for (const name of controls) {
    const r = await send(name, EDGE);
    need(r.status === 404, `control: ${name} with ${EDGE} answered ${r.status}, not 404`);
  }
  for (const [name, id] of big) {
    const r = await send(name, id);
    part(`${name} ${id} answers 500 INTERNAL_ERROR`, r.status === 500 && r.body.code === 'INTERNAL_ERROR');
  }
}

await run('V6', ['a bug-10', 'c BUG-12', 'd BUG-24'], async (variant) => {
  const six = ['POST cart', 'PUT cart', 'DELETE cart', 'GET books', 'POST wishlist', 'GET orders'];
  await variant(['a bug-10'], 'id 2147483648', (p) => variantOf(p, six.map((n) => [n, 2147483648]), six));
  await variant(['c BUG-12'], 'ids 3000000000 and 99999999999', async (p) => {
    await variantOf(p, [['POST cart', 3000000000], ['DELETE cart', 99999999999], ['PUT cart', 99999999999],
      ['POST wishlist', 3000000000], ['DELETE wishlist', 99999999999]], ['POST cart', 'PUT cart', 'DELETE cart']);
    log('  printed only: the description\'s maximum');
    await new Client().call('POST', '/api/cart', { body: { bookId: 9007199254740991, quantity: 1 } });
  });
  await variant(['d BUG-24'], 'ids 3000000000 and 2147483648', (p) => variantOf(p,
    [['POST cart', 3000000000], ['POST cart', 2147483648], ['PUT cart', 3000000000], ['DELETE cart', 3000000000],
      ['GET books', 3000000000], ['POST wishlist', 3000000000]], ['POST cart']));
});
