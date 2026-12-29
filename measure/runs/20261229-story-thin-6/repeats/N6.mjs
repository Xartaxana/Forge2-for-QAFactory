// card: L-698CWD -- walk N6: a first visitor adds before the first cart answer has arrived (c 27, d 20). Base: Q7.
import { createRequire } from 'node:module';
import {
  run, log, cut, need, sleep, newPage, picture, tid, watch, lines, where,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const require = createRequire('file:///C:/QAFactory/mybooks-stand/test-automation-framework/package.json');
const C = 'c BUG-27-first-visit-add-lost.md';
const D = 'd 20-first-visit-add-lost.md';
const BOOK = 3;
const WAYS = { 'book page': [`/books/${BOOK}`, 'book-detail-add-to-cart-button'], card: ['/', `add-to-cart-button-${BOOK}`] };

// The server answers the first GET /api/cart at once; the browser receives that answer, cookie included, `held` ms later.
// It is fetched outside the browser's cookie store, so the cookie arrives only with the answer.
async function visit(way, held, shot) {
  const [address, id] = WAYS[way];
  const { context, page } = await newPage();
  context.setDefaultTimeout(45000);
  const anonymous = await require('playwright').request.newContext();
  let first = true;
  let delivered = false;
  if (held) {
    await page.route('**/api/cart', async (route) => {
      if (route.request().method() !== 'GET' || !first) return route.continue();
      first = false;
      const response = await anonymous.fetch(route.request());
      await sleep(held);
      await route.fulfill({ response });
      delivered = true;
      return undefined;
    });
  }
  need((await context.cookies()).length === 0, 'the browser already has cookies');
  await page.goto(address, { waitUntil: held ? 'domcontentloaded' : 'networkidle' });
  await tid(page, id).click();
  if (held) need(!first && !delivered, 'the press did not fall between the first GET /api/cart and its answer');
  const answered = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/cart' && r.request().method() === 'POST', { timeout: 30000 })
    .then((r) => r.status(), () => 'not seen');
  const watching = watch(page, 8);
  const status = await answered;
  const { messages } = await watching;
  if (held) need(delivered, 'the held answer was not delivered');
  await page.goto('/cart');
  await tid(page, 'cart-page').or(tid(page, 'empty-cart-message')).first().waitFor();
  await sleep(2000);
  const cart = await lines(context);
  const text = await page.locator('main').or(page.locator('body')).first().innerText();
  log(`  ${way}, hold ${held} ms: POST /api/cart -> ${status}; ${where(page)}: cart [book, quantity] ${JSON.stringify(cart)}; page: ${cut(text)}`);
  if (shot) await picture(page);
  await anonymous.dispose();
  await context.close();
  return { cart, success: messages.some((m) => /added to cart/i.test(m.text)) };
}

async function walkWay(way, part, shot) {
  log(`  -- control: ${way}, no hold`);
  const control = await visit(way, 0);
  need(control.cart.length === 1, `control: with no hold the cart holds ${control.cart.length} lines`);
  log('  control: the book is in the cart');
  log(`  -- ${way}, first answer held 5 s`);
  const r = await visit(way, 5000, shot);
  part('"Book added to cart" is shown', r.success);
  part('the cart is empty afterwards', r.cart.length === 0);
}

await run('N6', [C, D], async (variant) => {
  await variant([C, D], 'book page', async (part) => walkWay('book page', part, true));
  await variant([D], 'catalog card', async (part) => walkWay('card', part));
});
