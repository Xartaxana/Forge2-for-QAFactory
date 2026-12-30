// card: A27 -- walk W1 (row 3 entries 1 and 8), cart and book ids above 2147483647 (t-11103CWD).
import { walk, need, Client } from '../../20261225-story-thin/repeats/lib.mjs';

const is500 = (r) => r.status === 500 && r.body.code === 'INTERNAL_ERROR';

await walk('W1', async () => {
  const guest = new Client();
  const call = (method, url, body) => guest.call(method, url, { body });
  const one = await call('DELETE', '/api/cart/2147483647');
  need(one.status === 404 && one.body.code === 'CART_ITEM_NOT_FOUND', `control of entry 1 failed: ${one.status}`);
  const del = await call('DELETE', '/api/cart/2147483648');
  const put = await call('PUT', '/api/cart/2147483648', { quantity: 1 });
  const eight = await call('POST', '/api/cart', { bookId: 2147483647, quantity: 1 });
  need(eight.status === 404, `control of entry 8 failed: ${eight.status}`);
  const rest = [
    await call('POST', '/api/cart', { bookId: 2147483648, quantity: 1 }),
    await call('PUT', '/api/cart/2147483648', { quantity: 1 }),
    await call('DELETE', '/api/cart/2147483648'),
    await call('GET', '/api/books/2147483648'),
  ];
  return [
    { name: 'entry 1: DELETE 2147483648 answers 500 INTERNAL_ERROR', met: is500(del) },
    { name: 'entry 1: PUT 2147483648 answers 500 INTERNAL_ERROR', met: is500(put) },
    ...['POST bookId 2147483648', 'PUT /api/cart/2147483648', 'DELETE /api/cart/2147483648', 'GET /api/books/2147483648']
      .map((what, i) => ({ name: `entry 8: ${what} answers 500`, met: rest[i].status === 500 })),
  ];
});
