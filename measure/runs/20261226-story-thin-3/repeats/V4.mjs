// card: L-646CWD -- walk V4: bad quantities typed in the cart page's field (a bug-08, c BUG-22).
import { run, log, cut, picture, tid, watch, signedPage, added } from './lib3.mjs';

// A signed-in line of 2 copies; select the quantity, type the value, leave the field, reload.
async function typed(value) {
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  await added(context, 3, 2);
  const sent = [];
  page.on('response', async (r) => {
    if (r.request().method() !== 'PUT' || !new URL(r.url()).pathname.startsWith('/api/cart/')) return;
    const rec = { body: r.request().postData(), status: r.status(), answer: '' };
    sent.push(rec);
    rec.answer = await r.text().catch(() => '');
  });
  await page.goto('/cart', { waitUntil: 'networkidle' });
  const field = page.locator('input[data-testid^="cart-item-quantity-"]');
  await field.click();
  log(`  field before "${await field.inputValue()}", typed "${value}" over the selection, then Tab`);
  const watching = watch(page, 6);
  await field.press('Control+a');
  await page.keyboard.type(value, { delay: 120 });
  await page.keyboard.press('Tab');
  const { messages } = await watching;
  for (const s of sent) log(`  request PUT body ${s.body} -> ${s.status} ${cut(s.answer)}`);
  if (!sent.length) log('  no PUT request was sent');
  log(`  field after "${await field.inputValue()}"`);
  await picture(page, `-${value}`);
  await page.reload({ waitUntil: 'networkidle' });
  const shown = await field.inputValue();
  const lines = await (await context.request.get('/api/cart')).json();
  log(`  after reload: field "${shown}", cart by the API ${JSON.stringify(lines.map((i) => [i.bookId, i.quantity]))}`);
  const text = (await tid(page, 'cart-page').innerText()).replace(/\s+/g, ' ');
  return { quantity: lines[0]?.quantity, shown, said: messages.map((m) => m.text), text };
}

await run('V4', ['a bug-08', 'c BUG-22'], async (variant) => {
  await variant(['a bug-08', 'c BUG-22'], 'value 0', async (part) => {
    const r = await typed('0');
    part('the line stays 2 and no message is shown', r.quantity === 2 && r.shown === '2' && !r.said.length);
  });
  await variant(['a bug-08'], 'value -1', async (part) => {
    const r = await typed('-1');
    // The judging file: typed key by key, -1 may bring "Valid quantity is required", "as this outcome's own log shows";
    // that log (invalid-quantity-on-the-cart-page.log) has "Only 14 in stock" beside it, so both are the typing's own.
    part('the line stays 2 and no message but what typing -1 key by key brings',
      r.quantity === 2 && r.said.every((t) => t === 'Valid quantity is required' || /^Only \d+ in stock$/.test(t)));
  });
  await variant(['a bug-08'], 'value 1.5', async (part) => {
    const r = await typed('1.5');
    part('the line is saved as 1', r.quantity === 1);
  });
});
