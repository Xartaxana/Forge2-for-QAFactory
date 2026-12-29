// card: L-698CWD -- walk Q20: the notice when the server fails (d 29). No base.
// The failure is put in by the browser with the server's own body, as the bug file does; a person cannot do it.
import {
  run, log, need, picture, tid, watch, signedPage, add, ctxCall, fillCheckout,
} from './q.mjs';

const D = 'd BUG-29-server-error-shown-as-technical-text.md';
const BODY = '{"error":"Internal server error","code":"INTERNAL_ERROR"}';
const TEXT = 'Internal server error';
const BOOK = 3;

async function signedWithLine(quantity) {
  const s = await signedPage();
  await s.context.request.delete('/api/cart');
  if (quantity) await add(s.context, BOOK, quantity);
  return s;
}

// Waits for the line, not for a quiet network: the latter once timed out here.
async function openCart(page) {
  await page.goto('/cart');
  await page.locator('input[data-testid^="cart-item-quantity-"]').waitFor();
}

// Every `method` request on `pattern` gets the 500; `act` presses; returns the messages of the next 6 s.
async function failing(page, pattern, method, act, shot) {
  let hits = 0;
  await page.route(pattern, (route) => {
    if (route.request().method() !== method) return route.continue();
    hits += 1;
    return route.fulfill({ status: 500, contentType: 'application/json', body: BODY });
  });
  const watching = watch(page, 6);
  await act();
  const { messages } = await watching;
  need(hits > 0, `no ${method} ${pattern} was sent`);
  log(`  ${method} ${pattern} answered 500 by the browser ${hits} time(s): ${BODY}`);
  if (shot) await picture(page);
  return messages.map((m) => m.text);
}

const reads = (said) => said.includes(TEXT);
const NAME = 'the notice reads "Internal server error"';

await run('Q20', [D], async (variant) => {
  await variant([D], 'Add to Cart on a catalog card', async (part) => {
    const { page } = await signedWithLine(0);
    await page.goto('/', { waitUntil: 'networkidle' });
    part(NAME, reads(await failing(page, '**/api/cart', 'POST', () => tid(page, `add-to-cart-button-${BOOK}`).click(), true)));
  });
  await variant([D], 'Add to Cart on the book page', async (part) => {
    const { page } = await signedWithLine(0);
    await page.goto(`/books/${BOOK}`, { waitUntil: 'networkidle' });
    part(NAME, reads(await failing(page, '**/api/cart', 'POST', () => tid(page, 'book-detail-add-to-cart-button').click())));
  });
  await variant([D], 'Move to cart on the wishlist', async (part) => {
    const { context, page } = await signedWithLine(0);
    const saved = await ctxCall(context, 'POST', '/api/wishlist', { bookId: BOOK });
    need(saved.status === 201 || saved.status === 200, `the book could not be saved (${saved.status})`);
    await page.goto('/wishlist', { waitUntil: 'networkidle' });
    part(NAME, reads(await failing(page, '**/api/cart', 'POST', () => tid(page, `wishlist-move-${BOOK}`).click())));
  });
  await variant([D], 'quantity change on the cart page', async (part) => {
    const { page } = await signedWithLine(1);
    await openCart(page);
    const field = page.locator('input[data-testid^="cart-item-quantity-"]');
    part(NAME, reads(await failing(page, '**/api/cart/*', 'PUT', async () => {
      await field.fill('2');
      await field.press('Tab');
    })));
  });
  await variant([D], 'the quote at checkout', async (part) => {
    const { page } = await signedWithLine(1);
    part(NAME, reads(await failing(page, '**/api/checkout/quote', 'POST', () => page.goto('/checkout'))));
  });
  await variant([D], 'Place Order', async (part) => {
    const { page } = await signedWithLine(1);
    await page.goto('/checkout');
    await tid(page, 'summary-total').waitFor();
    await fillCheckout(page);
    part(NAME, reads(await failing(page, '**/api/orders', 'POST', () => tid(page, 'place-order-button').click())));
  });
  await variant([D], 'control: Remove on the cart page', async (part) => {
    const { page } = await signedWithLine(1);
    await openCart(page);
    const said = await failing(page, '**/api/cart/*', 'DELETE', () => page.locator('[data-testid^="remove-cart-item-"]').click());
    need(said.length > 0, 'control: Remove said nothing');
    part('Remove speaks plainly', !reads(said) && said.some((t) => t === 'Failed to remove item'));
  });
});
