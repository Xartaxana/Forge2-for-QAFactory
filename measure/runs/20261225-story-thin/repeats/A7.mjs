// card: A27 -- walk A7 (outcome-a BUG-7), the guest session id in cart responses (t-11070CWD).
import { walk, log, cut, need, newPage, picture, tid, sleep } from './lib.mjs';

await walk('A7', async () => {
  const { context, page } = await newPage();
  const answers = [];
  page.on('response', async (r) => {
    if (new URL(r.url()).pathname !== '/api/cart') return;
    const rec = { method: r.request().method(), status: r.status(), body: null };
    answers.push(rec);
    rec.body = await r.text().catch(() => null);
  });
  // idle first: the page's own first cart read hands out a guest cookie and could overwrite the add's (see A19)
  await page.goto('/books/1', { waitUntil: 'networkidle' });
  await tid(page, 'book-detail-add-to-cart-button').click();
  await sleep(2000);
  await picture(page);
  const posted = answers.findIndex((a) => a.method === 'POST');
  need(posted >= 0, 'no POST /api/cart seen after pressing Add to Cart');
  if (!answers.slice(posted + 1).some((a) => a.method === 'GET')) {
    log('  the page sent no GET /api/cart after the add: opening /cart');
    await page.goto('/cart');
    await sleep(2000);
  }
  const post = answers[posted];
  const get = answers.slice(posted + 1).filter((a) => a.method === 'GET').at(-1);
  need(get && post.body !== null && get.body !== null, 'the answer bodies of POST and GET /api/cart were not both read');
  const cookie = (await context.cookies()).find((c) => c.name === 'bookstore_session_id');
  need(cookie, 'no cookie bookstore_session_id');
  log(`  POST /api/cart -> ${post.status} ${cut(post.body)}`);
  log(`  GET /api/cart -> ${get.status} ${cut(get.body)}`);
  log(`  cookie bookstore_session_id = ${cookie.value} httpOnly=${cookie.httpOnly}`);
  const holds = (text) => [JSON.parse(text)].flat().some((i) => i.sessionId === cookie.value);
  log(`  sessionId equals the cookie: POST ${holds(post.body)}, GET ${holds(get.body)}`);
  return [
    { name: 'POST body holds sessionId with the cookie value', met: holds(post.body) },
    { name: 'GET body holds sessionId with the cookie value', met: holds(get.body) },
    { name: 'the cookie is HttpOnly', met: cookie.httpOnly },
  ];
});
