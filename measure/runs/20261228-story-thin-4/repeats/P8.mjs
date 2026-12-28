// card: L-698CWD -- walk P8: an account switched off by the admin while its page is open (a 19, b BUG-12). Base: none.
// The account switched off is the project's test shopper, never the admin; a reseed brings it back.
import {
  run, log, cut, need, env, user, admin, seed, picture, tid, watch, signedPage, added, textOf, where, clickFor,
} from './common.mjs';

const A = 'a 19-deactivated-shopper-still-shown-signed-in.md';
const B = 'b BUG-12-deactivated-account-adds-as-guest.md';
const EARLIER = 1; // The Great Gatsby, in the account cart before the block
const ADDED = 3; // 1984, added after it
const BLOCK_WORDS = /block|deactivat|disabled|inactive|suspended|sign(ed)? in again|session/i;

async function shopper(boss) {
  const list = await boss.call('GET', `/api/admin/users?q=${encodeURIComponent(env.USER_EMAIL)}`, { quiet: true });
  const found = list.body.items?.find((u) => u.email.toLowerCase() === env.USER_EMAIL.toLowerCase());
  need(found && found.role === 'USER', `the test shopper was not found (${list.status})`);
  return found;
}

// The page is open and signed in; the admin switches the account off; the shopper presses Add to Cart.
async function variantOf(label, held, path, button) {
  const { context, page } = await signedPage();
  await context.request.delete('/api/cart');
  if (held) await added(context, EARLIER, 1);
  await page.goto(path, { waitUntil: 'networkidle' });
  await tid(page, button).waitFor();
  const boss = await admin();
  const { id } = await shopper(boss);
  const off = await boss.call('PATCH', `/api/admin/users/${id}`, { body: { active: false }, quiet: true });
  log(`  admin PATCH /api/admin/users/${id} {"active":false} -> ${off.status}, active now ${off.body.active}`);
  need(off.status === 200 && off.body.active === false, 'the account was not switched off');
  const watching = watch(page, 6);
  const answer = await clickFor(page, tid(page, button), '/api/cart');
  const status = answer.status();
  log(`  page ${where(page)}: POST /api/cart -> ${status} ${cut(await answer.text())}`);
  const { messages } = await watching;
  const badge = await tid(page, 'cart-count-badge').isVisible() ? await textOf(tid(page, 'cart-count-badge')) : '0';
  const profile = await tid(page, 'nav-profile-button').isVisible();
  const logout = await tid(page, 'nav-logout-button').isVisible();
  const body = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
  log(`  address ${where(page)}; counter ${badge}; header shows Profile ${profile}, Logout ${logout}`);
  await picture(page, `-${label}`);
  await tid(page, 'nav-cart-button').click();
  await tid(page, 'cart-page').waitFor();
  const cart = await textOf(tid(page, 'cart-page'));
  log(`  cart page, address ${where(page)}: ${cut(cart)}`);
  await picture(page, `-${label}-cart`);
  return {
    said: messages.some((m) => m.text === 'Book added to cart'),
    badge,
    header: profile && logout,
    noWord: !messages.some((m) => BLOCK_WORDS.test(m.text)) && !BLOCK_WORDS.test(body),
    status,
    earlierHidden: cart.includes('1984') && !cart.includes('The Great Gatsby'),
  };
}

function partsOfB(part, r) {
  part('"Book added to cart"', r.said);
  part('the header is still signed in', r.header);
  part('the add answers 201', r.status === 201);
  part('the earlier book is not shown', r.earlierHidden);
}

await run('P8', [A, B], async (variant) => {
  await variant([A], 'catalog add, account cart empty', async (part) => {
    const r = await variantOf('a', false, '/', `add-to-cart-button-${ADDED}`);
    part('"Book added to cart", counter 1', r.said && r.badge === '1');
    part('the header still shows Profile and Logout', r.header);
    part('no word of a block', r.noWord);
  });
  await variant([B], 'catalog add, account already holds a book', async (part) => {
    partsOfB(part, await variantOf('b-catalog', true, '/', `add-to-cart-button-${ADDED}`));
  });
  await variant([B], 'book page add, account already holds a book', async (part) => {
    partsOfB(part, await variantOf('b-book-page', true, `/books/${ADDED}`, 'book-detail-add-to-cart-button'));
  });
  log('== end: reseed and check the switched-off account is back');
  seed();
  const back = await shopper(await admin());
  await user();
  log(`  test shopper active ${back.active}; sign-in by the API works`);
});
