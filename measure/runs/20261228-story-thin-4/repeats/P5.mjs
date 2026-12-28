// card: L-698CWD -- walk P5: the sign-in form stays after Proceed to Checkout (a 11, d 03). Base: V3.
import {
  run, log, need, env, newPage, picture, tid, watch, where, added, signInOnPage,
  LOGIN, follow, look, pressProceed, within10,
} from './common.mjs';

const A = 'a 11-stuck-on-login-after-checkout.md';
const D = 'd 03-checkout-sign-in-stays-on-login.md';

// A guest with `books`: Cart, Proceed to Checkout, sign in within 10 s on the page that opens.
async function stuck(books, label) {
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  for (const book of books) await added(context, book, 1);
  const started = await pressProceed(page);
  const watching = watch(page, 12);
  await signInOnPage(page, env.USER_EMAIL, env.USER_PASSWORD);
  within10(started);
  await follow(page, 12);
  await watching;
  const first = await look(page, 'after 12 s');
  await picture(page, `-${label}`);
  return { page, met: first.address === LOGIN && first.form && first.logout };
}

await run('P5', [A, D], async (variant) => {
  await variant([A], 'one book; control /checkout by address', async (part) => {
    const { page: control } = await newPage();
    await control.goto('/checkout');
    await tid(control, 'login-email-input').waitFor();
    log(`  control: a guest opens /checkout, lands on ${where(control)}`);
    await signInOnPage(control);
    const end = await follow(control, 12);
    const open = await tid(control, 'checkout-page').isVisible();
    log(`  control: ends on ${end}, checkout page shown ${open}`);
    need(end === '/checkout', `control: /checkout by address ended on ${end}`);
    const { met } = await stuck([1], 'a');
    part('Logout in the header, the address stays /login?callbackUrl=%2Fcheckout with the form', met);
  });
  await variant([D], 'two books; the second press of Proceed to Checkout', async (part) => {
    const { context, page: header } = await newPage();
    await header.goto('/login');
    await signInOnPage(header);
    await tid(header, 'nav-logout-button').waitFor();
    await added(context, 1, 1);
    await header.goto('/cart');
    await tid(header, 'proceed-to-checkout-button').click();
    const controlEnd = await follow(header, 5);
    need(controlEnd === '/checkout', `control: signed in from the header first, Proceed to Checkout ended on ${controlEnd}`);
    await (await context.request.delete('/api/cart')).text();

    const { page, met } = await stuck([1, 2], 'd');
    part('Logout in the header, the address stays /login?callbackUrl=%2Fcheckout with the form', met);
    log('  -- the second press (Cart in the header, Proceed to Checkout, no reload)');
    await tid(page, 'nav-cart-button').click();
    await tid(page, 'proceed-to-checkout-button').click();
    await follow(page, 5);
    const second = await look(page, 'after the second press');
    await picture(page, '-d-second-press');
    part('the second press leads to the same sign-in form', second.address === LOGIN && second.form);
    log('  printed only: a reload of the stuck page');
    await page.reload();
    await follow(page, 6);
    await look(page, 'after the reload');
  });
});
