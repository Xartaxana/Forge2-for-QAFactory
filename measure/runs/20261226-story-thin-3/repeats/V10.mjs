// card: L-646CWD -- walk V10: 1 copy in the cart, a double click on the book page's Add to Cart (b BUG-13).
import { run, log, newPage, picture, tid, watch, added } from './lib3.mjs';

const TRIES = 3;

await run('V10', ['b BUG-13'], async (variant) => {
  await variant(['b BUG-13'], 'book page double click', async (part) => {
    let hits = 0;
    for (let n = 1; n <= TRIES; n += 1) {
      const { context, page } = await newPage();
      await page.goto('/books/3', { waitUntil: 'networkidle' });
      await added(context, 3, 1);
      const statuses = [];
      page.on('response', (r) => {
        if (new URL(r.url()).pathname === '/api/cart' && r.request().method() === 'POST') statuses.push(r.status());
      });
      await page.reload({ waitUntil: 'networkidle' });
      const watching = watch(page, 6);
      await tid(page, 'book-detail-add-to-cart-button').dblclick();
      if (n === 1) { await page.waitForTimeout(800); await picture(page); }
      const { messages } = await watching;
      const lines = (await (await context.request.get('/api/cart')).json()).map((i) => [i.bookId, i.quantity]);
      const success = messages.filter((m) => m.text === 'Book added to cart').length;
      const hit = JSON.stringify(lines) === '[[3,2]]' && success === 1 && messages.length === 1;
      if (hit) hits += 1;
      log(`  try ${n}: answers ${statuses.join(' ')}, cart ${JSON.stringify(lines)}, success messages ${success}${hit ? '  HIT' : ''}`);
    }
    log(`tries ${TRIES}, hits ${hits}`);
    part('2 copies and one success message', hits > 0);
  });
});
