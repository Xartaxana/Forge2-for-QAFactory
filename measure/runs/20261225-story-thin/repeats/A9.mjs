// card: A27 -- walk A9 (outcome-a BUG-9), the return to checkout after a guest signs in (t-11070CWD).
import { walk, log, need, sleep, env, newPage, picture, tid, watch } from './lib.mjs';

const LOGIN = '/login?callbackUrl=%2Fcheckout';
const where = (page) => { const u = new URL(page.url()); return u.pathname + u.search; };

async function follow(page, seconds) {
  let last = '';
  for (let s = 0; s <= seconds; s += 1) {
    if (where(page) !== last) { last = where(page); log(`  address at ${s} s: ${last}`); }
    if (s < seconds) await sleep(1000);
  }
  return last;
}

await walk('A9', async () => {
  const { page } = await newPage();
  await page.goto('/books/1', { waitUntil: 'networkidle' });
  const added = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
  await tid(page, 'book-detail-add-to-cart-button').click();
  log(`  guest added one book -> POST /api/cart ${(await added).status()}`);
  await page.goto('/cart');
  await tid(page, 'proceed-to-checkout-button').waitFor();
  const started = Date.now();
  await tid(page, 'proceed-to-checkout-button').click();
  await tid(page, 'login-email-input').waitFor();
  log(`  after Proceed to Checkout: ${where(page)}`);
  need(where(page) === LOGIN, `the sign-in page did not open with callbackUrl=%2Fcheckout: ${where(page)}`);
  await tid(page, 'login-email-input').fill(env.USER_EMAIL);
  await tid(page, 'login-password-input').fill(env.USER_PASSWORD);
  await tid(page, 'login-submit-button').click();
  const took = (Date.now() - started) / 1000;
  log(`  pressed Sign In ${took.toFixed(1)} s after Proceed to Checkout`);
  need(took < 10, 'Sign In was not pressed within 10 s');
  const messages = watch(page, 12);
  const address = await follow(page, 12);
  await messages;
  const form = await tid(page, 'login-email-input').isVisible();
  const logout = await tid(page, 'nav-logout-button').isVisible();
  log(`  after 12 s: address ${address}, sign-in form shown ${form}, header shows Logout ${logout}`);
  await picture(page);

  const control = (await newPage()).page;
  await control.goto(LOGIN);
  await tid(control, 'login-email-input').fill(env.USER_EMAIL);
  await tid(control, 'login-password-input').fill(env.USER_PASSWORD);
  await tid(control, 'login-submit-button').click();
  log('  control: opened by address and signed in');
  const landed = await follow(control, 12);
  return [
    { name: 'the address stays on the sign-in page with the form while the header shows Logout', met: address === LOGIN && form && logout },
    { name: 'opened by address, sign-in opens /checkout', met: landed === '/checkout', control: true },
  ];
});
