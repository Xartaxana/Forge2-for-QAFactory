// card: L-646CWD -- walk V16: the admin deletes one of two books in a cart (c BUG-21, d BUG-12).
import {
  run, log, cut, need, admin, picture, tid, watch, signedPage, added, fillCheckout, myOrders, textOf, where,
} from './lib3.mjs';

const FILES = ['c BUG-21', 'd BUG-12'];
const WORDS = /removed|deleted|no longer|unavailable|not available|has been/i;

await run('V16', FILES, async (variant) => {
  await variant(FILES, 'one of two books deleted', async (part) => {
    const { context, page } = await signedPage();
    await context.request.delete('/api/cart');
    await added(context, 3, 1);
    await added(context, 6, 1);
    await page.goto('/cart', { waitUntil: 'networkidle' });
    log(`  cart page before: ${cut(await textOf(tid(page, 'cart-page')))}`);
    const gone = await (await admin()).call('DELETE', '/api/books/6');
    need(gone.status === 200, `the admin could not delete book 6 (${gone.status})`);

    await page.reload();
    await tid(page, 'cart-page').waitFor();
    const onCart = (await watch(page, 6)).messages;
    const cartText = await textOf(tid(page, 'cart-page'));
    log(`  cart page after, address ${where(page)}: ${cut(cartText)}`);
    await picture(page);
    part('the deleted line is gone, the other stays', !cartText.includes('Brave New World') && cartText.includes('1984'));
    part('no message on the cart page', !onCart.length && !WORDS.test(cartText));

    await tid(page, 'proceed-to-checkout-button').click();
    await tid(page, 'summary-total').waitFor();
    const atCheckout = (await watch(page, 6)).messages;
    const text = await textOf(tid(page, 'checkout-page'));
    log(`  checkout: ${cut(text)}`);
    await picture(page, '-checkout');
    part('no message at checkout', !atCheckout.length && !WORDS.test(text));
    await fillCheckout(page);
    const watching = watch(page, 8);
    await tid(page, 'place-order-button').click();
    const placed = (await watching).messages;
    const orders = await myOrders(context);
    log(`  orders ${orders.length}: ${cut(orders[0])}`);
    part('the rest is ordered, with no message of the removal', orders.length === 1 && !placed.some((m) => WORDS.test(m.text)));
  });
});
