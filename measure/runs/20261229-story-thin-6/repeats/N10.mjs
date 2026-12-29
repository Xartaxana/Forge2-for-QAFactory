// card: L-698CWD -- walk N10: the price changes while checkout is open on a book priced 20.00 (d 06). Base: Q3.
import {
  run, log, need, picture, tid, watch, signedPage, add, fillCheckout, myOrders, textOf, where, bossPut,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const D = 'd 06-charged-a-sum-not-shown.md';
const BOOK = 1;

const money = async (page) => Number((await textOf(tid(page, 'summary-total'))).replace(/[^0-9.]/g, ''));

async function order(price, shot) {
  await bossPut(BOOK, { price: 20 });
  const { context, page } = await signedPage();
  context.setDefaultTimeout(45000);
  await context.request.delete('/api/cart');
  await add(context, BOOK, 1);
  await page.goto('/checkout');
  await tid(page, 'summary-total').waitFor();
  const shown = await money(page);
  log(`  ${where(page)}: Total on screen ${shown}`);
  await bossPut(BOOK, { price });
  await fillCheckout(page);
  const atPress = await money(page);
  log(`  Total on screen just before the press, no reload: ${atPress}`);
  const watching = watch(page, 8);
  await tid(page, 'place-order-button').click();
  const { messages } = await watching;
  const orders = await myOrders(context);
  need(orders.length <= 1, `more than one order: ${orders.length}`);
  const made = orders[0] ? await (await context.request.get(`/api/orders/${orders[0].id}`)).json() : undefined;
  log(`  address ${where(page)}; orders ${orders.length}, status ${made?.status}, total ${made?.totalAmount}`);
  if (shot) await picture(page);
  await context.close();
  return { shown, atPress, total: Number(made?.totalAmount), success: messages.some((m) => m.text.includes('Order placed successfully')) };
}

await run('N10', [D], async (variant) => {
  for (const [price, charged] of [[25, 31.99], [12, 17.95]]) {
    await variant([D], `price 20.00 to ${price}.00 with checkout open`, async (part) => {
      const r = await order(price, price === 25);
      part('the screen shows 26.59, also at the press', r.shown === 26.59 && r.atPress === 26.59);
      part(`the order is charged ${charged}`, r.total === charged);
      part('"Order placed successfully"', r.success);
    });
  }
});
