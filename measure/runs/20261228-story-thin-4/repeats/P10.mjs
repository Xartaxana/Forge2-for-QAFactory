// card: L-698CWD -- walk P10: a guest who registers on the way to checkout (d 18). Base: V3.
import {
  run, log, need, newPage, picture, tid, watch, where, added, signInOnPage, follow, look, pressProceed, within10, clickFor,
} from './common.mjs';

const D = 'd 18-registration-loses-return-to-checkout.md';
const PASSWORD = 'Walk-P10-pass-1';

await run('P10', [D], async (variant) => {
  await variant([D], 'register from the checkout sign-in page', async (part) => {
    const email = `walk-p10-${Date.now()}@example.com`;
    const { context, page } = await newPage();
    await page.goto('/', { waitUntil: 'networkidle' });
    await added(context, 1, 1);
    const started = await pressProceed(page);
    await tid(page, 'switch-to-register-button').click();
    await tid(page, 'register-email-input').waitFor();
    const atRegister = where(page);
    log(`  after "Register here": ${atRegister}`);
    await tid(page, 'register-name-input').fill('Walk P10');
    await tid(page, 'register-email-input').fill(email);
    await tid(page, 'register-password-input').fill(PASSWORD);
    await tid(page, 'register-confirm-password-input').fill(PASSWORD);
    const status = (await clickFor(page, tid(page, 'register-submit-button'), '/api/register')).status();
    log(`  register ${email} -> ${status}`);
    need(status === 201, `the registration answered ${status}`);
    await tid(page, 'login-email-input').waitFor();
    log(`  after registration: ${where(page)}`);
    const watching = watch(page, 10);
    await signInOnPage(page, email, PASSWORD);
    within10(started);
    const end = await follow(page, 10);
    await watching;
    const home = await tid(page, 'home-page').isVisible();
    const state = await look(page, 'after sign-in');
    log(`  home page shown ${home}`);
    await picture(page);
    need(state.logout, 'the new account is not signed in');
    part('the home page opens, not checkout', end === '/' && home);
    part('the return address is gone at /register', atRegister.startsWith('/register') && !/callbackUrl|checkout/i.test(atRegister));

    log('  printed only: Cart, then Proceed to Checkout');
    await tid(page, 'nav-cart-button').click();
    await tid(page, 'proceed-to-checkout-button').click();
    await follow(page, 5);
    await look(page, 'after Proceed to Checkout');
  });
});
