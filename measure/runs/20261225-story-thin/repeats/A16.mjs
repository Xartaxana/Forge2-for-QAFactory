// card: A27 -- walk A16 (outcome-a BUG-16), a session token copied before sign-out (t-11070CWD).
import { walk, log, need, newPage, picture, tid, signInOnPage, Client } from './lib.mjs';

const NAME = 'next-auth.session-token';

await walk('A16', async () => {
  const { context, page } = await newPage();
  await page.goto('/login');
  await signInOnPage(page);
  await tid(page, 'nav-logout-button').waitFor();
  await picture(page);
  const token = (await context.cookies()).find((c) => c.name === NAME);
  need(token, `no cookie ${NAME} after sign-in`);
  log(`  copied the cookie ${NAME} (value not printed)`);
  const copy = { [NAME]: token.value };
  const before = await new Client().call('GET', '/api/account/me', { cookie: copy, quiet: true });
  log(`  before Logout, GET /api/account/me with the copied cookie -> ${before.status}`);
  need(before.status === 200, 'the copied cookie does not sign in even before Logout');
  await tid(page, 'nav-logout-button').click();
  await tid(page, 'nav-login-button').waitFor();
  const own = await context.request.get('/api/account/me');
  log(`  pressed Logout; the same browser: GET /api/account/me -> ${own.status()}`);
  const withCopy = await new Client().call('GET', '/api/account/me', { cookie: copy, quiet: true });
  const without = await new Client().call('GET', '/api/account/me', { quiet: true });
  log(`  GET /api/account/me with the copied cookie -> ${withCopy.status}`);
  log(`  GET /api/account/me without it -> ${without.status}`);
  return [
    { name: '200 with the copied cookie', met: withCopy.status === 200 },
    { name: '401 without it', met: without.status === 401, control: true },
  ];
});
