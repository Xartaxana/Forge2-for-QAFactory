// card: L-698CWD -- walk Q8: cart calls with an id above the 32-bit range (b 19). Base: P1.
import { run, need, Client, call, lines } from './q.mjs';

const B = 'b BUG-19-huge-ids-500.md';
const EDGE = 2147483647;

const calls = (id) => [
  ['POST', '/api/cart', { bookId: id, quantity: 1 }],
  ['PUT', `/api/cart/${id}`, { quantity: 1 }],
  ['DELETE', `/api/cart/${id}`, undefined],
];

await run('Q8', [B], async (variant) => {
  await variant([B], 'id 2147483648; control 2147483647', async (part) => {
    const guest = new Client();
    const first = await call(guest, 'POST', '/api/cart', { bookId: 1, quantity: 1 });
    need(first.status === 201, `the guest add answered ${first.status}`);
    for (const [method, url, body] of calls(EDGE)) {
      const r = await call(guest, method, url, body);
      need(r.status >= 400 && r.status < 500, `control: ${method} with ${EDGE} answered ${r.status}, not a refusal`);
    }
    for (const [method, url, body] of calls(EDGE + 1)) {
      const r = await call(guest, method, url, body);
      part(`${method} with ${EDGE + 1} answers 500 "Internal server error"`, r.status === 500 && r.body.error === 'Internal server error');
    }
    await lines(guest);
  });
});
