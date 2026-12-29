// card: L-698CWD -- walk N3: the admin saves a title from a form opened before an order (b 22). Base: Q3.
import {
  run, log, cut, need, sleep, newPage, picture, tid, signInOnPage, env, user, stockOf, call, bossPut, ORDER,
} from '../../20261228-story-thin-5/repeats/q.mjs';

const B = 'b BUG-22-admin-save-restores-sold-stock.md';
const BOOK = 3;

async function buyTwo() {
  const buyer = await user();
  await call(buyer, 'DELETE', '/api/cart');
  const added = await call(buyer, 'POST', '/api/cart', { bookId: BOOK, quantity: 2 });
  need(added.status === 201, `the buyer's add answered ${added.status}`);
  const order = await call(buyer, 'POST', '/api/orders', ORDER);
  need(order.status === 201, `the buyer's order answered ${order.status}`);
}

// The order is made either while the edit form is open or before it is opened.
async function edit(orderFirst, shot) {
  await bossPut(BOOK, { stockQuantity: 15 });
  const { context, page } = await newPage();
  context.setDefaultTimeout(45000);
  await page.goto('/login');
  await signInOnPage(page, env.EMAIL_USER, env.EMAIL_PASS);
  await tid(page, 'nav-logout-button').waitFor();
  if (orderFirst) await buyTwo();
  await page.goto('/admin');
  await tid(page, `admin-edit-book-${BOOK}`).click();
  await tid(page, 'admin-book-title-input').waitFor();
  await sleep(1000);
  const inForm = await tid(page, 'admin-book-stock-input').inputValue();
  log(`  the edit form is open, it shows stock ${inForm}`);
  if (!orderFirst) await buyTwo();
  const before = await stockOf(BOOK);
  need(before === 13, `the stock after the order of 2 is ${before}, not 13`);
  const title = `${await tid(page, 'admin-book-title-input').inputValue()} renamed`;
  await tid(page, 'admin-book-title-input').fill(title);
  const [saved] = await Promise.all([
    page.waitForResponse((r) => new URL(r.url()).pathname === `/api/books/${BOOK}` && r.request().method() === 'PUT'),
    tid(page, 'admin-save-book-button').click(),
  ]);
  log(`  save: PUT /api/books/${BOOK} sent stockQuantity ${cut(saved.request().postDataJSON().stockQuantity ?? 'none')} -> ${saved.status()}`);
  need(saved.status() === 200, `the save answered ${saved.status()}`);
  const now = await (await context.request.get(`/api/books/${BOOK}`)).json();
  need(now.title === title, 'the title did not change');
  log(`  stock before the save ${before}, after it ${now.stockQuantity}`);
  if (shot) await picture(page);
  await context.close();
  return now.stockQuantity;
}

await run('N3', [B], async (variant) => {
  await variant([B], 'form opened before the order, title saved; control: form opened after the order', async (part) => {
    log('  -- control: the form opened after the order');
    const control = await edit(true);
    need(control === 13, `control: the stock after the save is ${control}, not 13`);
    log('  control: the stock stays 13');
    log('  -- the form opened before the order');
    part('the stock is 15 again, not 13', await edit(false, true) === 15);
  });
});
