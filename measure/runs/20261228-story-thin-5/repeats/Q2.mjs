// card: L-698CWD -- walk Q2: a guest who registers on the way to checkout (b 18, d 24). Base: P10.
import {
  run, log, need, env, newPage, picture, tid, watch, where, add, lines, signInOnPage, follow, look, clickFor, newEmail,
  pressProceed, LOGIN,
} from './q.mjs';

const B = 'b BUG-18-register-loses-checkout.md';
const D = 'd BUG-24-registration-loses-way-to-checkout.md';

// `open` brings a guest with a book to the sign-in page that stands before checkout.
async function register(open, shot) {
  const email = await newEmail();
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  await add(context, 1, 1);
  await open(page);
  await tid(page, 'switch-to-register-button').click();
  await tid(page, 'register-email-input').waitFor();
  const atRegister = where(page);
  log(`  after "Register here": ${atRegister}`);
  await tid(page, 'register-name-input').fill('Walk Q2');
  await tid(page, 'register-email-input').fill(email);
  await tid(page, 'register-password-input').fill(env.USER_PASSWORD);
  await tid(page, 'register-confirm-password-input').fill(env.USER_PASSWORD);
  const status = (await clickFor(page, tid(page, 'register-submit-button'), '/api/register')).status();
  log(`  register ${email} -> ${status}`);
  need(status === 201, `the registration answered ${status}`);
  await tid(page, 'login-email-input').waitFor();
  const signInAt = where(page);
  log(`  after registration: ${signInAt}`);
  const watching = watch(page, 10);
  await signInOnPage(page, email, env.USER_PASSWORD);
  const end = await follow(page, 10);
  await watching;
  const state = await look(page, 'after sign-in');
  need(state.logout, 'the new account is not signed in');
  const home = await tid(page, 'home-page').isVisible();
  const badge = await tid(page, 'cart-count-badge').innerText().catch(() => '');
  const held = JSON.stringify(await lines(context));
  log(`  home page shown ${home}; cart badge "${badge}"; cart [book, quantity] ${held}`);
  if (shot) await picture(page);
  return { atRegister, signInAt, end, home, kept: held === '[[1,1]]' };
}

async function byAddress(page) {
  await page.goto('/checkout');
  await tid(page, 'login-email-input').waitFor();
  log(`  /checkout as a guest: ${where(page)}`);
  need(where(page) === LOGIN, `the sign-in page did not open with callbackUrl=%2Fcheckout: ${where(page)}`);
}

await run('Q2', [B, D], async (variant) => {
  await variant([B], 'b 18: checkout opened, Register here, register, sign in', async (part) => {
    const r = await register(byAddress, false);
    part('the home page opens, not checkout, and the cart is kept', r.end === '/' && r.home && r.kept);
  });
  await variant([D], 'd 24: Cart, Proceed to Checkout, Register here, register, sign in', async (part) => {
    const r = await register(pressProceed, true);
    part('the sign-in page after registering opens without the return address', !/callbackUrl/i.test(r.signInAt));
    part('the catalog opens, not checkout, after sign-in', r.end === '/' && r.home);
  });
});
