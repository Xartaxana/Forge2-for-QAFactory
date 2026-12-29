// card: L-698CWD -- walk Q7: Move to cart pressed twice (b 16, c 19, d 25). No base.
import { run, log, need, sleep, newPage, picture, tid, signedPage, lines, ctxCall } from './q.mjs';

const B = 'b BUG-16-wishlist-move-adds-two.md';
const C = 'c 19-wishlist-double-click-two-copies.md';
const D = 'd BUG-25-double-press-move-to-cart-adds-two.md';
const BOOK = 3;

// One saved book, an empty cart; the add request held `delay` ms; two presses `gap` ms apart.
async function press(delay, gap, shot) {
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  const saved = await ctxCall(context, 'POST', '/api/wishlist', { bookId: BOOK });
  need(saved.status === 201 || saved.status === 200, `the book could not be saved (${saved.status})`);
  if (delay) {
    await page.route('**/api/cart', async (route) => {
      if (route.request().method() === 'POST') await sleep(delay);
      await route.continue();
    });
  }
  await page.goto('/wishlist');
  const button = tid(page, `wishlist-move-${BOOK}`);
  await button.waitFor();
  let adds = 0;
  page.on('request', (r) => { if (r.method() === 'POST' && new URL(r.url()).pathname === '/api/cart') adds += 1; });
  await button.click();
  await sleep(gap);
  const there = await button.count() > 0;
  const enabled = there && await button.isEnabled();
  log(`  delay ${delay} ms, ${gap} ms after the first press: button there ${there}, enabled ${enabled}`);
  // A button that is gone or disabled takes no second press: that is an outcome, not a failure of the walk.
  const second = enabled && await button.click({ timeout: 500 }).then(() => true, () => false);
  let notices = 0;
  for (const until = Date.now() + delay + 4000; Date.now() < until; await sleep(100)) {
    notices = Math.max(notices, await page.locator('[data-sonner-toast]', { hasText: 'Moved to cart' }).count());
  }
  const held = await lines(context);
  const copies = held.find(([b]) => b === BOOK)?.[1] ?? 0;
  log(`  second press made ${Boolean(second)}; add requests ${adds}; "Moved to cart" messages shown at once ${notices}; cart ${JSON.stringify(held)}`);
  if (shot) await picture(page);
  await context.close();
  return { enabled, second: Boolean(second), copies, notices };
}

async function control(gap) {
  const r = await press(0, gap);
  need(r.copies === 1, `control: with no delay, presses ${gap} ms apart, the cart holds ${r.copies} copies`);
  log(`  control: no delay, presses ${gap} ms apart -> 1 copy`);
}

const two = (r) => r.copies === 2 && r.notices === 2;

await run('Q7', [B, C, D], async (variant) => {
  await variant([B], 'b 16: add delayed 3 s', async (part) => {
    await control(500);
    const r = await press(3000, 500);
    part('the button stays enabled and two copies are in the cart', r.enabled && r.copies === 2);
  });
  await variant([C], 'c 19: add slowed by 400 ms, a short pause', async (part) => {
    await control(150);
    part('400 ms: two copies, two "Moved to cart"', two(await press(400, 150, true)));
  });
  await variant([D], 'd 25: 400 ms delay, clicks 100 and 200 ms apart', async (part) => {
    for (const gap of [100, 200]) {
      await control(gap);
      part(`clicks ${gap} ms apart: two copies, two "Moved to cart"`, two(await press(400, gap)));
    }
  });
});
