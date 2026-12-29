// card: L-698CWD -- walk Q11: stock below the cart line at checkout (b 23, b 24, c 15, d 09, d 17). Base: A8, W10, W18.
import {
  run, log, cut, need, sleep, admin, setStock, picture, tid, watch, signedPage, add, fillCheckout, myOrders, where,
} from './q.mjs';
import { LEFT } from '../../20261225-story-thin-2/repeats/common.mjs';

const B23 = 'b BUG-23-refusal-does-not-say-how-many-left.md';
const B24 = 'b BUG-24-refused-checkout-summary-blank.md';
const C15 = 'c 15-short-stock-no-count.md';
const D09 = 'd BUG-09-checkout-refusal-omits-books-and-counts.md';
const D17 = 'd BUG-17-checkout-summary-stays-loading.md';
const A = 3; // 1984
const B = 6; // Brave New World
const REFUSAL = 'Insufficient stock for book:';
const LOAD_WORDS = /could ?n.t|could not|unable|failed|try again|not be loaded/i;

const flat = (s) => s.replace(/\s+/g, ' ').trim();
const title = async (context, id) => (await (await context.request.get(`/api/books/${id}`)).json()).title;
const box = (page) => tid(page, 'checkout-summary').innerText({ timeout: 100 }).then(flat);

async function prepare(cart, stocks) {
  const s = await signedPage();
  await s.context.request.delete('/api/cart');
  for (const [book, quantity] of cart) await add(s.context, book, quantity);
  const boss = await admin();
  for (const [book, stock] of stocks) await setStock(boss, book, stock);
  return s;
}

async function snap(page, second) {
  const s = {
    summary: flat(await tid(page, 'checkout-summary').innerText()),
    bars: await page.locator('[data-testid="checkout-summary"] .skeleton').count(),
    enabled: await tid(page, 'place-order-button').isEnabled(),
    toasts: (await page.locator('[data-sonner-toast]').allInnerTexts()).map(flat),
    body: flat(await page.locator('body').innerText()),
  };
  log(`  at ${second} s, ${where(page)}: Order Summary "${cut(s.summary)}", loading bars ${s.bars}, Place Order enabled ${s.enabled}, messages now ${JSON.stringify(s.toasts)}`);
  log(`  at ${second} s, page text: ${cut(s.body)}`);
  return s;
}

// `action` opens the page or presses the button; the page is read 5 and 10 s after it.
async function after(page, action) {
  const watching = watch(page, 12, () => box(page));
  await action();
  const start = Date.now();
  await sleep(5000);
  const five = await snap(page, 5);
  await sleep(10000 - (Date.now() - start));
  const ten = await snap(page, 10);
  const { messages } = await watching;
  return { five, ten, messages };
}

// The sum is not there, nothing but the heading is written and the bars stay.
const stillLoading = (s) => s.bars > 0 && s.summary === 'Order Summary' && s.enabled;
const noNumber = (messages, bodies) => !messages.some((m) => LEFT.test(m.text)) && !bodies.some((b) => LEFT.test(b));

await run('Q11', [B23, B24, C15, D09, D17], async (variant) => {
  await variant([B23, B24, D17], '5 copies, stock 2, open checkout, read after 5 and 10 s', async (part) => {
    const { context, page } = await prepare([[A, 5]], [[A, 2]]);
    const name = await title(context, A);
    const { five, ten, messages } = await after(page, () => page.goto('/checkout'));
    await picture(page);
    const told = messages.filter((m) => m.text === `${REFUSAL} ${name}`);
    part('"Insufficient stock for book: <title>", no number left',
      told.length > 0 && noNumber(messages, [five.body, ten.body]), [B23]);
    part('at 5 s "Order Summary" with nothing under it, the message gone, no text that it could not be loaded',
      told.length > 0 && five.summary === 'Order Summary' && !five.toasts.length && !LOAD_WORDS.test(five.body), [B24]);
    part('a quantity above stock: at 10 s grey loading bars, no sum, no words, Place Order enabled', stillLoading(ten), [D17]);
  });
  await variant([D17], 'the quote request answers 500, open checkout, wait 10 s', async (part) => {
    const { page } = await prepare([[A, 1]], []);
    let hits = 0;
    await page.route('**/api/checkout/quote', (route) => {
      hits += 1;
      return route.fulfill({ status: 500, contentType: 'application/json', body: '{"error":"Internal server error","code":"INTERNAL_ERROR"}' });
    });
    const { ten } = await after(page, () => page.goto('/checkout'));
    need(hits > 0, 'the page sent no quote request');
    part('a failed quote: at 10 s grey loading bars, no sum, no words, Place Order enabled', stillLoading(ten));
  });
  await variant([C15], '3 copies, stock 2, open checkout, Place Order', async (part) => {
    const { context, page } = await prepare([[A, 3]], [[A, 2]]);
    const name = await title(context, A);
    const before = (await myOrders(context)).length;
    await page.goto('/checkout');
    await tid(page, 'place-order-button').waitFor();
    await sleep(6000); // the refusal of the opening has left, so the one read below answers the press
    await fillCheckout(page);
    const { five, ten, messages } = await after(page, () => tid(page, 'place-order-button').click());
    const orders = (await myOrders(context)).length - before;
    log(`  new orders: ${orders}`);
    part('"Insufficient stock for book: <title>" after the press, no number left',
      messages.some((m) => m.text === `${REFUSAL} ${name}`) && noNumber(messages, [five.body, ten.body]));
    part('no order', orders === 0);
  });
  await variant([D09], 'two books x5, stock 2 and 0, Cart, Proceed to Checkout', async (part) => {
    const { context, page } = await prepare([[A, 5], [B, 5]], [[A, 2], [B, 0]]);
    const [first, second] = [await title(context, A), await title(context, B)];
    await page.goto('/cart');
    await tid(page, 'proceed-to-checkout-button').waitFor();
    const { five, ten, messages } = await after(page, () => tid(page, 'proceed-to-checkout-button').click());
    const texts = [...messages.map((m) => m.text), five.body, ten.body];
    part(`only the first short book (${first}) is named, not ${second}`,
      messages.some((m) => m.text === `${REFUSAL} ${first}`) && !texts.some((t) => t.includes(second)));
    part('no number left', messages.length > 0 && noNumber(messages, [five.body, ten.body]));
  });
});
