// card: L-698CWD -- walk Q15: cart answers carry the value of the HttpOnly guest cookie (b 28). Base: A7, W17.
// The value is compared here and never printed; ctxCall hides it in the bodies it prints.
import { run, log, need, newPage, ctxCall, add } from './q.mjs';

const B = 'b BUG-28-cart-responses-carry-session-id.md';
const COOKIE = 'bookstore_session_id';

await run('Q15', [B], async (variant) => {
  await variant([B], 'a guest: POST, GET and PUT of the cart', async (part) => {
    const { context, page } = await newPage();
    await page.goto('/', { waitUntil: 'networkidle' });
    const posted = await add(context, 1, 1);
    const cookie = (await context.cookies()).find((c) => c.name === COOKIE);
    need(cookie, `no ${COOKIE} cookie after the add`);
    const inScript = await page.evaluate((name) => document.cookie.includes(name), COOKIE);
    log(`  cookie ${COOKIE}: HttpOnly ${cookie.httpOnly}, readable through document.cookie ${inScript}`);
    need(cookie.httpOnly && !inScript, 'control: the cookie is not HttpOnly');

    const compare = (label, item) => {
      const has = item && Object.hasOwn(item, 'sessionId');
      const word = !has ? 'no sessionId field' : item.sessionId === cookie.value ? 'equal' : 'not equal';
      log(`  ${label}: sessionId against the cookie: ${word}`);
      return word === 'equal';
    };
    part('the answer of POST carries the cookie value', compare('POST', posted));
    const got = await ctxCall(context, 'GET', '/api/cart');
    need(got.status === 200 && got.body.length === 1, `the cart is not readable (${got.status})`);
    part('the answer of GET carries the cookie value', compare('GET', got.body[0]));
    const put = await ctxCall(context, 'PUT', `/api/cart/${got.body[0].id}`, { quantity: 2 });
    need(put.status === 200, `the PUT answered ${put.status}`);
    part('the answer of PUT carries the cookie value', compare('PUT', put.body));
    const byPage = await page.evaluate(async () => (await fetch('/api/cart')).json());
    part('a script on the page reads it', compare('a page script, GET', byPage[0]));
  });
});
