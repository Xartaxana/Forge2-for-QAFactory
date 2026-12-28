// card: L-698CWD -- walk P1: ids above the 32-bit range in the cart calls (a 03, d 16). Base: V6.
import { run, log, need, Client } from './common.mjs';

const A = 'a 03-huge-book-id-500.md';
const D = 'd 16-too-large-id-gives-500.md';
const EDGE = 2147483647;
const post = (bookId) => ['POST', '/api/cart', { bookId, quantity: 1 }];

// A guest with one line, so that "cart unchanged" has something to compare.
async function variantOf(part, calls) {
  const guest = new Client();
  const r = await guest.call('POST', '/api/cart', { body: { bookId: 1, quantity: 1 } });
  need(r.status === 201, `the guest add answered ${r.status}`);
  const lines = async () => JSON.stringify((await guest.call('GET', '/api/cart')).body.map((i) => [i.bookId, i.quantity]));
  const before = await lines();
  log(`  control: bookId ${EDGE}`);
  const control = await guest.call('POST', '/api/cart', { body: post(EDGE)[2] });
  need(control.status === 404, `control: POST bookId ${EDGE} answered ${control.status}, not 404`);
  for (const [method, url, body] of calls) {
    log(`  body ${JSON.stringify(body) ?? '(none)'}`);
    const res = await guest.call(method, url, { body });
    part(`${method} ${url} ${JSON.stringify(body) ?? ''} answers 500 INTERNAL_ERROR`,
      res.status === 500 && res.body.code === 'INTERNAL_ERROR');
  }
  part('the cart is unchanged', (await lines()) === before);
}

await run('P1', [A, D], async (variant) => {
  await variant([A], 'POST bookId 2147483648', (p) => variantOf(p, [post(2147483648)]));
  await variant([D], 'POST 2147483648 and 99999999999, PUT and DELETE item 99999999999', (p) => variantOf(p, [
    post(2147483648), post(99999999999),
    ['PUT', '/api/cart/99999999999', { quantity: 1 }], ['DELETE', '/api/cart/99999999999'],
  ]));
});
