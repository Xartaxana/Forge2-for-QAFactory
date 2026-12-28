// card: L-698CWD -- walk P7: the admin deletes one of two books in a cart (a 18). Base: V16.
import {
  run, log, cut, need, admin, picture, tid, watch, newPage, signedPage, added, textOf, where,
} from './common.mjs';

const A = 'a 18-deleted-book-leaves-cart-silently.md';
const WORDS = /removed|deleted|no longer|unavailable|not available|has been/i;
const GONE = 6; // book A: Brave New World, 2 copies
const STAYS = 3; // book B: 1984, 1 copy

async function variantOf(part, label, open) {
  const { context, page } = await open();
  await context.request.delete('/api/cart');
  await added(context, GONE, 2);
  await added(context, STAYS, 1);
  await page.goto('/cart', { waitUntil: 'networkidle' });
  log(`  cart page before: ${cut(await textOf(tid(page, 'cart-page')))}`);
  const r = await (await admin()).call('DELETE', `/api/books/${GONE}`);
  need(r.status === 200, `the admin could not delete book ${GONE} (${r.status})`);
  await page.goto('/cart');
  await tid(page, 'cart-page').waitFor();
  const messages = (await watch(page, 6)).messages;
  const body = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
  const text = await textOf(tid(page, 'cart-page'));
  log(`  cart page after, address ${where(page)}: ${cut(text)}`);
  await picture(page, `-${label}`);
  part('the cart shows B only', text.includes('1984') && text.includes('1 title, 1 copy'));
  part('A is named nowhere and there is no message', !body.includes('Brave New World') && !messages.length && !WORDS.test(text));
}

await run('P7', [A], async (variant) => {
  await variant([A], 'signed-in cart', (p) => variantOf(p, 'signed', signedPage));
  await variant([A], 'guest cart', (p) => variantOf(p, 'guest', async () => {
    const s = await newPage();
    await s.page.goto('/', { waitUntil: 'networkidle' });
    return s;
  }));
});
