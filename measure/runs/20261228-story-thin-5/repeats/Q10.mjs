// card: L-698CWD -- walk Q10: a cart line above 999 copies (b 21, c 05, d 11). Base: A20, W5.
import {
  run, log, need, sleep, newPage, picture, tid, watch, signedPage, add, lines, ctxCall, bossPut, where,
} from './q.mjs';

const B = 'b BUG-21-line-above-999-stuck.md';
const C = 'c 05-line-exceeds-999.md';
const D = 'd BUG-11-cart-line-passes-999.md';
const BOOK = 3; // on the first page of the catalog
const WAYS = ['card', 'book page', 'Move to cart'];

const quantity = async (context) => (await lines(context)).find(([b]) => b === BOOK)?.[1] ?? 0;

async function setLine(context, to) {
  const item = (await (await context.request.get('/api/cart')).json()).find((i) => i.bookId === BOOK);
  if (item) {
    const r = await ctxCall(context, 'PUT', `/api/cart/${item.id}`, { quantity: to });
    need(r.status === 200, `the line could not be set to ${to} (${r.status})`);
  } else await add(context, BOOK, to);
}

// One press of the way's own button; returns what was answered, said and held afterwards.
async function press(context, page, way) {
  let button;
  if (way === 'card') {
    await page.goto('/', { waitUntil: 'networkidle' });
    button = tid(page, `add-to-cart-button-${BOOK}`);
  } else if (way === 'book page') {
    await page.goto(`/books/${BOOK}`, { waitUntil: 'networkidle' });
    button = tid(page, 'book-detail-add-to-cart-button');
  } else {
    const saved = await ctxCall(context, 'POST', '/api/wishlist', { bookId: BOOK });
    need(saved.status === 201 || saved.status === 200, `the book could not be saved (${saved.status})`);
    await page.goto('/wishlist', { waitUntil: 'networkidle' });
    button = tid(page, `wishlist-move-${BOOK}`);
  }
  const answered = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/cart' && r.request().method() === 'POST', { timeout: 5000 })
    .then((r) => r.status(), () => 'not sent');
  const watching = watch(page, 4);
  // A build that holds the limit may show a button that takes no press: an outcome, not a failure of the walk.
  await button.click({ timeout: 3000 }).catch(() => log(`  ${way}: the button took no press`));
  const status = await answered;
  const { messages } = await watching;
  const held = await quantity(context);
  log(`  ${way}: POST /api/cart -> ${status}; line holds ${held}`);
  return { status, held, success: messages.some((m) => /added to cart|moved to cart/i.test(m.text)) };
}

async function open(session) {
  await bossPut(BOOK, { stockQuantity: 2000 });
  const { context, page } = await session();
  await context.request.delete('/api/cart');
  return { context, page };
}

await run('Q10', [B, C, D], async (variant) => {
  await variant([B], 'b 21: stock 5000, 999 twice, the down arrow on the cart page', async (part) => {
    await bossPut(BOOK, { stockQuantity: 5000 });
    const { context, page } = await newPage();
    await add(context, BOOK, 999);
    const second = await ctxCall(context, 'POST', '/api/cart', { bookId: BOOK, quantity: 999 });
    const held = await quantity(context);
    log(`  line holds ${held}`);
    part('the second add answers 201 and the line is 1998', second.status === 201 && held === 1998);
    await page.goto('/cart');
    const item = (await (await context.request.get('/api/cart')).json()).find((i) => i.bookId === BOOK);
    const input = tid(page, `cart-item-quantity-${item.id}`);
    await input.waitFor();
    const watching = watch(page, 5);
    await input.press('ArrowDown');
    const { messages } = await watching;
    await sleep(500);
    const after = await quantity(context);
    const shown = await input.inputValue();
    log(`  ${where(page)}: down arrow -> field ${shown}, line holds ${after}`);
    await picture(page);
    part('the down arrow gives "Quantity must be at most 999" and the line stays 1998',
      messages.some((m) => m.text.includes('Quantity must be at most 999')) && after === 1998);
  });
  await variant([C], 'c 05: stock 2000, 999 and 1 by request', async (part) => {
    await bossPut(BOOK, { stockQuantity: 2000 });
    const { context } = await newPage();
    await add(context, BOOK, 999);
    const one = await ctxCall(context, 'POST', '/api/cart', { bookId: BOOK, quantity: 1 });
    const held = await quantity(context);
    log(`  line holds ${held}`);
    part('999 then 1: 201 and a line of 1000', one.status === 201 && held === 1000);
  });
  await variant([C], 'c 05: card, book page and Move to cart, each onto a line of 999', async (part) => {
    const { context, page } = await open(signedPage);
    for (const way of WAYS) {
      await setLine(context, 999);
      const r = await press(context, page, way);
      part(`${way} on a line of 999: 201 and a line of 1000`, r.status === 201 && r.held === 1000);
    }
  });
  await variant([D], 'd 11: card, book page, Move to cart one after another on a line of 999', async (part) => {
    const { context, page } = await open(signedPage);
    await setLine(context, 999);
    let want = 1000;
    for (const way of WAYS) {
      const r = await press(context, page, way);
      part(`${way}: a success message and a line of ${want}`, r.success && r.held === want);
      want += 1;
    }
  });
});
