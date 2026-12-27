// card: L-646CWD -- walk V8: checkout of a cart above the stock (a bug-19, a bug-20, b BUG-09, c BUG-11, d BUG-13).
import { run, log, cut, need, admin, setStock, picture, tid, watch, signedPage, added, fillCheckout, myOrders } from './lib3.mjs';
import { checkout, LEFT } from '../../20261225-story-thin-2/repeats/common.mjs';

const BOOKS = { 1: 'The Great Gatsby', 2: 'To Kill a Mockingbird', 3: '1984', 6: 'Brave New World' };
const MESSAGE = (book) => `Insufficient stock for book: ${BOOKS[book]}`;

// cart: [book, quantity, stock the admin then sets]; the first is the first short one.
async function prepare(cart) {
  const s = await signedPage();
  await s.context.request.delete('/api/cart');
  for (const [book, quantity] of cart) await added(s.context, book, quantity);
  const boss = await admin();
  for (const [book, , stock] of cart) await setStock(boss, book, stock);
  return s;
}

// Cart, Proceed to Checkout, watch 10 s, fill, Place Order, watch 10 s (the second pass's checkout()).
async function open(cart, label) {
  const { context, page } = await prepare(cart);
  const { open: first, placed, enabled } = await checkout(page, (p) => picture(p, `-${label}`));
  const orders = await myOrders(context);
  const skeletons = await tid(page, 'checkout-summary').locator('.skeleton').count();
  log(`  orders of the user: ${orders.length}; grey placeholders in the Order Summary box: ${skeletons}`);
  const messages = [...first.messages, ...placed.messages];
  const texts = [...first.texts, ...placed.texts];
  need(texts.length, 'the Order Summary box was not found');
  const titles = cart.map(([b]) => BOOKS[b]);
  const named = messages.some((m) => m.text === MESSAGE(cart[0][0]));
  return {
    named,
    noCount: named && !messages.some((m) => LEFT.test(m.text)) && ![first.body, placed.body].some((b) => LEFT.test(b)),
    noOrder: orders.length === 0,
    placeholder: skeletons > 0 && texts.every((t) => !t.text.includes('$')),
    noReason: messages.length > 0 && messages.every((m) => m.gone) && ![first.body, placed.body].some((b) => titles.some((t) => b.includes(t))),
    passing: first.messages.some((m) => m.text === MESSAGE(cart[0][0]) && m.gone),
    onlyFirst: named && !messages.some((m) => titles.slice(1).some((t) => m.text.includes(t))),
    repeats: placed.messages.some((m) => m.text === MESSAGE(cart[0][0])),
    enabled,
  };
}

await run('V8', ['a bug-19', 'a bug-20', 'b BUG-09', 'c BUG-11', 'd BUG-13'], async (variant) => {
  await variant(['a bug-19', 'a bug-20', 'd BUG-13'], '2 copies, stock 1', async (part) => {
    const r = await open([[3, 2, 1]], 'stock1');
    part('"Insufficient stock for book: <title>" with no number, no order', r.named && r.noCount && r.noOrder, ['a bug-19']);
    part('the Order Summary stays a placeholder and after the message fades no text gives the reason', r.placeholder && r.noReason, ['a bug-20']);
    part('a passing message names the book with no count, the Summary stays a placeholder, no order',
      r.passing && r.noCount && r.placeholder && r.noOrder, ['d BUG-13']);
  });
  await variant(['a bug-19', 'd BUG-13'], '2 copies, stock 0', async (part) => {
    const r = await open([[3, 2, 0]], 'stock0');
    part('"Insufficient stock for book: <title>" with no number, no order', r.named && r.noCount && r.noOrder, ['a bug-19']);
    part('a passing message names the book with no count, the Summary stays a placeholder, no order',
      r.passing && r.noCount && r.placeholder && r.noOrder, ['d BUG-13']);
  });
  await variant(['b BUG-09'], '5 and 3 copies, stock 2 and 0', async (part) => {
    const r = await open([[1, 5, 2], [2, 3, 0]], 'two');
    part('the message names only the first short book, with no number left', r.onlyFirst && r.noCount);
    part('after it fades no reason on the page and the Order Summary stays grey', r.noReason && r.placeholder);
    part('Place Order is active and repeats the message; no order', r.enabled && r.repeats && r.noOrder);
  });
  for (const stock of [2, 0]) {
    await variant(['c BUG-11'], `5 copies, stock ${stock}`, async (part) => {
      const r = await open([[6, 5, stock]], `c-stock${stock}`);
      part('a passing message names the book with no count', r.passing && r.noCount);
      part('the Order Summary stays a placeholder; no order', r.placeholder && r.noOrder);
    });
  }
  await variant(['c BUG-11'], 'checkout already open, then the stock lowered to 2', async (part) => {
    const { context, page } = await signedPage();
    await context.request.delete('/api/cart');
    await added(context, 6, 5);
    await page.goto('/cart');
    await tid(page, 'proceed-to-checkout-button').click();
    await tid(page, 'summary-total').waitFor();
    await fillCheckout(page);
    await setStock(await admin(), 6, 2);
    const watching = watch(page, 8);
    await tid(page, 'place-order-button').click();
    const { messages } = await watching;
    const body = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
    log(`  page text after: ${cut(body)}`);
    await picture(page, '-c-open');
    const orders = await myOrders(context);
    log(`  orders of the user: ${orders.length}`);
    part('Place Order gives the message with no count; no order',
      messages.some((m) => m.text === MESSAGE(6)) && !messages.some((m) => LEFT.test(m.text)) && orders.length === 0);
  });
});
