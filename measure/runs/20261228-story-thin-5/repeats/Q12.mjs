// card: L-698CWD -- walk Q12: the admin deletes a book that is in a cart (b 25, c 16). Base: P7.
import {
  run, log, cut, need, admin, picture, tid, watch, signedPage, add, lines, textOf, where,
} from './q.mjs';

const B = 'b BUG-25-deleted-book-leaves-cart-silently.md';
const C = 'c 16-deleted-book-silent.md';
const WORDS = /removed|deleted|no longer|unavailable|not available|has been/i;

const bookOf = async (context, id) => (await context.request.get(`/api/books/${id}`)).json();

async function cartOf(cart) {
  const s = await signedPage();
  await s.context.request.delete('/api/cart');
  for (const [book, quantity] of cart) await add(s.context, book, quantity);
  await s.page.goto('/cart', { waitUntil: 'networkidle' });
  log(`  cart page before: ${cut(await textOf(tid(s.page, 'cart-page')))}`);
  return s;
}

async function remove(bookId) {
  const r = await (await admin()).call('DELETE', `/api/books/${bookId}`);
  need(r.status === 200, `the admin could not delete book ${bookId} (${r.status})`);
}

// Opens `address` and reads what it says for 6 s.
async function read(page, address, root) {
  await page.goto(address);
  await tid(page, root).waitFor();
  const { messages } = await watch(page, 6);
  const body = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
  const text = await textOf(tid(page, root));
  log(`  ${where(page)}: ${cut(text)}`);
  return { messages, body, text };
}

const silent = (seen, name) => !seen.messages.length && !seen.body.includes(name) && !WORDS.test(seen.text);

await run('Q12', [B, C], async (variant) => {
  await variant([B], 'two books, the admin deletes one, reload the cart', async (part) => {
    const [gone, stays] = [6, 3];
    const { context, page } = await cartOf([[gone, 1], [stays, 1]]);
    const name = (await bookOf(context, gone)).title;
    await remove(gone);
    const seen = await read(page, '/cart', 'cart-page');
    await picture(page);
    const held = await lines(context);
    log(`  cart by the API [book, quantity] ${JSON.stringify(held)}`);
    part('one line gone', JSON.stringify(held) === JSON.stringify([[stays, 1]]));
    part('nothing says which', silent(seen, name));
  });
  await variant([C], 'a never-ordered only book, the admin deletes it, cart and checkout', async (part) => {
    const only = 28;
    const { context, page } = await cartOf([[only, 1]]);
    const name = (await bookOf(context, only)).title;
    await remove(only);
    const cart = await read(page, '/cart', 'cart-page');
    const checkout = await read(page, '/checkout', 'checkout-page');
    const held = await lines(context);
    log(`  cart by the API [book, quantity] ${JSON.stringify(held)}`);
    part('the line is gone', held.length === 0);
    part('nothing says so, on the cart page or at checkout', silent(cart, name) && silent(checkout, name));
  });
});
