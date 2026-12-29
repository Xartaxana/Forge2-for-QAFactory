// card: L-698CWD -- walk N8: ids above the 32-bit range on cart, wishlist and order calls (b 11). Base: Q8.
import { run, log, need, Client, account, call } from '../../20261228-story-thin-5/repeats/q.mjs';

const B = 'b BUG-11-huge-book-id-500.md';
const [EDGE, LONG, CONTROL] = [2147483648, 99999999999, 9999];

const cartPost = (id) => ['POST', '/api/cart', { bookId: id, quantity: 1 }];
const cartById = (id) => [['PUT', `/api/cart/${id}`, { quantity: 1 }], ['DELETE', `/api/cart/${id}`, undefined]];
const others = (id) => [
  ['POST', '/api/wishlist', { bookId: id }],
  ['DELETE', `/api/wishlist/${id}`, undefined],
  ['GET', `/api/orders/${id}`, undefined],
  ['POST', `/api/orders/${id}/cancel`, undefined],
];

async function expect500(client, calls, part) {
  for (const [method, url, body] of calls) {
    const r = await call(client, method, url, body);
    part(`${method} ${url}${body?.bookId ? ` bookId ${body.bookId}` : ''} answers 500 INTERNAL_ERROR`, r.status === 500 && r.body.code === 'INTERNAL_ERROR');
  }
}

await run('N8', [B], async (variant) => {
  await variant([B], 'huge ids; control 9999', async (part) => {
    const { client } = await account();
    log('  -- control: id 9999');
    const book = await call(client, ...cartPost(CONTROL));
    need(book.status === 404, `control: POST /api/cart with 9999 answered ${book.status}, not 404`);
    for (const [method, url, body] of [...cartById(CONTROL), ...others(CONTROL)]) {
      const r = await call(client, method, url, body);
      need(r.status < 500, `control: ${method} ${url} answered ${r.status}`);
    }
    log('  control: 9999 is not a server error');
    // The bug file gives 2147483648 for wishlist and orders, its evidence 99999999999: both are walked.
    await expect500(client, [cartPost(LONG), ...cartById(EDGE), ...others(EDGE), ...others(LONG)], part);
    const guest = new Client();
    log(`  -- as a guest, beside the signed-in calls: POST /api/cart bookId ${LONG}`);
    await call(guest, ...cartPost(LONG));
  });
});
