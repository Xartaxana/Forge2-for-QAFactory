// card: A27 -- shared by the walk scripts of the second thin pass (t-11103CWD); the first pass's lib.mjs stays unchanged.
import { log, cut, need, env, tid, watch, BASE } from '../../20261225-story-thin/repeats/lib.mjs';

export const ORDER = {
  customerName: 'Test User', customerEmail: env.USER_EMAIL, customerAddress: '1 Main St, Town', shippingMethod: 'STANDARD',
  card: { number: '4242424242424242', expMonth: 12, expYear: 2030, cvc: '123' },
};

export async function orders(client) {
  const r = await client.call('GET', '/api/orders', { quiet: true });
  const list = Array.isArray(r.body) ? r.body : r.body.items ?? r.body.orders;
  need(Array.isArray(list), `orders not readable (${r.status})`);
  return list;
}

export async function orderLines(client, id) {
  const order = (await orders(client)).find((o) => o.id === id);
  const lines = order && Object.values(order).find((v) => Array.isArray(v) && v.length && (v[0].bookId || v[0].book));
  need(lines, `the lines of order ${id} were not readable`);
  return lines.map((i) => [i.bookId ?? i.book.id, i.quantity]);
}

// A request the lib's Client cannot make: its own headers and method, the raw answer and its headers.
export async function raw(method, url, { headers = {}, body } = {}) {
  const res = await fetch(BASE + url, { method, headers, body, redirect: 'manual', signal: AbortSignal.timeout(30000) });
  const text = await res.text();
  log(`  ${method} ${url} -> ${res.status} body "${cut(text)}"`);
  return { status: res.status, headers: res.headers, text };
}

export const LEFT = /only\s*\d|\d+\s*(cop(y|ies)\s*)?(left|remain|available|in stock)/i;

const FORM = {
  'checkout-name-input': 'Test User', 'checkout-email-input': env.USER_EMAIL, 'checkout-address-input': '1 Main St, Town',
  'card-number-input': '4242424242424242', 'card-expiry-input': '12/30', 'card-cvc-input': '123',
};

// From /cart: Proceed to Checkout, fill the form, press Place order; every message and the Order Summary are printed.
export async function checkout(page, picture) {
  const summary = () => tid(page, 'checkout-summary').innerText({ timeout: 100 }).then((t) => t.replace(/\s+/g, ' ').trim());
  const look = async (label, during) => {
    const watching = watch(page, 10, summary);
    if (during) await during();
    const seen = await watching;
    for (const t of seen.texts) log(`  Order Summary box at ${t.at.toFixed(1)} s: "${cut(t.text)}"`);
    const body = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
    log(`  ${label}: address ${page.url()}`);
    log(`  ${label}: page text after the watch: ${cut(body)}`);
    return { ...seen, body };
  };
  await page.goto('/cart');
  await tid(page, 'proceed-to-checkout-button').click();
  const open = await look('checkout opened');
  for (const [id, value] of Object.entries(FORM)) await tid(page, id).fill(value);
  const button = tid(page, 'place-order-button');
  const enabled = await button.isEnabled();
  log(`  Place order enabled before the press: ${enabled}`);
  let placed = { messages: [], texts: [], body: '' };
  if (enabled) {
    placed = await look('after Place order', async () => {
      await button.click();
      log('  pressed Place order');
      await page.waitForTimeout(1000);
      await picture(page);
    });
  } else await picture(page);
  return { open, placed, enabled };
}
