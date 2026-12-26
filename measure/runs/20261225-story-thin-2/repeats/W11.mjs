// card: A27 -- walk W11 (row 3 entry 11), an order with a huge total (t-11103CWD).
import { walk, log, need, user, admin, stockOf, cartLines } from '../../20261225-story-thin/repeats/lib.mjs';
import { ORDER, orders } from './common.mjs';

await walk('W11', async () => {
  const boss = await admin();
  const set = await boss.call('PUT', '/api/books/20', { body: { price: 100000, stockQuantity: 300 }, quiet: true });
  const book = await boss.call('GET', '/api/books/20', { quiet: true });
  log(`  admin PUT /api/books/20 price 100000.00 stock 300 -> ${set.status}; now price ${book.body.price}, stock ${book.body.stockQuantity}`);
  need(book.body.price === 100000 && book.body.stockQuantity === 300, 'admin could not set price and stock of book 20');
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  const added = await owner.call('POST', '/api/cart', { body: { bookId: 20, quantity: 250 } });
  need(added.status === 201, `the add of 250 answered ${added.status}`);
  const state = async () => ({ cart: JSON.stringify(await cartLines(owner)), stock: await stockOf(20), orders: (await orders(owner)).length });
  const before = await state();
  log(`  before: cart ${before.cart}, stock ${before.stock}, orders ${before.orders}`);
  const quote = await owner.call('POST', '/api/checkout/quote', { body: { shippingMethod: 'STANDARD' } });
  const order = await owner.call('POST', '/api/orders', { body: ORDER });
  const after = await state();
  log(`  after: cart ${after.cart}, stock ${after.stock}, orders ${after.orders}`);
  return [
    { name: 'the quote answers 200', met: quote.status === 200 },
    { name: 'the order answers 500 "Internal server error"', met: order.status === 500 && order.body.error === 'Internal server error' },
    { name: 'no order is made', met: after.orders === before.orders },
    { name: 'cart and stock as before', met: after.cart === before.cart && after.stock === before.stock },
  ];
});
