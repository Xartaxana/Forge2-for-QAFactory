// card: L-698CWD -- walk N4: stock lowered below the 3 copies in the cart, the cart page's words (b 23, c 21, d 16). Base: Q11.
import {
  run, log, cut, need, sleep, newPage, picture, tid, watch, signedPage, add, lines, bossPut, where,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const FILES = [
  'b BUG-23-cart-no-warning-stock-below-quantity.md', 'c BUG-21-cart-no-stock-warning.md', 'd 16-no-low-stock-warning-in-cart.md',
];
const BOOK = 3;
const STOCK_WORDS = /stock|\bleft\b|available|insufficient|sold out|only \d|warning/i;

// The cart page reloaded: its lines of text and the messages of the next 5 s.
async function read(page, open) {
  const watching = watch(page, 5);
  await (open ? page.goto('/cart') : page.reload());
  await page.locator('[data-testid^="cart-item-quantity-"]').first().waitFor();
  await sleep(3000);
  const text = (await tid(page, 'cart-page').innerText()).split('\n').map((l) => l.trim()).filter(Boolean);
  const { messages } = await watching;
  return { text, messages: messages.map((m) => m.text) };
}

async function look(session, part, who, shot) {
  await bossPut(BOOK, { stockQuantity: 10 });
  const { context, page } = await session();
  context.setDefaultTimeout(45000);
  await context.request.delete('/api/cart');
  await add(context, BOOK, 3);
  const base = await read(page, true);
  log(`  ${who}, stock 10: cart page: ${cut(base.text.join(' / '))}`);
  for (const stock of [1, 0]) {
    await bossPut(BOOK, { stockQuantity: stock });
    const r = await read(page, false);
    const changed = r.text.filter((l) => !base.text.includes(l));
    const words = [...r.text, ...r.messages].filter((l) => STOCK_WORDS.test(l));
    log(`  ${who}, stock ${stock}, ${where(page)}: cart page: ${cut(r.text.join(' / '))}`);
    log(`  lines that were not there at stock 10: ${cut(changed)}; words on stock: ${cut(words)}`);
    const held = await lines(context);
    log(`  cart [book, quantity] ${JSON.stringify(held)}`);
    need(held.some(([b, q]) => b === BOOK && q === 3), 'the cart no longer holds the 3 copies');
    part(`${who}, stock ${stock}: no word about stock`, words.length === 0);
    if (shot && stock === 0) await picture(page);
  }
  await context.close();
}

await run('N4', FILES, async (variant) => {
  await variant(FILES, 'guest', async (part) => look(newPage, part, 'guest', true));
  await variant(FILES, 'account', async (part) => look(signedPage, part, 'account'));
});
