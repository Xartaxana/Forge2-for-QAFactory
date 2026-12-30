// card: L-698CWD -- walk Q14: Standard shipping at exactly $50.00 (b 27). No base.
import {
  run, log, cut, need, bossPut, picture, tid, signedPage, add, textOf, where,
} from './q.mjs';

const B = 'b BUG-27-free-shipping-at-exactly-50.md';
const BOOK = 1;
const PROMISE = 'Free over $50.00';

// One copy of the book at `price`, checkout open with its default method (Standard).
async function checkoutAt(price) {
  await bossPut(BOOK, { price });
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  await add(context, BOOK, 1);
  await page.goto('/checkout');
  await tid(page, 'summary-total').waitFor();
  const seen = {
    subtotal: await textOf(tid(page, 'summary-subtotal')),
    shipping: await textOf(tid(page, 'summary-shipping')),
    total: await textOf(tid(page, 'summary-total')),
    promise: (await page.locator('body').innerText()).includes(PROMISE),
  };
  log(`  price ${price}, ${where(page)}: Subtotal ${seen.subtotal}, Shipping ${seen.shipping}, Total ${seen.total}, "${PROMISE}" on the page ${seen.promise}`);
  return { context, page, ...seen };
}

await run('Q14', [B], async (variant) => {
  await variant([B], 'exactly 50.00, controls 49.99 and 50.01', async (part) => {
    const under = await checkoutAt(49.99);
    need(under.shipping === '$4.99', `control: at 49.99 shipping is ${under.shipping}`);
    const over = await checkoutAt(50.01);
    need(over.shipping === 'Free', `control: at 50.01 shipping is ${over.shipping}`);
    const exact = await checkoutAt(50);
    log(`  the shipping choice as the page shows it: ${cut(await textOf(tid(exact.page, 'checkout-form')))}`);
    await picture(exact.page);
    part('"Shipping Free" at exactly $50.00', exact.subtotal === '$50.00' && exact.shipping === 'Free');
    part('total $54.00', exact.total === '$54.00');
    part(`beside "${PROMISE}"`, exact.promise);

    log('  printed only, the file\'s "Also": a $55.00 cart with SAVE5');
    await bossPut(BOOK, { price: 55 });
    const r = await exact.context.request.post('/api/checkout/quote', { data: { shippingMethod: 'STANDARD', promoCode: 'SAVE5' } });
    log(`  POST /api/checkout/quote SAVE5 -> ${r.status()} ${cut(await r.text())}`);
  });
});
