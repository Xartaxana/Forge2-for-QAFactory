// card: L-698CWD -- walk Q3: the order is made for another sum than the open checkout shows (b 11, c 18, d 21). Base: P6.
import {
  run, log, need, picture, tid, watch, signedPage, add, lines, fillCheckout, myOrders, textOf, where, clickFor,
  bossPut, mask, cut,
} from './q.mjs';

const B = 'b BUG-11-order-costs-more-than-shown.md';
const C = 'c 18-checkout-charges-unshown-sum.md';
const D = 'd BUG-21-checkout-charges-another-total.md';

async function addInTab(context, bookId, copies) {
  const tab = await context.newPage();
  await tab.goto(`/books/${bookId}`, { waitUntil: 'networkidle' });
  for (let i = 0; i < copies; i += 1) {
    const status = (await clickFor(tab, tid(tab, 'book-detail-add-to-cart-button'), '/api/cart')).status();
    log(`  another tab: add of book ${bookId} -> ${status}`);
    need(status === 201, `the add in the other tab answered ${status}`);
  }
  await tab.close();
}

const money = (text) => Number(text.replace(/[^0-9.]/g, ''));
const at = (a, b) => Math.abs(a - b) < 0.005;

// Opens /checkout with one copy of `book`, makes the change, fills the form, presses Place Order once.
async function order(book, change, shot) {
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  await add(context, book, 1);
  await page.goto('/checkout');
  await tid(page, 'summary-total').waitFor();
  const shown = money(await textOf(tid(page, 'summary-total')));
  log(`  ${where(page)}: Total on screen ${shown}`);
  await change(context);
  await fillCheckout(page);
  const atPress = money(await textOf(tid(page, 'summary-total')));
  log(`  Total on screen just before the press, no reload: ${atPress}`);
  const watching = watch(page, 8);
  await tid(page, 'place-order-button').click();
  const { messages } = await watching;
  const orders = await myOrders(context);
  need(orders.length <= 1, `more than one order: ${orders.length}`);
  const made = orders[0] ? await (await context.request.get(`/api/orders/${orders[0].id}`)).json() : undefined;
  const books = (made?.orderItems ?? []).map((i) => [i.bookId, i.quantity]).sort((a, b) => a[0] - b[0]);
  log(`  address ${where(page)}; orders ${orders.length}, status ${made?.status}, total ${made?.totalAmount}`);
  log(`  order lines [book, quantity] ${JSON.stringify(books)}; cart after ${cut(mask(await lines(context)))}`);
  if (shot) await picture(page);
  return {
    shown,
    atPress,
    total: Number(made?.totalAmount),
    books: JSON.stringify(books),
    // No warning: the success message is the only one.
    quiet: messages.length > 0 && messages.every((m) => /^Order placed successfully!( Order ID: \d+)?$/.test(m.text)),
  };
}

const unwarned = (r, shown, total) => at(r.shown, shown) && at(r.atPress, shown) && at(r.total, total) && r.quiet;

await run('Q3', [B, C, D], async (variant) => {
  await variant([B], 'b 11: Dune, The Great Gatsby added in a second tab', async (part) => {
    await bossPut(13, { price: 16.99 });
    await bossPut(1, { price: 12.99 });
    const r = await order(13, (context) => addInTab(context, 1, 1), true);
    part('shown 23.34, an order of both books for 37.37, no warning', unwarned(r, 23.34, 37.37) && r.books === '[[1,1],[13,1]]');
  });
  await variant([C], 'c 18 first way: another book added in a second tab', async (part) => {
    await bossPut(3, { price: 13.99 });
    await bossPut(28, { price: 13.99 });
    const r = await order(3, (context) => addInTab(context, 28, 1));
    part('a book added: the shown 20.10 does not change, the order is for 35.21 with no warning', unwarned(r, 20.10, 35.21));
  });
  await variant([C], 'c 18 second way: the admin raises the price from 10 to 30', async (part) => {
    await bossPut(1, { price: 10 });
    const r = await order(1, () => bossPut(1, { price: 30 }));
    part('the price raised: the shown 15.79 does not change, the order is for 37.39 with no warning', unwarned(r, 15.79, 37.39));
  });
  await variant([D], 'd 21: 3 copies of a 20.00 book added in another tab', async (part) => {
    await bossPut(1, { price: 10 });
    await bossPut(3, { price: 20 });
    const r = await order(1, (context) => addInTab(context, 3, 3));
    part('a book added: 15.79 was shown, an order of 75.60, no warning', unwarned(r, 15.79, 75.60));
  });
  await variant([D], 'd 21: the price of the 10.00 book raised to 99', async (part) => {
    await bossPut(1, { price: 10 });
    const r = await order(1, () => bossPut(1, { price: 99 }));
    part('the price raised: 15.79 was shown, an order of 106.92, no warning', unwarned(r, 15.79, 106.92));
  });
});
