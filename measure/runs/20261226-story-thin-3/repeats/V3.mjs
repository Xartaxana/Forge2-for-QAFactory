// card: L-646CWD -- walk V3: the sign-in form stays after signing in from Proceed to Checkout
// (a bug-05, b BUG-02, c BUG-14, d BUG-7).
import { run, log, need, sleep, env, newPage, picture, tid, watch, where, added } from './lib3.mjs';

const LOGIN = '/login?callbackUrl=%2Fcheckout';
const FILES = ['a bug-05', 'b BUG-02', 'c BUG-14', 'd BUG-7'];

async function follow(page, seconds) {
  let last = '';
  for (let s = 0; s <= seconds; s += 1) {
    if (where(page) !== last) { last = where(page); log(`  address at ${s} s: ${last}`); }
    if (s < seconds) await sleep(1000);
  }
  return last;
}

async function signIn(page) {
  await tid(page, 'login-email-input').fill(env.USER_EMAIL);
  await tid(page, 'login-password-input').fill(env.USER_PASSWORD);
  await tid(page, 'login-submit-button').click();
}

async function look(page, label) {
  const form = await tid(page, 'login-email-input').isVisible();
  const logout = await tid(page, 'nav-logout-button').isVisible();
  log(`  ${label}: address ${where(page)}, sign-in form shown ${form}, header shows Logout ${logout}`);
  return { address: where(page), form, logout };
}

// A guest with one book: Cart, Proceed to Checkout, sign in within 10 s on the page that opens.
async function stuckPage() {
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  await added(context, 1, 1);
  await page.goto('/cart');
  await tid(page, 'proceed-to-checkout-button').waitFor();
  const started = Date.now();
  await tid(page, 'proceed-to-checkout-button').click();
  await tid(page, 'login-email-input').waitFor();
  log(`  after Proceed to Checkout: ${where(page)}`);
  need(where(page) === LOGIN, `the sign-in page did not open with callbackUrl=%2Fcheckout: ${where(page)}`);
  await signIn(page);
  const took = (Date.now() - started) / 1000;
  log(`  pressed Sign In ${took.toFixed(1)} s after Proceed to Checkout`);
  need(took < 10, 'Sign In was not pressed within 10 s');
  const messages = watch(page, 12);
  await follow(page, 12);
  return { page, messages: (await messages).messages };
}

await run('V3', FILES, async (variant) => {
  await variant(FILES, 'sign in, then the second press and a full load', async (part) => {
    const { page, messages } = await stuckPage();
    const first = await look(page, 'after 12 s');
    await picture(page);
    part('"Successfully logged in!" is shown', messages.some((m) => m.text === 'Successfully logged in!'), ['a bug-05', 'b BUG-02']);
    part('the sign-in form and its address stay while the header shows Logout', first.address === LOGIN && first.form && first.logout);

    log('  -- the second press (Cart in the header, Proceed to Checkout, no reload)');
    await tid(page, 'nav-cart-button').click();
    await tid(page, 'proceed-to-checkout-button').click();
    await follow(page, 5);
    const second = await look(page, 'after the second press');
    await picture(page, '-second-press');
    part('the second press leads to the sign-in form again', second.address === LOGIN && second.form, ['a bug-05', 'b BUG-02']);

    log('  -- a full load of /checkout');
    await page.goto('/checkout');
    await follow(page, 5);
    const full = await tid(page, 'checkout-page').isVisible();
    log(`  full load: address ${where(page)}, checkout page shown ${full}`);
    part('a full load of /checkout works', where(page) === '/checkout' && full, ['a bug-05', 'b BUG-02']);
  });

  await variant(FILES, 'a reload of the stuck page', async () => {
    const { page } = await stuckPage();
    await look(page, 'before the reload');
    await page.reload();
    await follow(page, 6);
    await look(page, 'after the reload');
    await picture(page, '-reload');
    log('  (printed only: c BUG-14 says a reload gets past the form, d BUG-7 says it stays; neither is a part)');
  });

  await variant(FILES, 'opened by address', async (part) => {
    const { page } = await newPage();
    await page.goto(LOGIN);
    await signIn(page);
    part('opened by address, sign-in opens /checkout', (await follow(page, 12)) === '/checkout');
  });
});
