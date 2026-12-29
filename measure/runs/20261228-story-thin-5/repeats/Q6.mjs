// card: L-698CWD -- walk Q6: two cart merges at once (b 15, c 02, d 26). Base: A12, W7.
// A new account per try first: it is empty by construction and costs no reseed. Where that hits nothing, the same
// tries are made again on a reseeded stand each, as A12 and W7 did: measured 29.12 on the unseeded build, d 26 hit
// 0 of 30 with new accounts and 12 of 20 with a reseed per try.
import {
  run, log, need, env, Client, account, lines, newPage, picture, tid, signInOnPage, admin, setStock, seed, sleep,
} from './q.mjs';

const B = 'b BUG-15-double-merge-drops-items.md';
const C = 'c 02-simultaneous-merges-lose-line.md';
const D = 'd BUG-26-two-merges-at-once-delete-guest-books.md';
const TRIES = 30;

async function guestWith(books) {
  const guest = new Client();
  for (const [bookId, quantity] of books) {
    const r = await guest.call('POST', '/api/cart', { body: { bookId, quantity }, quiet: true });
    need(r.status === 201, `the guest add of book ${bookId} answered ${r.status}`);
  }
  return guest;
}

// A guest with `books` signed in by request to a new account with an empty cart, the merge not yet sent.
async function signedIn(books, short) {
  const { email } = await account();
  // A guest holds `held` copies from before the stock dropped, so the stock is up while each new guest is filled.
  if (short) await short.stock(short.held);
  const guest = await guestWith(books);
  if (short) await short.stock(short.left);
  await guest.login(email, env.USER_PASSWORD);
  await Promise.all([1, 2].map(() => guest.call('GET', '/api/account/me', { quiet: true })));
  return guest;
}

const merge = (client) => client.call('POST', '/api/cart/merge', { quiet: true });

// TRIES double merges; `hit` decides on the account cart left.
async function round(books, hit, short, reseed) {
  const left = new Map();
  let hits = 0;
  for (let n = 1; n <= TRIES; n += 1) {
    if (reseed) { seed(true); await sleep(500); }
    const guest = await signedIn(books, short);
    const two = await Promise.all([merge(guest), merge(guest)]);
    const cart = await lines(guest);
    const seen = hit(cart) && two.every((m) => m.status < 500);
    if (seen) hits += 1;
    const key = JSON.stringify(cart);
    left.set(key, (left.get(key) ?? 0) + 1);
    log(`  try ${n}: merges ${two.map((m) => m.status).join(' | ')}, account cart ${key}${seen ? '  HIT' : ''}`);
  }
  log(`tries ${TRIES}, hits ${hits} of ${TRIES}; carts left ${[...left].map(([k, v]) => `${k} x${v}`).join(', ')}`);
  return hits;
}

// Control (one merge keeps every book), then the double merges; returns the hits and the tries they took.
async function merges(books, hit, short) {
  const control = await signedIn(books, short);
  const single = await merge(control);
  const moved = await lines(control);
  log(`  control, one merge: ${single.status}, account cart [book, quantity] ${JSON.stringify(moved)}`);
  need(single.status === 200 && moved.length === books.length, 'control: one merge did not keep every book');
  log('  a new account per try');
  const hits = await round(books, hit, short, false);
  if (hits) return { hits, of: TRIES };
  log('  no hit: a reseeded stand per try');
  return { hits: await round(books, hit, short, true), of: 2 * TRIES };
}

// Sign In pressed in two tabs of one guest at the same moment.
async function twoTabs(books, n, shot) {
  const { email, client } = await account();
  const { context, page } = await newPage();
  for (const [bookId, quantity] of books) {
    const r = await context.request.post('/api/cart', { data: { bookId, quantity } });
    need(r.status() === 201, `the guest add of book ${bookId} answered ${r.status()}`);
  }
  const tabs = [page, await context.newPage()];
  for (const tab of tabs) {
    await tab.goto('/login', { waitUntil: 'networkidle' });
    await tid(tab, 'login-email-input').fill(email);
    await tid(tab, 'login-password-input').fill(env.USER_PASSWORD);
  }
  const answers = tabs.map((t) => t.waitForResponse((r) => new URL(r.url()).pathname === '/api/cart/merge', { timeout: 8000 })
    .then((r) => r.status(), () => 'not sent'));
  await Promise.all(tabs.map((t) => tid(t, 'login-submit-button').click()));
  const statuses = await Promise.all(answers);
  const cart = await lines(client);
  log(`  try ${n}: merge answers of the two tabs ${statuses.join(' | ')}, account cart ${JSON.stringify(cart)}`);
  need(statuses.some((s) => s !== 'not sent'), `try ${n}: neither tab sent a merge`);
  if (shot) await picture(tabs[1]);
  await context.close();
  return cart.length < books.length;
}

await run('Q6', [B, C, D], async (variant) => {
  const two = [[1, 1], [3, 1]];
  await variant([B], 'b 15: two books, two merges at once by request', async (part) => {
    const { hits, of } = await merges(two, (cart) => cart.length < 2);
    part(`by request: fewer books in the account than the guest had in ${hits} of ${of} tries`, hits > 0);
  });
  await variant([B], 'b 15: two books, Sign In in two tabs at once', async (part) => {
    let hits = 0;
    for (let n = 1; n <= TRIES; n += 1) if (await twoTabs(two, n, n === TRIES)) hits += 1;
    log(`two tabs: tries ${TRIES}, hits ${hits} of ${TRIES}`);
    part(`two tabs: fewer books in the account than the guest had in ${hits} of ${TRIES} tries`, hits > 0);
  });
  await variant([C], 'c 02: C x2 and Z x4, stock of Z set to 2', async (part) => {
    const [cBook, z] = [3, 6];
    const short = { held: 4, left: 2, stock: async (n) => setStock(await admin(), z, n, true) };
    const { hits, of } = await merges([[cBook, 2], [z, 4]],
      (cart) => !cart.some(([b]) => b === z) && cart.some(([b]) => b === cBook), short);
    part(`Z (book ${z}) is gone and C (book ${cBook}) stays in ${hits} of ${of} tries`, hits > 0);
  });
  await variant([D], 'd 26: one book x3', async (part) => {
    const { hits, of } = await merges([[3, 3]], (cart) => cart.length === 0);
    part(`the account cart is empty in ${hits} of ${of} tries`, hits > 0);
  });
});
