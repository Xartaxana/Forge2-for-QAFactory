// card: L-698CWD -- walk P9: window 375 x 812, three adds from the catalog, notices against the Cart link (a 20). Base: none.
import path from 'node:path';
import { run, log, need, sleep, newPage, tid, where, stockOf, clickFor } from './common.mjs';

const A = 'a 20-phone-notices-cover-cart-link.md';

const show = (b) => `x ${Math.round(b.x)}..${Math.round(b.x + b.width)}, y ${Math.round(b.y)}..${Math.round(b.y + b.height)}`;
const over = (a, b) => a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;

const notices = async (page) => (await Promise.all((await page.locator('[data-sonner-toast]').all())
  .map((t) => t.boundingBox({ timeout: 500 }).catch(() => null)))).filter(Boolean);

// The first book on the catalog's first page with 3 copies or more, `skip` such books later.
async function bookOnPage(page, skip) {
  const ids = await page.locator('[data-testid^="add-to-cart-button-"]')
    .evaluateAll((els) => els.map((e) => Number(e.dataset.testid.split('-').pop())));
  const enough = [];
  for (const id of ids) if (await stockOf(id) >= 3) enough.push(id);
  need(enough.length > skip, 'no book with stock of 3 or more on the catalog page');
  return enough[skip];
}

async function addThree(page, book) {
  for (let i = 0; i < 3; i += 1) {
    const answer = await clickFor(page, tid(page, `add-to-cart-button-${book}`), '/api/cart');
    log(`  add ${i + 1} of book ${book} -> ${answer.status()}`);
    need(answer.status() === 201, `the add answered ${answer.status()}`);
  }
  await sleep(700); // the last notice slides in
}

const hit = (page, x, y) => page.evaluate(([px, py]) => {
  const e = document.elementFromPoint(px, py);
  if (!e) return 'nothing';
  if (e.closest('[data-testid="nav-cart-button"]')) return 'the Cart link';
  return e.closest('[data-sonner-toast]') ? 'a notice' : e.tagName;
}, [x, y]);

await run('P9', [A], async (variant) => {
  await variant([A], '375 x 812, three adds', async (part) => {
    const { page } = await newPage();
    await page.setViewportSize({ width: 375, height: 812 });
    await page.goto('/', { waitUntil: 'networkidle' });
    await addThree(page, await bookOnPage(page, 0));
    const pressed = Date.now();
    const link = await tid(page, 'nav-cart-button').boundingBox();
    const badge = await tid(page, 'cart-count-badge').boundingBox();
    const boxes = await notices(page);
    need(link && badge, 'the Cart link or its counter was not found');
    log(`  Cart link: ${show(link)}; counter: ${show(badge)} (pixels)`);
    boxes.forEach((b, i) => log(`  notice ${i + 1}: ${show(b)}`));
    if (!boxes.length) log('  no notice on the page');
    const middle = [link.x + link.width / 2, link.y + link.height / 2];
    log(`  at the link's middle (${middle.map(Math.round).join(', ')}) the pointer meets: ${await hit(page, ...middle)}`);
    await page.screenshot({ path: path.join(process.argv[2] ?? '.', 'P9.png') });
    log('picture: P9.png');
    let last = 0;
    while (Date.now() - pressed < 30000) {
      const now = await notices(page);
      if (!now.length) break;
      if (now.some((b) => over(b, link))) last = (Date.now() - pressed) / 1000;
      await sleep(200);
    }
    log(`  a notice lay over the Cart link until about ${last.toFixed(1)} s after the third add's notice was up`);
    part('the notices lie over the Cart link', boxes.some((b) => over(b, link)));
    part('the notices lie over the counter', boxes.some((b) => over(b, badge)));

    log('  -- three more adds, then a click at the middle of the link');
    await addThree(page, await bookOnPage(page, 1));
    log(`  notices now: ${(await notices(page)).length}; the pointer meets: ${await hit(page, ...middle)}`);
    await page.mouse.click(...middle);
    await sleep(2000);
    log(`  after the click: address ${where(page)} -> the click ${where(page) === '/cart' ? 'reached' : 'did not reach'} the Cart link`);
  });
});
