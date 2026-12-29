// card: L-698CWD -- walk Q16: where the keyboard focus is after an add (b 29, b 30, c 22, d 27, d 28). No base.
import {
  run, log, need, sleep, picture, tid, signedPage, ctxCall, lines,
} from './q.mjs';

const B29 = 'b BUG-29-book-page-add-drops-keyboard-focus.md';
const B30 = 'b BUG-30-wishlist-move-drops-keyboard-focus.md';
const C22 = 'c 22-keyboard-focus-lost.md';
const D27 = 'd BUG-27-book-page-add-drops-keyboard-focus.md';
const D28 = 'd BUG-28-wishlist-move-drops-keyboard-focus.md';
const BOOK = 1;

async function fresh() {
  const s = await signedPage();
  await s.context.request.delete('/api/cart');
  return s;
}

async function tabTo(page, testid) {
  for (let n = 1; n <= 80; n += 1) {
    await page.keyboard.press('Tab');
    if (await page.evaluate(() => document.activeElement?.dataset?.testid ?? '') === testid) {
      log(`  Tab x${n}: focus on ${testid}`);
      return;
    }
  }
  need(false, `${testid} was not reached by 80 presses of Tab`);
}

const focus = (page) => page.evaluate(() => {
  const e = document.activeElement;
  return { tag: e?.tagName ?? 'none', testid: e?.dataset?.testid ?? '', inList: Boolean(e?.closest('[data-testid="wishlist-list"]')) };
});

// Presses `key` on the focused button, waits for the add and its notice, returns where the focus is.
async function press(page, key) {
  const [answer] = await Promise.all([
    page.waitForResponse((r) => new URL(r.url()).pathname === '/api/cart' && r.request().method() === 'POST'),
    page.keyboard.press(key),
  ]);
  await sleep(2000);
  const toasts = (await page.locator('[data-sonner-toast]').allInnerTexts()).map((t) => t.replace(/\s+/g, ' ').trim());
  const f = await focus(page);
  log(`  ${key}: POST /api/cart -> ${answer.status()}; messages ${JSON.stringify(toasts)}; focus on ${f.tag} ${f.testid || '(no testid)'}, inside the wishlist ${f.inList}`);
  need(answer.status() === 201, `the add answered ${answer.status()}`);
  return f;
}

async function bookPage(key, shot) {
  const { page } = await fresh();
  await page.goto(`/books/${BOOK}`, { waitUntil: 'networkidle' });
  await tabTo(page, 'book-detail-add-to-cart-button');
  const f = await press(page, key);
  if (shot) await picture(page);
  return f.tag === 'BODY';
}

// `count` books saved, Enter on Move to cart of the row at `index` (0 = first).
async function move(count, index) {
  const { context, page } = await fresh();
  for (const book of [1, 3, 6].slice(0, count)) {
    const r = await ctxCall(context, 'POST', '/api/wishlist', { bookId: book });
    need(r.status === 201 || r.status === 200, `book ${book} could not be saved (${r.status})`);
  }
  await page.goto('/wishlist', { waitUntil: 'networkidle' });
  const rows = page.locator('[data-testid^="wishlist-move-"]');
  const ids = await rows.evaluateAll((els) => els.map((e) => e.dataset.testid));
  need(ids.length === count, `the wishlist shows ${ids.length} books, not ${count}`);
  await tabTo(page, ids[index]);
  const f = await press(page, 'Enter');
  const left = await rows.count();
  log(`  rows left ${left}; cart ${JSON.stringify(await lines(context))}`);
  return { ...f, removed: left === count - 1 };
}

await run('Q16', [B29, B30, C22, D27, D28], async (variant) => {
  await variant([B29, C22, D27], 'book page, Add to Cart by Enter', async (part) => {
    part('the focus is on the page body after the add', await bookPage('Enter', true));
  });
  await variant([B29], 'book page, Add to Cart by Space', async (part) => {
    part('the focus is on the page body after the add', await bookPage('Space'));
  });
  await variant([B30, C22], 'wishlist, Move to cart of the first of two by Enter', async (part) => {
    const r = await move(2, 0);
    part('the row is removed, the focus is on the page body', r.removed && r.tag === 'BODY', [B30]);
    part('the focus is no longer in the list', r.removed && !r.inList, [C22]);
  });
  await variant([D28], 'wishlist, Move to cart of the second of three by Enter', async (part) => {
    const r = await move(3, 1);
    part('the book moves, the focus is on the page body, not on a neighbouring book', r.removed && r.tag === 'BODY');
  });
  // The card is part of what c 22 must show; for the other files it is printed for comparison only.
  await variant([C22], 'catalog card, Add to Cart by Enter', async (part) => {
    const { page } = await fresh();
    await page.goto('/', { waitUntil: 'networkidle' });
    await tid(page, 'add-to-cart-button-3').waitFor();
    await tabTo(page, 'add-to-cart-button-3');
    part('a catalog card keeps the focus', (await press(page, 'Enter')).testid === 'add-to-cart-button-3');
  });
});
