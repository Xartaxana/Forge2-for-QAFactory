// card: L-698CWD -- walk P6: the order is made at another total than the open checkout shows (a 17, d 11). Base: V11.
import {
  run, log, need, admin, picture, tid, watch, signedPage, added, fillCheckout, myOrders, textOf, where, clickFor,
} from './common.mjs';

const A = 'a 17-place-order-charges-total-never-shown.md';
const D = 'd 11-order-includes-books-added-after-quote.md';
const K = 1; // set to $10.00
const O = 2; // set to $5.00

async function price(bookId, value) {
  const r = await (await admin()).call('PUT', `/api/books/${bookId}`, { body: { price: value } });
  need(r.status === 200 && r.body.price === value, `the admin could not set the price of book ${bookId} to ${value} (${r.status})`);
}

// A second tab adds `copies` of a book with the book page's own button.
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

// Opens /checkout with `quantity` of K, runs `steps` around the change, presses Place Order once.
async function order(label, quantity, steps) {
  await price(K, 10);
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  await added(context, K, quantity);
  await page.goto('/checkout');
  await tid(page, 'summary-total').waitFor();
  const shown = await textOf(tid(page, 'summary-total'));
  log(`  ${where(page)}: Total on screen ${shown}`);
  await steps(context, page);
  log(`  Total on screen just before the press, no reload: ${await textOf(tid(page, 'summary-total'))}`);
  await picture(page, `-${label}-before`);
  const watching = watch(page, 8);
  await tid(page, 'place-order-button').click();
  const { messages } = await watching;
  const orders = await myOrders(context);
  need(orders.length <= 1, `more than one order: ${orders.length}`);
  // The list carries neither lines nor payment; the order's own address does.
  const made = orders[0] ? await (await context.request.get(`/api/orders/${orders[0].id}`)).json() : undefined;
  const held = (await (await context.request.get('/api/cart')).json()).map((i) => [i.bookId, i.quantity]);
  const lines = (made?.orderItems ?? []).map((i) => [i.bookId, i.quantity]).sort();
  log(`  address ${where(page)}; orders ${orders.length}, status ${made?.status}, payment ${made?.payment?.status}, total ${made?.totalAmount}`);
  log(`  order lines [book, quantity] ${JSON.stringify(lines)}; cart after ${JSON.stringify(held)}`);
  await picture(page, `-${label}-after`);
  return {
    total: Number(made?.totalAmount),
    paid: made?.payment?.status === 'PAID',
    quiet: messages.length > 0 && messages.every((m) => /^Order placed successfully!( Order ID: \d+)?$/.test(m.text)),
    lines: JSON.stringify(lines),
    empty: held.length === 0,
  };
}

const at = (total, want) => Math.abs(total - want) < 0.005;

function partsOfA(part, r, want) {
  part(`the order is paid at the new total ${want}`, r.paid && at(r.total, want));
  part('no warning and no confirmation: one press, only the success message', r.quiet);
}

await run('P6', [A, D], async (variant) => {
  await variant([A], '(i) price 10 to 20 by the admin', async (part) => {
    const r = await order('a-price', 1, async (context, page) => {
      await price(K, 20);
      await fillCheckout(page);
    });
    partsOfA(part, r, 26.59);
  });
  await variant([A], '(ii) 3 copies added in another tab', async (part) => {
    const r = await order('a-tab', 1, async (context, page) => {
      await addInTab(context, K, 3);
      await fillCheckout(page);
    });
    partsOfA(part, r, 48.19);
  });
  await variant([D], 'K x2, O added in a second tab', async (part) => {
    await price(O, 5);
    const r = await order('d', 2, async (context, page) => {
      await fillCheckout(page);
      await addInTab(context, O, 1);
    });
    part('the order holds K x2 and O x1 for 31.99', r.lines === JSON.stringify([[K, 2], [O, 1]]) && at(r.total, 31.99));
    part('the cart is empty', r.empty);
  });
});
