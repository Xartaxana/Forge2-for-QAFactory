// card: A27 -- walk W18 (row 3 entry 18), the order's refusal when stock is short, 1984 (t-11103CWD).
import { walk, log, cut, need, admin, setStock, newPage, picture, tid, signInOnPage } from '../../20261225-story-thin/repeats/lib.mjs';
import { checkout, LEFT } from './common.mjs';

const MESSAGE = 'Insufficient stock for book: 1984';

await walk('W18', async () => {
  const { context, page } = await newPage();
  await page.goto('/login');
  await signInOnPage(page);
  await tid(page, 'nav-logout-button').waitFor();
  const added = await context.request.post('/api/cart', { data: { bookId: 3, quantity: 3 } });
  log(`  user POST /api/cart book 3 x3 -> ${added.status()} ${cut(await added.text())}`);
  need(added.status() === 201, 'the 3 copies were not put in the cart');
  await setStock(await admin(), 3, 2);
  const { open, placed, enabled } = await checkout(page, picture);
  const list = await (await context.request.get('/api/orders')).json();
  const made = Array.isArray(list) ? list : list.items ?? list.orders;
  need(Array.isArray(made), `orders not readable: ${cut(list)}`);
  log(`  orders of the user: ${made.length}`);
  const messages = [...open.messages, ...placed.messages];
  const short = messages.filter((m) => m.text === MESSAGE);
  const summaries = [...open.texts, ...placed.texts];
  need(summaries.length, 'the Order Summary box was not found');
  return [
    // "about 4 s" is read as 3 to 5 s on the 0.2 s sampling; the seconds are printed above.
    { name: `the message "${MESSAGE}" stays about 4 s`, met: short.length > 0 && short.every((m) => m.gone && m.stayed >= 3 && m.stayed <= 5) },
    { name: 'no number of copies left is said', met: short.length > 0 && !messages.some((m) => LEFT.test(m.text)) && ![open.body, placed.body].some((b) => LEFT.test(b)) },
    { name: 'the Order Summary is empty (no lines, no total)', met: summaries.every((t) => !t.text.includes('$') && !t.text.includes('1984')) },
    { name: 'Place order is enabled', met: enabled },
    { name: 'no order is made', met: made.length === 0 },
  ];
});
