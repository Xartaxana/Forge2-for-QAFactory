// card: L-698CWD -- walk Q19: what the checkout page says about the books (d 18). No base.
import {
  run, log, cut, need, picture, tid, signedPage, add, textOf, where,
} from './q.mjs';

const D = 'd BUG-18-checkout-lists-no-books.md';

await run('Q19', [D], async (variant) => {
  await variant([D], 'two books in the cart, checkout open', async (part) => {
    const { context, page } = await signedPage();
    await context.request.delete('/api/cart');
    const names = [];
    for (const [book, quantity] of [[3, 2], [6, 1]]) {
      await add(context, book, quantity);
      names.push((await (await context.request.get(`/api/books/${book}`)).json()).title);
    }
    await page.goto('/cart', { waitUntil: 'networkidle' });
    const cart = await textOf(tid(page, 'cart-page'));
    // The control: the same search finds both titles where they are listed.
    need(names.every((n) => cart.includes(n)), 'control: the cart page does not name both books');
    log(`  control: the cart page names ${names.join(' and ')}`);
    await page.goto('/checkout');
    await tid(page, 'summary-total').waitFor();
    const box = await textOf(tid(page, 'checkout-summary'));
    const body = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
    const named = names.filter((n) => body.includes(n));
    log(`  ${where(page)}: Order Summary "${cut(box)}"`);
    log(`  page text: ${cut(body)}`);
    log(`  books named anywhere on the page: ${JSON.stringify(named)}`);
    await picture(page);
    part('the summary holds only Subtotal, Shipping, Tax, Total',
      /^Order Summary Subtotal \$[\d.]+ Shipping (Free|\$[\d.]+) Tax \$[\d.]+ Total \$[\d.]+$/.test(box));
    part('no book is named', named.length === 0);
  });
});
