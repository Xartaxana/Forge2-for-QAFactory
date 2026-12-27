// card: L-646CWD -- walk V17: a double click on Remove of the upper of two lines, about 150 ms between (d BUG-8).
import { run, log, cut, need, newPage, picture, tid, watch, sleep, added, textOf } from './lib3.mjs';

const TRIES = 3;

async function clicks(count) {
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  await added(context, 7, 1);
  await added(context, 13, 2);
  await page.goto('/cart', { waitUntil: 'networkidle' });
  const button = page.locator('[data-testid^="remove-cart-item-"]').first();
  const box = await button.boundingBox();
  need(box, 'the upper Remove button was not found');
  const sent = [];
  page.on('response', (r) => {
    if (r.request().method() === 'DELETE') sent.push(`${new URL(r.url()).pathname} -> ${r.status()}`);
  });
  const watching = watch(page, 5);
  const at = [];
  for (let n = 0; n < count; n += 1) {
    if (n) await sleep(150);
    at.push(performance.now());
    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
  }
  await watching;
  const left = (await (await context.request.get('/api/cart')).json()).map((i) => [i.bookId, i.quantity]);
  if (at.length > 1) log(`  ${Math.round(at[1] - at[0])} ms between the clicks`);
  log(`  clicks ${count}: ${sent.join(', ')}; cart left [book, quantity] ${JSON.stringify(left)}; page: ${cut(await textOf(tid(page, 'cart-page').or(page.locator('main')).first()))}`);
  return { page, left };
}

await run('V17', ['d BUG-8'], async (variant) => {
  await variant(['d BUG-8'], 'double click on the upper Remove', async (part) => {
    const control = await clicks(1);
    need(control.left.length === 1, `control: one click left ${control.left.length} lines, not 1`);
    let hits = 0;
    for (let n = 1; n <= TRIES; n += 1) {
      const r = await clicks(2);
      if (r.left.length === 0) hits += 1;
      if (n === 1) await picture(r.page);
    }
    log(`tries ${TRIES}, hits ${hits}`);
    part('both lines are removed; one click removes one', hits > 0);
  });
});
