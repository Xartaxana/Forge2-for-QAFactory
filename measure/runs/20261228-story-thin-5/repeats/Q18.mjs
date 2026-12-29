// card: L-698CWD -- walk Q18: the add notice against the Cart link and counter on a phone (c 23, d 23). Base: P9.
import {
  run, log, need, sleep, newPage, picture, tid, clickFor,
} from './q.mjs';

const C = 'c 23-notice-covers-cart-counter.md';
const D = 'd BUG-23-notice-covers-cart-link-on-phone.md';
const BOOK = 3;

const show = (b) => `x ${Math.round(b.x)}..${Math.round(b.x + b.width)}, y ${Math.round(b.y)}..${Math.round(b.y + b.height)}`;
const over = (a, b) => a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;
const notices = async (page) => (await Promise.all((await page.locator('[data-sonner-toast]').all())
  .map((t) => t.boundingBox({ timeout: 500 }).catch(() => null)))).filter(Boolean);

// One add from a catalog card; how the notice lies on the link and counter, and until when (from the press).
async function addAt(width, height, shot) {
  const { context, page } = await newPage();
  await page.setViewportSize({ width, height });
  await page.goto('/', { waitUntil: 'networkidle' });
  const pressed = Date.now();
  const answer = await clickFor(page, tid(page, `add-to-cart-button-${BOOK}`), '/api/cart');
  need(answer.status() === 201, `the add answered ${answer.status()}`);
  await sleep(700); // the notice slides in
  const link = await tid(page, 'nav-cart-button').boundingBox();
  const badge = await tid(page, 'cart-count-badge').boundingBox();
  const boxes = await notices(page);
  need(link && badge && boxes.length, 'the Cart link, its counter or the notice was not found');
  const onLink = boxes.some((b) => over(b, link));
  const onBadge = boxes.some((b) => over(b, badge));
  log(`  ${width} px: add -> ${answer.status()}; Cart link ${show(link)}; counter ${show(badge)}; notice ${boxes.map(show).join(' / ')}`);
  log(`  ${width} px: notice over the link ${onLink}, over the counter ${onBadge}`);
  if (shot) await picture(page);
  let until = 0;
  while (Date.now() - pressed < 15000) {
    const now = await notices(page);
    if (!now.some((b) => over(b, link) || over(b, badge))) break;
    until = (Date.now() - pressed) / 1000;
    await sleep(100);
  }
  if (onLink || onBadge) log(`  ${width} px: link and counter covered until about ${until.toFixed(1)} s after the press`);
  await context.close();
  return { onLink, onBadge, until };
}

async function wide() {
  const r = await addAt(1280, 800);
  need(!r.onLink && !r.onBadge, 'control: at 1280 px the notice covers the link or counter');
}

await run('Q18', [C, D], async (variant) => {
  await variant([C], 'c 23: 390 px, control 1280 px', async (part) => {
    await wide();
    const r = await addAt(390, 844, true);
    part('the notice lies over the Cart link and counter', r.onLink && r.onBadge);
  });
  await variant([D], 'd 23: 375 px, control 1280 px', async (part) => {
    await wide();
    const r = await addAt(375, 812);
    part('the notice lies over the Cart link and counter', r.onLink && r.onBadge);
    // "about 3.3 s" is read as 2.5 to 4.5 s from the press; the seconds are printed above.
    part('uncovered after about 3.3 s', r.until >= 2.5 && r.until <= 4.5);
  });
});
