// card: L-698CWD -- walk P3: the cart quantity of a line of 4 replaced by 0 (a 09). Base: V4.
import { run, log, cut, picture, tid, watch, signedPage, added, textOf } from './common.mjs';

const A = 'a 09-cart-quantity-zero-silent.md';

await run('P3', [A], async (variant) => {
  await variant([A], 'line of 4, typed 0', async (part) => {
    const { context, page } = await signedPage();
    await context.request.delete('/api/cart');
    await added(context, 3, 4);
    const sent = [];
    page.on('request', (r) => { if (r.method() === 'PUT') sent.push(r.postData()); });
    await page.goto('/cart', { waitUntil: 'networkidle' });
    const field = page.locator('input[data-testid^="cart-item-quantity-"]');
    const textBefore = await textOf(tid(page, 'cart-page'));
    await field.click();
    log(`  field before "${await field.inputValue()}", typed "0" over the selection, then Tab`);
    const watching = watch(page, 6);
    await field.press('Control+a');
    await page.keyboard.type('0');
    await page.keyboard.press('Tab');
    const { messages } = await watching;
    const after = await field.inputValue();
    const textAfter = await textOf(tid(page, 'cart-page'));
    log(`  PUT requests: ${JSON.stringify(sent)}; field after "${after}"`);
    log(`  page text ${textAfter === textBefore ? 'unchanged' : `changed: ${cut(textAfter)}`}`);
    await picture(page);
    await page.reload({ waitUntil: 'networkidle' });
    const reloaded = await field.inputValue();
    const lines = await (await context.request.get('/api/cart')).json();
    log(`  after reload: field "${reloaded}", cart by the API ${JSON.stringify(lines.map((i) => [i.bookId, i.quantity]))}`);
    part('the old number 4 returns, after the reload too', after === '4' && reloaded === '4' && lines[0]?.quantity === 4);
    part('no message', !messages.length && textAfter === textBefore);
  });
});
