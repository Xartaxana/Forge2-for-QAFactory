// card: L-698CWD -- walk N5: /checkout with one book priced 100000 (c 17, d 21). Base: Q9.
import {
  run, log, cut, need, sleep, picture, tid, signedPage, add, bossPut, where,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const FILES = ['c BUG-17-checkout-crash-large-total.md', 'd 21-checkout-crashes-above-100000.md'];
const BOOK = 20;

async function open(price, shot) {
  await bossPut(BOOK, { price });
  const { context, page } = await signedPage();
  context.setDefaultTimeout(45000);
  await context.request.delete('/api/cart');
  await add(context, BOOK, 1);
  const errors = [];
  page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text()); });
  page.on('pageerror', (e) => errors.push(`${e.name}: ${e.message}`));
  const quote = [];
  page.on('response', (r) => { if (new URL(r.url()).pathname === '/api/checkout/quote') quote.push(r.status()); });
  await page.goto('/checkout');
  await tid(page, 'place-order-button').or(tid(page, 'error-page')).first().waitFor();
  await sleep(4000);
  const text = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
  const form = await tid(page, 'place-order-button').isVisible();
  log(`  price ${price}, ${where(page)}: quote ${JSON.stringify(quote)}, Place Order shown ${form}`);
  log(`  page text: ${cut(text)}`);
  if (!errors.length) log('  console: no error');
  for (const e of [...new Set(errors)]) log(`  console error: ${cut(e)}`);
  if (shot) await picture(page);
  await context.close();
  return { text, form, errors };
}

// The control is d 21's own, 9999. At 99999, the walk list's first control, the page breaks too: with tax the total is
// over 100000 (seen on the unseeded build).
await run('N5', FILES, async (variant) => {
  for (const price of [9999]) {
    await variant(FILES, `price 100000; control ${price}`, async (part) => {
      log(`  -- control: price ${price}`);
      const control = await open(price);
      need(control.form && !control.text.includes('Something went wrong'), `control: price ${price} does not render /checkout either`);
      log(`  control: at ${price} the checkout page renders`);
      log('  -- price 100000');
      const r = await open(100000, price === 9999);
      part('the whole page is "Something went wrong"', !r.form && r.text.includes('Something went wrong'));
      part('console "RangeError: Amount is too large"', r.errors.some((e) => e.includes('RangeError: Amount is too large')));
    });
  }
});
