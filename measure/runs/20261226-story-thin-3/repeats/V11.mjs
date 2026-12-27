// card: L-646CWD -- walk V11: the order is placed at a sum other than the one on the checkout screen (c BUG-2, d BUG-2).
import { run, log, need, admin, picture, tid, watch, signedPage, added, fillCheckout, myOrders, textOf } from './lib3.mjs';

const FILES = ['c BUG-2', 'd BUG-2'];

async function variantOf(part, label, books, change) {
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  for (const book of books) await added(context, book, 1);
  await page.goto('/cart');
  await tid(page, 'proceed-to-checkout-button').click();
  await tid(page, 'summary-total').waitFor();
  await fillCheckout(page);
  const shown = await textOf(tid(page, 'summary-total'));
  log(`  Total on screen: ${shown}`);
  await picture(page, `-${label}-before`);
  await change(context);
  log(`  Total on screen just before the press, no reload: ${await textOf(tid(page, 'summary-total'))}`);
  const watching = watch(page, 8);
  await tid(page, 'place-order-button').click();
  const { messages } = await watching;
  const orders = await myOrders(context);
  need(orders.length <= 1, `more than one order: ${orders.length}`);
  const charged = orders[0]?.totalAmount;
  log(`  address ${page.url()}; orders ${orders.length}, status ${orders[0]?.status}, charged ${charged}`);
  await picture(page, `-${label}-after`);
  part('the order is placed and charged at a sum other than the one on screen',
    charged !== undefined && Math.abs(Number(charged) - Number(shown.replace(/[^0-9.]/g, ''))) > 0.001);
  part('the only message is the success one', messages.length > 0 && messages.every((m) => /^Order placed successfully!( Order ID: \d+)?$/.test(m.text)));
}

async function bossCall(method, url, body) {
  const r = await (await admin()).call(method, url, { body });
  need(r.status === 200, `the admin ${method} ${url} answered ${r.status}`);
}

await run('V11', FILES, async (variant) => {
  await variant(FILES, 'price raised', (part) => variantOf(part, 'price', [3], () => bossCall('PUT', '/api/books/3', { price: 40 })));
  await variant(FILES, 'another tab adds a book', (part) => variantOf(part, 'tab', [3], async (context) => {
    const tab = await context.newPage();
    await tab.goto('/books/6', { waitUntil: 'networkidle' });
    const answer = tab.waitForResponse((r) => new URL(r.url()).pathname === '/api/cart' && r.request().method() === 'POST');
    await tid(tab, 'book-detail-add-to-cart-button').click();
    log(`  another tab added book 6 -> ${(await answer).status()}`);
    await tab.close();
  }));
  await variant(FILES, 'one of two books deleted', (part) => variantOf(part, 'deleted', [3, 6], () => bossCall('DELETE', '/api/books/6')));
});
