// card: L-698CWD -- walk Q17: 0 and 1.5 typed into a cart quantity (c 10, d 20). Base: P3.
import {
  run, log, cut, picture, tid, watch, signedPage, add, lines, textOf,
} from './q.mjs';

const C = 'c 10-cart-quantity-silent-reject.md';
const D = 'd BUG-20-cart-quantity-zero-silently-ignored.md';
const BOOK = 3;

async function lineOf(quantity) {
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  await add(context, BOOK, quantity);
  await page.goto('/cart', { waitUntil: 'networkidle' });
  const sent = [];
  page.on('request', (r) => { if (r.method() === 'PUT') sent.push(r.postData()); });
  return { context, page, sent };
}

// Puts `text` in place of the value, leaves the field, reads; then reloads. `keyed` types it key by key over the
// selection; else it goes in at once, as the walk W2 of this place did: the field saves on each key, another file's bug.
async function type({ context, page, sent }, text, { keyed, shot } = {}) {
  const field = page.locator('input[data-testid^="cart-item-quantity-"]');
  const before = await textOf(tid(page, 'cart-page'));
  await field.click();
  log(`  field before "${await field.inputValue()}", "${text}" ${keyed ? 'typed key by key over the selection' : 'put in at once'}, then Tab`);
  const watching = watch(page, 6);
  sent.length = 0;
  if (keyed) {
    await field.press('Control+a');
    await page.keyboard.type(text);
  } else await field.fill(text);
  await page.keyboard.press('Tab');
  const { messages } = await watching;
  const shown = await field.count() ? await field.inputValue() : 'no field';
  const now = await textOf(tid(page, 'cart-page'));
  log(`  PUT requests ${JSON.stringify(sent)}; field after "${shown}"; page text ${now === before ? 'unchanged' : `changed: ${cut(now)}`}`);
  if (shot) await picture(page);
  await page.reload({ waitUntil: 'networkidle' });
  const held = (await lines(context)).find(([b]) => b === BOOK)?.[1] ?? 0;
  log(`  after reload: field "${await field.count() ? await field.inputValue() : 'no field'}", line in the cart ${held}`);
  return { messages, held, unchanged: now === before };
}

const ignored = (r, quantity) => r.held === quantity && !r.messages.length;

await run('Q17', [C, D], async (variant) => {
  await variant([C], 'c 10: a line of 5, 0 and then 1.5', async (part) => {
    const cart = await lineOf(5);
    const zero = await type(cart, '0', { shot: true });
    part('0: nothing happens, no message', ignored(zero, 5));
    const half = await type(cart, '1.5');
    part('1.5: the line becomes 1, no message', half.held === 1 && !half.messages.length);
    log('  printed only: 1.5 typed key by key on another line of 5');
    await type(await lineOf(5), '1.5', { keyed: true });
  });
  await variant([D], 'd 20: a line of 2, typed 0', async (part) => {
    const r = await type(await lineOf(2), '0', { keyed: true });
    part('nothing happens, no message, the line stays 2', ignored(r, 2) && r.unchanged);
  });
});
