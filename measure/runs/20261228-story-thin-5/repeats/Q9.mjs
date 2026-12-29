// card: L-698CWD -- walk Q9: an order with a huge total (b 20). Base: W11.
import {
  run, log, cut, picture, tid, watch, signedPage, add, fillCheckout, myOrders, where, bossPut, sleep, ctxCall, ORDER,
} from './q.mjs';

const B = 'b BUG-20-huge-total-500.md';
const BOOK = 20;

await run('Q9', [B], async (variant) => {
  await variant([B], 'price 100000, stock 1000, 999 copies, checkout, Place Order', async (part) => {
    await bossPut(BOOK, { price: 100000, stockQuantity: 1000 });
    const { context, page } = await signedPage();
    await context.request.delete('/api/cart');
    await add(context, BOOK, 999);
    await page.goto('/checkout');
    await tid(page, 'place-order-button').or(tid(page, 'error-page')).first().waitFor();
    await sleep(3000);
    const text = async () => (await page.locator('body').innerText()).replace(/\s+/g, ' ');
    const opened = await text();
    log(`  ${where(page)}: page text 3 s after opening: ${cut(opened)}`);
    const before = (await myOrders(context)).length;
    let status;
    let said = opened.includes('Something went wrong');
    // The page may show an error instead of the form; then only a request can place the order.
    if (await tid(page, 'place-order-button').isVisible()) {
      await fillCheckout(page);
      const answered = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/orders' && r.request().method() === 'POST')
        .then(async (r) => { log(`  POST /api/orders -> ${r.status()} ${cut(await r.text())}`); return r.status(); }, () => 'not sent');
      const watching = watch(page, 8);
      await tid(page, 'place-order-button').click();
      const { messages } = await watching;
      status = await answered;
      const after = await text();
      log(`  page text after Place Order: ${cut(after)}`);
      said = said || after.includes('Something went wrong') || messages.some((m) => m.text.includes('Something went wrong'));
    } else {
      log('  the page offers no Place Order: the order is sent by request');
      status = (await ctxCall(context, 'POST', '/api/orders', ORDER)).status;
    }
    log(`  address ${where(page)}; orders ${before} -> ${(await myOrders(context)).length}`);
    await picture(page);
    part('the order answers 500', status === 500);
    part('the checkout page shows "Something went wrong"', said);
  });
});
