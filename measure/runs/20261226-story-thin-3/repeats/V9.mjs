// card: L-646CWD -- walk V9: a double click with no pause on a card's Add to Cart (a bug-21).
import { run, log, newPage, picture, tid, watch } from './lib3.mjs';

const TRIES = 3;

await run('V9', ['a bug-21'], async (variant) => {
  await variant(['a bug-21'], 'card double click', async (part) => {
    let hits = 0;
    for (let n = 1; n <= TRIES; n += 1) {
      const { context, page } = await newPage(); // signed out, empty cart
      const statuses = [];
      page.on('response', (r) => {
        if (new URL(r.url()).pathname === '/api/cart' && r.request().method() === 'POST') statuses.push(r.status());
      });
      await page.goto('/', { waitUntil: 'networkidle' });
      const watching = watch(page, 6, () => page.locator('[data-sonner-toast]').evaluateAll(
        (els) => els.map((e) => `${e.getAttribute('data-type')}: ${e.innerText.replace(/\s+/g, ' ')}`).sort().join(' + ')));
      await tid(page, 'add-to-cart-button-3').dblclick();
      if (n === 1) { await page.waitForTimeout(800); await picture(page); }
      const { messages, texts } = await watching;
      for (const t of texts) log(`  messages on screen at ${t.at.toFixed(1)} s: ${t.text || '(none)'}`);
      const lines = (await (await context.request.get('/api/cart')).json()).map((i) => [i.bookId, i.quantity]);
      const together = texts.some((t) => t.text.includes('Book added to cart') && /error: Already exists/.test(t.text));
      const hit = together && String([...statuses].sort()) === '201,409' && JSON.stringify(lines) === '[[3,1]]';
      if (hit) hits += 1;
      log(`  try ${n}: answers ${statuses.join(' ')}, cart ${JSON.stringify(lines)}, ${messages.length} messages${hit ? '  HIT' : ''}`);
    }
    log(`tries ${TRIES}, hits ${hits}`);
    part('"Book added to cart" and a red "Already exists" together, answers 201 and 409, 1 copy', hits > 0);
  });
});
