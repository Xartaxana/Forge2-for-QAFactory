// card: L-698CWD -- walk Q1: the sign-in form stays after Proceed to Checkout (b 10, c 11). Base: P5.
import {
  run, log, need, env, newPage, picture, tid, watch, signInOnPage, add, LOGIN, follow, look, pressProceed, within10,
} from './q.mjs';

const B = 'b BUG-10-guest-stuck-on-sign-in.md';
const C = 'c 11-checkout-signin-stays.md';

async function byAddress() {
  const { page } = await newPage();
  await page.goto('/checkout');
  await tid(page, 'login-email-input').waitFor();
  await signInOnPage(page);
  const end = await follow(page, 8);
  const open = await tid(page, 'checkout-page').isVisible();
  log(`  control: a guest opens /checkout by its address, signs in, ends on ${end}, checkout page shown ${open}`);
  need(end === '/checkout' && open, `control: /checkout by address ended on ${end}`);
}

// A guest with one book: Cart, Proceed to Checkout, Sign In within 10 s.
async function stuck() {
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  await add(context, 1, 1);
  const started = await pressProceed(page);
  const watching = watch(page, 12);
  await signInOnPage(page, env.USER_EMAIL, env.USER_PASSWORD);
  within10(started);
  await follow(page, 12);
  await watching;
  const first = await look(page, 'after 12 s');
  return { page, met: first.address === LOGIN && first.form && first.logout };
}

const onForm = (s) => s.address === LOGIN && s.form;

async function proceedAgain(page) {
  await tid(page, 'nav-cart-button').click();
  await tid(page, 'proceed-to-checkout-button').click();
  await follow(page, 5);
}

await run('Q1', [B, C], async (variant) => {
  await variant([B], 'b 10: Sign In again, Proceed again, reload, reload then Cart and Proceed', async (part) => {
    await byAddress();
    const { page, met } = await stuck();
    await picture(page);
    part('signed in (Logout in the header) and the form stays at /login?callbackUrl=%2Fcheckout', met);
    const names = ['Sign In again keeps the form', 'Proceed again leads to the form', 'a reload keeps the form',
      'a reload, then Cart, then Proceed opens checkout'];
    // On a build that does not stick there is no form to press again: the ways out have nothing to get out of.
    if (!met) { for (const n of names) part(n, false); return; }

    log('  -- Sign In again');
    await signInOnPage(page);
    await follow(page, 6);
    part(names[0], onForm(await look(page, 'after Sign In again')));
    log('  -- Proceed again, no reload');
    await proceedAgain(page);
    part(names[1], onForm(await look(page, 'after Proceed again')));
    log('  -- a reload');
    await page.reload();
    await follow(page, 6);
    part(names[2], onForm(await look(page, 'after the reload')));
    log('  -- reload, then Cart, then Proceed');
    await page.reload({ waitUntil: 'networkidle' });
    await proceedAgain(page);
    const end = await look(page, 'after reload, Cart, Proceed');
    part(names[3], end.address === '/checkout');
  });
  await variant([C], 'c 11: sign in once; control /checkout by address', async (part) => {
    await byAddress();
    const { page, met } = await stuck();
    part('signed in (Logout in the header) and the form stays at /login?callbackUrl=%2Fcheckout', met);
    log('  printed only: the stuck session opens /checkout by its address');
    await page.goto('/checkout');
    await follow(page, 5);
  });
});
