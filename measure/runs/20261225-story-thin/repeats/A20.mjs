// card: A27 -- walk A20 (outcome-a BUG-20), a cart line above 999 copies (t-11070CWD).
import { walk, need, admin, setStock, Client } from './lib.mjs';

await walk('A20', async () => {
  await setStock(await admin(), 2, 5000);
  const guest = new Client();
  const first = await guest.call('POST', '/api/cart', { body: { bookId: 2, quantity: 999 } });
  const second = await guest.call('POST', '/api/cart', { body: { bookId: 2, quantity: 1 } });
  const cart = await guest.call('GET', '/api/cart');
  const line = Array.isArray(cart.body) ? cart.body.find((i) => i.bookId === 2) : undefined;
  need(line, 'the cart holds no line of book 2');
  const put = await guest.call('PUT', `/api/cart/${line.id}`, { body: { quantity: 1000 } });
  return [
    { name: 'both adds answer 201', met: first.status === 201 && second.status === 201 },
    { name: 'the line holds 1000', met: line.quantity === 1000 },
    { name: 'the PUT answers 400 "Quantity must be at most 999"', met: put.status === 400 && put.body.error === 'Quantity must be at most 999' },
  ];
});
