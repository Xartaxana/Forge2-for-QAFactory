// card: L-698CWD -- walk N1: a cart that holds only a book priced 0 (b 17, c 16). Base: Q9.
import {
  run, log, cut, need, sleep, picture, tid, watch, signedPage, add, fillCheckout, myOrders, where, bossPut, ctxCall, ORDER,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const B = 'b BUG-17-free-book-order-500.md';
const C = 'c BUG-16-free-order-500.md';
const FREE = 20;
const PAID = 3;
const SAID = 'Internal server error';

async function prepare(books) {
  await bossPut(FREE, { price: 0 });
  const s = await signedPage();
  s.context.setDefaultTimeout(45000);
  await s.context.request.delete('/api/cart');
  for (const book of books) await add(s.context, book, 1);
  return s;
}

// Checkout opened, filled and placed by the page; returns the quote total, the answer, what was said and the new orders.
async function byPage(books, shot) {
  const { context, page } = await prepare(books);
  let quote;
  page.on('response', (r) => {
    if (new URL(r.url()).pathname === '/api/checkout/quote') r.text().then((t) => { quote = t; }, () => {});
  });
  const before = (await myOrders(context)).length;
  await page.goto('/checkout');
  await tid(page, 'place-order-button').or(tid(page, 'error-page')).first().waitFor();
  await sleep(3000);
  log(`  ${where(page)}: quote answered ${cut(quote ?? 'nothing')}`);
  log(`  page text: ${cut(await page.locator('body').innerText())}`);
  let status = 'not sent';
  let messages = [];
  if (await tid(page, 'place-order-button').isVisible()) {
    await fillCheckout(page);
    const answered = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/orders' && r.request().method() === 'POST', { timeout: 30000 })
      .then(async (r) => { log(`  POST /api/orders -> ${r.status()} ${cut(await r.text())}`); return r.status(); }, () => 'not sent');
    const watching = watch(page, 8);
    await tid(page, 'place-order-button').click();
    ({ messages } = await watching);
    status = await answered;
  } else log('  the page offers no Place Order');
  const after = await page.locator('body').innerText();
  log(`  page text after: ${cut(after)}`);
  const orders = (await myOrders(context)).length - before;
  log(`  address ${where(page)}; new orders ${orders}`);
  if (shot) await picture(page);
  await context.close();
  const total = quote === undefined ? undefined : /"total":\s*"?([0-9.]+)/.exec(quote)?.[1];
  return { total, status, orders, said: after.includes(SAID) || messages.some((m) => m.text.includes(SAID)) };
}

async function byRequest(books) {
  const { context } = await prepare(books);
  const r = await ctxCall(context, 'POST', '/api/orders', ORDER);
  await context.close();
  return r;
}

await run('N1', [B, C], async (variant) => {
  await variant([B, C], 'by the checkout page', async (part) => {
    log('  -- control: a paid book beside the free one');
    const paid = await byPage([FREE, PAID]);
    need(paid.status === 201 && paid.orders === 1, `control: the cart with a paid book was not ordered (${paid.status})`);
    log('  control: with a paid book beside it the order is made');
    log('  -- only the book priced 0');
    const r = await byPage([FREE], true);
    log(`  quote total ${r.total}`);
    part('the quote total is 0', r.total !== undefined && Number(r.total) === 0, [B]);
    part('the order answers 500', r.status === 500);
    part('the page says "Internal server error"', r.said);
  });
  await variant([B, C], 'by POST /api/orders', async (part) => {
    log('  -- control: a paid book beside the free one');
    const paid = await byRequest([FREE, PAID]);
    need(paid.status === 201, `control: the cart with a paid book was not ordered (${paid.status})`);
    log('  -- only the book priced 0');
    const r = await byRequest([FREE]);
    part('POST /api/orders answers 500 "Internal server error"', r.status === 500 && r.body.error === SAID);
  });
});
