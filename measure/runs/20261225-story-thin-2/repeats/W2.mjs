// card: A27 -- walk W2 (row 3 entry 2), bad values in the cart page's quantity field (t-11103CWD).
import { walk, log, cut, need, newPage, picture, tid, sleep, watch, cartLines } from '../../20261225-story-thin/repeats/lib.mjs';

// One value from a fresh guest cart holding 1984 x1, set in one step (fill), as the outcome did.
async function setField(value, label, shot) {
  const { context, page } = await newPage();
  const added = await context.request.post('/api/cart', { data: { bookId: 3, quantity: 1 } });
  need(added.status() === 201, `the add of 1984 answered ${added.status()}`);
  const sent = [];
  page.on('response', async (r) => {
    if (r.request().method() !== 'PUT' || !new URL(r.url()).pathname.startsWith('/api/cart/')) return;
    const rec = { body: r.request().postData(), status: r.status(), answer: '' };
    sent.push(rec);
    rec.answer = await r.text().catch(() => '');
  });
  await page.goto('/cart', { waitUntil: 'networkidle' });
  const field = page.locator('input[data-testid^="cart-item-quantity-"]');
  await field.waitFor();
  log(`${label}: field before "${await field.inputValue()}", set to "${value}"`);
  const watching = watch(page, 8);
  await field.fill(value);
  if (shot) { await sleep(700); await picture(page); }
  const { messages } = await watching;
  for (const s of sent) log(`  request PUT body ${s.body} -> ${s.status} ${cut(s.answer)}`);
  if (!sent.length) log('  no PUT request was sent');
  const lines = await cartLines({ call: async () => {
    const r = await context.request.get('/api/cart');
    return { status: r.status(), body: await r.json() };
  } });
  const text = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
  const words = text.match(/[^.]{0,40}(required|must be|invalid|valid quantity)[^.]{0,40}/i)?.[0];
  log(`  after: field "${await field.inputValue()}", cart by the API ${JSON.stringify(lines)}, validation words in the page text: ${words ?? 'none'}`);
  await context.close();
  return { sent, quantity: lines[0]?.[1], silent: !messages.length && !words };
}

await walk('W2', async () => {
  const zero = await setField('0', 'value 0');
  const minus = await setField('-2', 'value -2');
  const half = await setField('2.5', 'value 2.5');
  log('the erasing part, by itself:');
  const erased = await setField('', 'erasing', true);
  return [
    { name: '0 changes nothing and shows no message', met: zero.quantity === 1 && zero.silent },
    { name: '-2 changes nothing and shows no message', met: minus.quantity === 1 && minus.silent },
    { name: '2.5 is stored as 2 with no message', met: half.quantity === 2 && half.silent },
    { name: 'erasing sends {"quantity":null}', met: erased.sent.some((s) => s.body === '{"quantity":null}') },
    { name: 'erasing gets 400', met: erased.sent.some((s) => s.status === 400) },
    { name: 'erasing shows no message', met: erased.silent },
  ];
});
