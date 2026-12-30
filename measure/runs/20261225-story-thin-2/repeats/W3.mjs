// card: A27 -- walk W3 (row 3 entries 3 and 12), a session token copied before sign-out (t-11103CWD).
import { walk, log, cut, need, newPage, tid, signInOnPage, Client } from '../../20261225-story-thin/repeats/lib.mjs';

const NAME = 'next-auth.session-token';

await walk('W3', async () => {
  log('entries 3 and 12 give the same steps: this one walk stands for both');
  const { context, page } = await newPage();
  await page.goto('/login');
  await signInOnPage(page);
  await tid(page, 'nav-logout-button').waitFor();
  const token = (await context.cookies()).find((c) => c.name === NAME);
  need(token, `no cookie ${NAME} after sign-in`);
  log(`  copied the cookie ${NAME} (value not printed)`);
  const merge = async (label, cookie) => {
    const r = await new Client().call('POST', '/api/cart/merge', { cookie, quiet: true });
    log(`  ${label}: POST /api/cart/merge -> ${r.status} ${cut(r.body)}`);
    return r;
  };
  const copy = { [NAME]: token.value };
  const before = await merge('control, before Logout, with the copied cookie', copy);
  need(before.status === 200, `the control failed: the merge before Logout answered ${before.status}`);
  await tid(page, 'nav-logout-button').click();
  await tid(page, 'nav-login-button').waitFor();
  const own = await context.request.post('/api/cart/merge');
  log(`  pressed Logout; the signed-out browser: POST /api/cart/merge -> ${own.status()} ${cut(await own.text())}`);
  const after = await merge('after Logout, with the copied cookie', copy);
  return [
    { name: 'entries 3 and 12: 200 with the copied cookie after sign-out', met: after.status === 200 },
    { name: 'entries 3 and 12: 401 for the signed-out browser', met: own.status() === 401 },
  ];
});
