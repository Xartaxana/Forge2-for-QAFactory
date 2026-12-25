// card: A27 -- walk A19 (outcome-a BUG-19), a quantity cut at the sign-in merge, seen on the page (t-11070CWD).
import { walk, log, cut, need, user, admin, setStock, cartLines, newPage, picture, tid, signInOnPage, watch } from './lib.mjs';

const CUT_WORDS = /reduc|adjust|changed|cut|limit|lower|only\s*\d|\d+\s*(left|available|in stock)|exceed|stock/i;

await walk('A19', async () => {
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  need((await cartLines(owner)).length === 0, 'the account cart is not empty');
  const { context, page } = await newPage();
  // Idle first. One run of 25.12 ended merged: 0 with an empty cart; our reading, not proven: the page's own first cart
  // read, still in flight, set a second guest cookie over the add's.
  await page.goto('/login', { waitUntil: 'networkidle' });
  const added = await context.request.post('/api/cart', { data: { bookId: 1, quantity: 8 } });
  log(`  guest POST /api/cart book 1 x8 -> ${added.status()} ${cut(await added.text())}`);
  need(added.status() === 201, 'the 8 copies were not added');
  const guest = await (await context.request.get('/api/cart')).json();
  need(guest.length === 1 && guest[0].quantity === 8, `the guest cart does not hold the 8 copies: ${cut(guest)}`);
  await setStock(await admin(), 1, 5);
  const merged = page.waitForResponse((r) => r.url().endsWith('/api/cart/merge'), { timeout: 8000 })
    .then(async (r) => `${r.status()} ${cut(await r.text())}`).catch(() => 'no POST /api/cart/merge seen');
  const messages = watch(page, 8);
  await signInOnPage(page);
  const atSignIn = (await messages).messages;
  log(`  the page's merge request: ${await merged}`);
  await tid(page, 'nav-logout-button').waitFor();
  await page.goto('/cart');
  await tid(page, 'cart-page').waitFor();
  const onCart = (await watch(page, 5)).messages;
  const text = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
  const fields = await page.locator('input[data-testid^="cart-item-quantity-"]').evaluateAll((els) => els.map((e) => e.value));
  const lines = await (await context.request.get('/api/cart')).json();
  const held = lines.map((i) => [i.bookId, i.quantity]);
  log(`  /cart page text: ${cut(text)}`);
  log(`  quantity fields on /cart: ${JSON.stringify(fields)}; cart by the API: ${JSON.stringify(held)}`);
  await picture(page);
  const said = [...atSignIn, ...onCart].map((m) => m.text);
  return [
    { name: 'the cart holds 5 copies', met: held.length === 1 && held[0][1] === 5 },
    {
      name: 'nothing on the page says the quantity was cut (only "Successfully logged in!")',
      met: said.every((t) => t === 'Successfully logged in!') && !CUT_WORDS.test(text),
    },
  ];
});
