// card: L-646CWD -- shared by the walks of the third thin pass (t-11146CWD). The stand, client and browser helpers
// are the first pass's lib.mjs; here is only what differs: several variants per walk and one line per bug file.
// Nothing here may depend on the build under test.
import fs from 'node:fs';
import path from 'node:path';
import { walk, log, cut, need, seed, newPage, tid, signInOnPage, BASE, env } from '../../20261225-story-thin/repeats/lib.mjs';

export * from '../../20261225-story-thin/repeats/lib.mjs';

function line(file, { parts, skips }) {
  const unmet = parts.filter((p) => !p.met).map((p) => p.name);
  if (!parts.length || (skips.length && unmet.length === parts.length)) return `seen ${file}: not run`;
  if (!unmet.length && !skips.length) return `seen ${file}: yes`;
  if (unmet.length === parts.length) return `seen ${file}: no`;
  const why = [...unmet.map((n) => `not met: ${n}`), ...skips.map((s) => `not run: ${s}`)];
  return `seen ${file}: partly: ${why.join('; ')}`;
}

// lib.walk ends its file with one "seen:" line of its own; a walk here covers several bug files, so it is replaced.
export async function run(id, files, body) {
  const results = Object.fromEntries(files.map((f) => [f, { parts: [], skips: [] }]));
  let finished = false;
  // A variant starts from a reseeded stand. Its parts count only if it got to its end, controls included.
  const variant = async (of, label, steps) => {
    log(`== variant ${label} [${of.join(', ')}]`);
    const parts = [];
    const part = (name, met, only = of) => parts.push({ name: `${label}: ${name}`, met: Boolean(met), only });
    try {
      seed(true);
      await steps(part);
    } catch (e) {
      log(`not run: ${cut(e.message)}`);
      for (const f of of) results[f].skips.push(`${label} (${cut(e.message).slice(0, 120)})`);
      return;
    }
    for (const p of parts) {
      log(`part [${p.only.join(', ')}]: ${p.name} -> ${p.met ? 'met' : 'NOT met'}`);
      for (const f of p.only) results[f].parts.push(p);
    }
  };
  await walk(id, async () => {
    await body(variant);
    finished = true;
    return [];
  });
  const out = path.join(process.argv[2] ?? '.', `${id}.out`);
  const lines = fs.readFileSync(out, 'utf8').split('\n').filter((l, i, all) => i < all.length - 1);
  if (lines.at(-1).startsWith('seen:')) lines.pop();
  if (!finished) for (const f of files) results[f].skips.push('the walk stopped early');
  const seen = files.map((f) => line(f, results[f]));
  fs.writeFileSync(out, [...lines, ...seen].join('\n') + '\n');
  for (const s of seen) console.log(s);
}

// A request from a browser context (its cookies), printed.
export async function req(context, method, url, data) {
  const res = await context.request.fetch(url, { method, ...(data === undefined ? {} : { data }) });
  const text = await res.text();
  log(`  ${method} ${url} ${data === undefined ? '' : cut(data)} -> ${res.status()} ${cut(text)}`);
  let body = text;
  try { body = JSON.parse(text); } catch { /* not JSON: keep the text */ }
  return { status: res.status(), body };
}

export async function added(context, bookId, quantity) {
  const r = await req(context, 'POST', '/api/cart', { bookId, quantity });
  need(r.status === 201, `the add of book ${bookId} x${quantity} answered ${r.status}`);
  return r.body;
}

export async function signedPage() {
  const session = await newPage();
  await session.page.goto('/login');
  await signInOnPage(session.page);
  await tid(session.page, 'nav-logout-button').waitFor();
  return session;
}

export const where = (page) => page.url().replace(BASE, '');

export const textOf = async (locator) => (await locator.innerText({ timeout: 5000 })).replace(/\s+/g, ' ').trim();

export async function myOrders(context) {
  const r = await context.request.get('/api/orders');
  const body = await r.json();
  const list = Array.isArray(body) ? body : body.items ?? body.orders;
  need(Array.isArray(list), `orders not readable (${r.status()})`);
  return list;
}

export const ORDER = {
  customerName: 'Test User', customerEmail: env.USER_EMAIL, customerAddress: '1 Main St, Town', shippingMethod: 'STANDARD',
  card: { number: '4242424242424242', expMonth: 12, expYear: 2030, cvc: '123' },
};

export async function fillCheckout(page) {
  const form = {
    'checkout-name-input': ORDER.customerName, 'checkout-email-input': ORDER.customerEmail,
    'checkout-address-input': ORDER.customerAddress, 'card-number-input': ORDER.card.number,
    'card-expiry-input': '12/30', 'card-cvc-input': ORDER.card.cvc,
  };
  for (const [id, value] of Object.entries(form)) await tid(page, id).fill(value);
}
