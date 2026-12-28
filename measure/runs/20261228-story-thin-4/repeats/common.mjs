// card: L-698CWD -- what two or more walks of the fourth thin pass share beyond lib3.mjs (t-11331CWD).
// Nothing here may depend on the build under test.
import { log, need, sleep, tid, where } from '../../20261226-story-thin-3/repeats/lib3.mjs';

export * from '../../20261226-story-thin-3/repeats/lib3.mjs';

export const LOGIN = '/login?callbackUrl=%2Fcheckout';

// Clicks and returns the answer to the request the click sends. Awaited together: a timeout of either one must end the
// variant as "not run", not kill the script as an unhandled rejection.
export async function clickFor(page, button, pathname) {
  const [answer] = await Promise.all([
    page.waitForResponse((r) => new URL(r.url()).pathname === pathname && r.request().method() === 'POST'),
    button.click(),
  ]);
  return answer;
}

// Prints every address the page goes through during `seconds`; returns the last one.
export async function follow(page, seconds) {
  let last = '';
  for (let s = 0; s <= seconds; s += 1) {
    if (where(page) !== last) { last = where(page); log(`  address at ${s} s: ${last}`); }
    if (s < seconds) await sleep(1000);
  }
  return last;
}

export async function look(page, label) {
  const form = await tid(page, 'login-email-input').isVisible();
  const logout = await tid(page, 'nav-logout-button').isVisible();
  log(`  ${label}: address ${where(page)}, sign-in form shown ${form}, header shows Logout ${logout}`);
  return { address: where(page), form, logout };
}

// Cart, then Proceed to Checkout as a guest; returns the moment of the press. A slow Sign In shows the fault on no build.
export async function pressProceed(page) {
  await page.goto('/cart');
  await tid(page, 'proceed-to-checkout-button').waitFor();
  log(`  address: ${where(page)}`);
  const started = Date.now();
  await tid(page, 'proceed-to-checkout-button').click();
  await tid(page, 'login-email-input').waitFor();
  log(`  after Proceed to Checkout: ${where(page)}`);
  need(where(page) === LOGIN, `the sign-in page did not open with callbackUrl=%2Fcheckout: ${where(page)}`);
  return started;
}

export function within10(started) {
  const took = (Date.now() - started) / 1000;
  log(`  pressed Sign In ${took.toFixed(1)} s after Proceed to Checkout`);
  need(took < 10, 'Sign In was not pressed within 10 s');
}
