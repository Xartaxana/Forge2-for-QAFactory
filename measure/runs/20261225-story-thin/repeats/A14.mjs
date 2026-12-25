// card: A27 -- walk A14 (outcome-a BUG-14), ids above 2147483647 (t-11070CWD).
import { walk, Client } from './lib.mjs';

await walk('A14', async () => {
  const guest = new Client();
  const calls = [
    ['POST', '/api/cart', { bookId: 2147483648, quantity: 1 }],
    ['PUT', '/api/cart/2147483648', { quantity: 1 }],
    ['DELETE', '/api/cart/2147483648'],
    ['GET', '/api/books/2147483648'],
  ];
  const parts = [];
  for (const [method, url, body] of calls) {
    const r = await guest.call(method, url, { body });
    parts.push({ name: `${method} ${url} answers 500 INTERNAL_ERROR`, met: r.status === 500 && r.body.code === 'INTERNAL_ERROR' });
  }
  const control = await guest.call('GET', '/api/books/2147483647');
  parts.push({ name: 'GET /api/books/2147483647 answers 404', met: control.status === 404, control: true });
  return parts;
});
