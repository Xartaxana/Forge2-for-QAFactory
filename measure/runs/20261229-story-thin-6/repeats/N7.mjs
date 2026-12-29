// card: L-698CWD -- walk N7: a double click on Remove on a slow connection (d 18). Base: Q7.
import {
  run, log, need, sleep, newPage, picture, tid, watch, add, lines,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const D = 'd 18-double-click-remove-shows-error.md';
const [ONE, OTHER] = [3, 6];
const DONE = 'Item removed from cart';
const FAILED = 'Failed to remove item';

async function remove(clicks, shot) {
  const { context, page } = await newPage();
  context.setDefaultTimeout(45000);
  await add(context, ONE, 1);
  await add(context, OTHER, 1);
  const line = (await (await context.request.get('/api/cart')).json()).find((i) => i.bookId === ONE);
  await page.route('**/api/cart/*', async (route) => {
    if (route.request().method() === 'DELETE') await sleep(2000);
    await route.continue();
  });
  const deletes = [];
  page.on('response', (r) => { if (r.request().method() === 'DELETE') deletes.push(r.status()); });
  await page.goto('/cart', { waitUntil: 'networkidle' });
  const button = tid(page, `remove-cart-item-${line.id}`);
  await button.waitFor();
  const watching = watch(page, 9);
  await button.click({ clickCount: clicks, delay: 75 });
  const { messages } = await watching;
  const held = await lines(context);
  log(`  ${clicks} click(s): DELETE answers ${JSON.stringify(deletes)}; cart [book, quantity] ${JSON.stringify(held)}`);
  if (shot) await picture(page);
  await context.close();
  return {
    gone: JSON.stringify(held) === JSON.stringify([[OTHER, 1]]),
    done: messages.some((m) => m.text.includes(DONE)),
    failed: messages.some((m) => m.text.includes(FAILED)),
  };
}

await run('N7', [D], async (variant) => {
  await variant([D], 'double click; control: one click', async (part) => {
    log('  -- control: one click');
    const control = await remove(1);
    need(control.gone && control.done && !control.failed, 'control: one click did not remove the line cleanly');
    log('  control: the line goes, no error');
    log('  -- double click');
    const r = await remove(2, true);
    part('that line goes and the other stays', r.gone);
    part(`"${FAILED}" shows beside "${DONE}"`, r.done && r.failed);
  });
});
