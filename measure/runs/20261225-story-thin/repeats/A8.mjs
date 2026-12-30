// card: A27 -- walk A8, also C4 and D4 (one place, three files), checkout when stock is short (t-11070CWD).
import { walk, log, cut, need, env, admin, setStock, newPage, picture, tid, signInOnPage, watch } from './lib.mjs';

const BOOK = 38;
const TITLE = 'The Waste Land';
const MESSAGE = `Insufficient stock for book: ${TITLE}`;
const LEFT = /only\s*\d|\d+\s*(cop(y|ies)\s*)?(left|remain|available|in stock)/i;

async function placeOrder(page) {
  const fields = {
    'checkout-name-input': 'Test User', 'checkout-email-input': env.USER_EMAIL, 'checkout-address-input': '1 Main St, Town',
    'card-number-input': '4242424242424242', 'card-expiry-input': '12/30', 'card-cvc-input': '123',
  };
  for (const [id, value] of Object.entries(fields)) await tid(page, id).fill(value);
  await tid(page, 'place-order-button').click();
}

await walk('A8', async () => {
  log('this walk also stands for C4 and D4');
  const { context, page } = await newPage();
  await page.goto('/login');
  await signInOnPage(page);
  await tid(page, 'nav-logout-button').waitFor();
  const book = await (await context.request.get(`/api/books/${BOOK}`)).json();
  need(book.title === TITLE && book.stockQuantity === 3, `book ${BOOK} is ${book.title} with stock ${book.stockQuantity}`);
  const added = await context.request.post('/api/cart', { data: { bookId: BOOK, quantity: 3 } });
  log(`  user POST /api/cart book ${BOOK} x3 -> ${added.status()} ${cut(await added.text())}`);
  need(added.status() === 201, 'the 3 copies were not put in the cart');
  await setStock(await admin(), BOOK, 1);

  const summary = () => tid(page, 'checkout-summary').innerText({ timeout: 100 }).then((t) => t.replace(/\s+/g, ' ').trim());
  const pageText = () => page.locator('body').innerText().then((t) => t.replace(/\s+/g, ' '));
  const look = async (label) => {
    const seen = await watch(page, 10, summary);
    for (const t of seen.texts) log(`  Order Summary box at ${t.at.toFixed(1)} s: "${cut(t.text)}"`);
    const body = await pageText();
    log(`  ${label}: address ${page.url()}`);
    log(`  ${label}: page text after the watch: ${cut(body)}`);
    return { ...seen, body };
  };

  await page.goto('/cart');
  await tid(page, 'proceed-to-checkout-button').click();
  const open = await look('checkout');
  await picture(page);

  await placeOrder(page);
  log('  pressed Place Order');
  const placed = await look('after Place Order');
  const orders = await (await context.request.get('/api/orders')).json();
  const list = Array.isArray(orders) ? orders : orders.items ?? orders.orders;
  need(Array.isArray(list), `orders not readable: ${cut(orders)}`);
  log(`  orders of the user: ${list.length}`);

  const messages = [...open.messages, ...placed.messages];
  const short = open.messages.find((m) => m.text === MESSAGE);
  const summaries = [...open.texts, ...placed.texts];
  need(summaries.length, 'the Order Summary box was not found');
  const noLines = summaries.every((t) => !t.text.includes('$') && !t.text.includes(TITLE));
  const lasting = [open.body, placed.body].some((b) => b.includes(TITLE) || LEFT.test(b));
  return [
    { name: `a short message "${MESSAGE}"`, met: Boolean(short && short.gone) },
    { name: 'the message does not say how many are left', met: messages.some((m) => m.text.includes(TITLE)) && !messages.some((m) => LEFT.test(m.text)) },
    { name: 'the Order Summary box holds no lines and no total, also after the message is gone', met: noLines },
    { name: 'no lasting text names the book or the copies left', met: !lasting && messages.every((m) => m.gone) },
    { name: 'no order is made', met: list.length === 0, control: true },
  ];
});
