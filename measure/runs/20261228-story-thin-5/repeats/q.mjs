// card: L-698CWD -- what the walks Q* of the fifth thin pass share beyond the fourth pass's common.mjs (t-11523CWD).
// Nothing here may depend on the build under test.
// common.mjs prints request bodies whole, and a cart answer carries the guest's cookie value: every request that can
// answer with it goes through call/ctxCall/add here, which hide the value before it is printed (E6).
import { run as runWalk, log, cut, need, env, Client, admin, sleep } from '../../20261228-story-thin-4/repeats/common.mjs';

export * from '../../20261228-story-thin-4/repeats/common.mjs';

export const mask = (v) => (typeof v === 'string' ? v : JSON.stringify(v) ?? '')
  .replace(/"sessionId":\s*("[^"]*"?|null)/g, '"sessionId":"<not printed>"');

export async function call(client, method, url, body) {
  const r = await client.call(method, url, { body, quiet: true });
  log(`  ${method} ${url} ${body === undefined ? '' : cut(body)} -> ${r.status} ${cut(mask(r.body))}`);
  return r;
}

export async function ctxCall(context, method, url, data) {
  const res = await context.request.fetch(url, { method, ...(data === undefined ? {} : { data }) });
  const text = await res.text();
  log(`  ${method} ${url} ${data === undefined ? '' : cut(data)} -> ${res.status()} ${cut(mask(text))}`);
  let body = text;
  try { body = JSON.parse(text); } catch { /* not JSON: keep the text */ }
  return { status: res.status(), body };
}

export async function add(context, bookId, quantity) {
  const r = await ctxCall(context, 'POST', '/api/cart', { bookId, quantity });
  need(r.status === 201, `the add of book ${bookId} x${quantity} answered ${r.status}`);
  return r.body;
}

// The cart as [book, quantity] pairs, for a browser context or an API client. A read that follows a few idle seconds can
// meet the server closing the connection (ECONNRESET, seen in Q10): it is retried.
export async function lines(who) {
  const r = who instanceof Client ? await who.call('GET', '/api/cart', { quiet: true })
    : await who.request.get('/api/cart', { maxRetries: 3 }).then(async (res) => ({ status: res.status(), body: await res.json() }));
  need(r.status === 200 && Array.isArray(r.body), `cart not readable (${r.status})`);
  return r.body.map((i) => [i.bookId, i.quantity]).sort((a, b) => a[0] - b[0]);
}

// A user of this walk's own. Its password is the test account's, so lib.mjs blanks it wherever it is quoted.
let count = 0;
export async function newEmail() {
  count += 1;
  return `walk-q-${Date.now()}-${count}@example.com`;
}
export async function account() {
  const email = await newEmail();
  const r = await new Client().call('POST', '/api/register', {
    body: { name: 'Walk Q', email, password: env.USER_PASSWORD }, quiet: true,
  });
  need(r.status === 201, `the registration of a new user answered ${r.status}`);
  return { email, client: await new Client().login(email, env.USER_PASSWORD) };
}

export async function bossPut(bookId, body) {
  const r = await (await admin()).call('PUT', `/api/books/${bookId}`, { body, quiet: true });
  log(`  admin PUT /api/books/${bookId} ${cut(body)} -> ${r.status}`);
  need(r.status === 200 && Object.entries(body).every(([k, v]) => r.body[k] === v), `the admin could not change book ${bookId} (${r.status})`);
}

// The reseed before a variant blocks node for longer than the server keeps an idle connection; without a turn of the
// event loop first, the next request goes down a closed socket and the variant ends "fetch failed" (seen in Q6).
export const run = (id, files, body) => runWalk(id, files, (variant) => body((of, label, steps) => variant(of, label,
  async (part) => { await sleep(500); await steps(part); })));
