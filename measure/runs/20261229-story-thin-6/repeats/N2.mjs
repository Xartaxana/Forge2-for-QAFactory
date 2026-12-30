// card: L-698CWD -- walk N2: a first visit on a slow connection, two books added 0.3 s apart (b 20). Base: Q18.
import {
  run, log, need, sleep, newPage, picture, tid, lines,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const B = 'b BUG-20-first-visit-two-adds-lose-book.md';
const BOOKS = [3, 28];

// `wait` 0: the first press as soon as Home has loaded. `wait` > 0: that many ms after the first GET /api/cart is answered,
// the moment the bug file's own evidence (first-visit-ui.txt) shows; the bug file's steps name no moment.
async function visit(latency, gap, wait, shot) {
  const { context, page } = await newPage();
  context.setDefaultTimeout(45000);
  if (latency) {
    const cdp = await context.newCDPSession(page);
    await cdp.send('Network.enable');
    await cdp.send('Network.emulateNetworkConditions', { offline: false, latency, downloadThroughput: -1, uploadThroughput: -1 });
  }
  const start = Date.now();
  const at = () => ((Date.now() - start) / 1000).toFixed(2);
  const net = [];
  page.on('request', (r) => { if (new URL(r.url()).pathname === '/api/cart') net.push(`${at()} > ${r.method()}`); });
  page.on('response', (r) => { if (new URL(r.url()).pathname === '/api/cart') net.push(`${at()} < ${r.request().method()} ${r.status()}`); });
  need((await context.cookies()).length === 0, 'the browser already has cookies');
  const answered = wait ? page.waitForResponse((r) => new URL(r.url()).pathname === '/api/cart', { timeout: 45000 }) : null;
  await Promise.all([answered, page.goto('/', { waitUntil: latency ? 'load' : 'networkidle' })]);
  if (wait) await sleep(wait);
  await tid(page, `add-to-cart-button-${BOOKS[0]}`).click();
  const first = Date.now();
  await sleep(gap);
  await tid(page, `add-to-cart-button-${BOOKS[1]}`).click();
  log(`  latency ${latency} ms: second press ${((Date.now() - first) / 1000).toFixed(2)} s after the first`);
  let messages = 0;
  for (const until = Date.now() + 6000; Date.now() < until; await sleep(100)) {
    messages = Math.max(messages, await page.locator('[data-sonner-toast]', { hasText: /added to cart/i }).count());
  }
  log(`  /api/cart traffic (s from opening): ${net.join(' | ')}`);
  await page.goto('/cart');
  await tid(page, 'cart-page').or(tid(page, 'empty-cart-message')).first().waitFor();
  await sleep(2000);
  const held = await lines(context);
  const shown = await page.locator('[data-testid^="cart-item-quantity-"]').count();
  log(`  "Book added to cart" messages shown at once ${messages}; cart page lines ${shown}; cart [book, quantity] ${JSON.stringify(held)}`);
  if (shot) await picture(page);
  await context.close();
  return { messages, books: held.length };
}

await run('N2', [B], async (variant) => {
  await variant([B], 'latency 800 ms, 0.3 s apart, three tries at each of two press moments; control no latency, 3 s apart', async (part) => {
    log('  -- control: no latency, 3 s apart');
    const control = await visit(0, 3000, 0);
    need(control.books === 2, `control: with no latency the cart holds ${control.books} books`);
    log('  control: both books are in the cart');
    let lost = 0;
    for (const wait of [0, 500]) {
      for (let i = 1; i <= 3; i += 1) {
        log(`  -- ${wait ? `press ${wait} ms after the first cart answer` : 'press as soon as Home has loaded'}, try ${i}`);
        const r = await visit(800, 300, wait, wait === 500 && i === 3);
        if (r.messages === 2 && r.books === 1) lost += 1;
      }
    }
    log(`  two success messages and one book in ${lost} of 6 tries`);
    part('two success messages, one book (in at least one of 6 tries)', lost > 0);
  });
});
