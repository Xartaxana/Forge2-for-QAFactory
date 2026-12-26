// card: A27 -- walk W10 (row 3 entry 10), the order's refusal when stock is short, Moby-Dick (t-11103CWD).
import { walk, log, cut, need, admin, setStock, newPage, picture, tid, signInOnPage } from '../../20261225-story-thin/repeats/lib.mjs';
import { checkout, LEFT } from './common.mjs';

const MESSAGE = 'Insufficient stock for book: Moby-Dick';

await walk('W10', async () => {
  const { context, page } = await newPage();
  await page.goto('/login');
  await signInOnPage(page);
  await tid(page, 'nav-logout-button').waitFor();
  const book = await (await context.request.get('/api/books/7')).json();
  need(book.title === 'Moby-Dick' && book.stockQuantity === 4, `book 7 is ${book.title} with stock ${book.stockQuantity}`);
  const added = await context.request.post('/api/cart', { data: { bookId: 7, quantity: 4 } });
  log(`  user POST /api/cart book 7 x4 -> ${added.status()} ${cut(await added.text())}`);
  need(added.status() === 201, 'the 4 copies were not put in the cart');
  await setStock(await admin(), 7, 2);
  const { open, placed } = await checkout(page, picture);
  const list = await (await context.request.get('/api/orders')).json();
  log(`  orders of the user: ${cut(list)}`);
  const messages = [...open.messages, ...placed.messages];
  const shown = messages.some((m) => m.text === MESSAGE);
  return [
    { name: `the message "${MESSAGE}"`, met: shown },
    { name: 'no number of copies left is said', met: shown && !messages.some((m) => LEFT.test(m.text)) && ![open.body, placed.body].some((b) => LEFT.test(b)) },
  ];
});
