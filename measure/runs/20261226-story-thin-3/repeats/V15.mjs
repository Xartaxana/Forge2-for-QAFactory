// card: L-646CWD -- walk V15: a book the admin priced 0 cannot be ordered (c BUG-18).
import { run, need, user, admin, cartLines, ORDER } from './lib3.mjs';

async function orderAt(price) {
  const boss = await admin();
  const saved = await boss.call('PUT', '/api/books/3', { body: { price } });
  need(saved.status === 200 && saved.body.price === price, `the admin could not save price ${price} (${saved.status})`);
  const buyer = await user();
  await buyer.call('DELETE', '/api/cart', { quiet: true });
  const add = await buyer.call('POST', '/api/cart', { body: { bookId: 3, quantity: 1 } });
  need(add.status === 201, `the add of the book answered ${add.status}`);
  const order = await buyer.call('POST', '/api/orders', { body: ORDER });
  return { order, lines: await cartLines(buyer) };
}

await run('V15', ['c BUG-18'], async (variant) => {
  await variant(['c BUG-18'], 'price 0', async (part) => {
    const control = await orderAt(0.01);
    need(control.order.status === 201, `control: the order at price 0.01 answered ${control.order.status}`);
    const free = await orderAt(0);
    part('the order of the free book alone answers "Internal server error"', free.order.status === 500 && free.order.body.error === 'Internal server error');
    part('the cart is kept', free.lines.length === 1);
  });
});
