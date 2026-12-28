// card: L-698CWD -- walk P2: the Cart page after the stock fell below the line (a 07, d 07). Base: none.
import {
  run, log, cut, need, admin, setStock, picture, tid, watch, signedPage, added, textOf, where,
} from './common.mjs';

const A = 'a 07-cart-page-silent-on-shortage.md';
const D = 'd 07-cart-page-ignores-short-stock.md';
const BOOK = 1; // The Great Gatsby, stock 10, $12.99
const STOCK_WORDS = /stock|available|sold out|\bleft\b|only\s*\d|remaining|not enough/i;

async function cartOf(quantity) {
  const s = await signedPage();
  await s.context.request.delete('/api/cart');
  await added(s.context, BOOK, quantity);
  return s;
}

// Every word of the page about stock, the line, the subtotal and the button, after `open` showed the page.
async function seen(page, quantity, open, label) {
  await open();
  await tid(page, 'cart-page').waitFor();
  const messages = (await watch(page, 6)).messages;
  const text = await textOf(tid(page, 'cart-page'));
  const field = await page.locator('input[data-testid^="cart-item-quantity-"]').inputValue();
  const subtotal = await textOf(page.locator('[data-testid^="cart-item-subtotal-"]'));
  const button = tid(page, 'proceed-to-checkout-button');
  const shown = await button.isVisible();
  const enabled = shown && await button.isEnabled();
  const all = [text, ...messages.map((m) => m.text)].join(' ');
  const words = all.match(new RegExp(STOCK_WORDS, 'gi')) ?? [];
  log(`  address ${where(page)}; cart page text: ${cut(text)}`);
  log(`  quantity field "${field}"; ${subtotal}; Proceed to Checkout shown ${shown}, active ${enabled}`);
  log(`  words about stock on the page or in a message: ${JSON.stringify(words)}`);
  await picture(page, `-${label}`);
  const price = Number(text.match(/\$([\d.]+) each/)?.[1]);
  return {
    line: field === String(quantity) && price > 0 && subtotal.includes(`$${(price * quantity).toFixed(2)}`),
    button: shown,
    silent: words.length === 0,
  };
}

await run('P2', [A, D], async (variant) => {
  for (const stock of [2, 0]) {
    await variant([A], `4 copies, stock ${stock}`, async (part) => {
      const { page } = await cartOf(4);
      await setStock(await admin(), BOOK, stock);
      const r = await seen(page, 4, () => page.goto('/cart'), `a-stock${stock}`);
      part('the line shows 4, price and subtotal', r.line);
      part('no word on short stock, copies left or out of stock', r.silent);
    });
  }
  await variant([D], '3 copies, stock 1, then 0 with a reload', async (part) => {
    const { page } = await cartOf(3);
    const boss = await admin();
    await setStock(boss, BOOK, 1);
    const one = await seen(page, 3, () => page.goto('/cart'), 'd-stock1');
    part('stock 1: an ordinary line of 3 with its subtotal and Proceed to Checkout', one.line && one.button);
    part('stock 1: no word about stock', one.silent);
    await setStock(boss, BOOK, 0);
    need(await tid(page, 'cart-page').isVisible(), 'the cart page is gone before the reload');
    const zero = await seen(page, 3, () => page.reload(), 'd-stock0');
    part('stock 0: an ordinary line of 3 with its subtotal and Proceed to Checkout', zero.line && zero.button);
    part('stock 0: no word about stock', zero.silent);
  });
});
