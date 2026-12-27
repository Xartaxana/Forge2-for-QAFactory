// card: L-646CWD -- walk V5: a cart line grows past 999 copies (a bug-09, c BUG-19, d BUG-23).
import { run, log, need, admin, setStock, picture, tid, watch, signedPage, added, req, ORDER, textOf } from './lib3.mjs';

const BOOK = 3; // 1984, on the first page of the catalogue

const lineOf = async (context) => (await (await context.request.get('/api/cart')).json()).find((i) => i.bookId === BOOK);

async function setup(stock) {
  await setStock(await admin(), BOOK, stock);
  const s = await signedPage();
  await s.context.request.delete('/api/cart');
  return s;
}

async function pressed(context, page, button, label) {
  const answer = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/cart' && r.request().method() === 'POST');
  const messages = watch(page, 5);
  await button.click();
  const status = (await answer).status();
  const said = (await messages).messages.map((m) => m.text);
  const quantity = (await lineOf(context))?.quantity;
  log(`  ${label}: POST /api/cart -> ${status}, line now ${quantity}`);
  return { status, said, quantity };
}

async function bookPageAdd(context, page, quantity) {
  await page.goto(`/books/${BOOK}`, { waitUntil: 'networkidle' });
  await tid(page, 'book-detail-quantity-input').fill(String(quantity));
  return pressed(context, page, tid(page, 'book-detail-add-to-cart-button'), `book page, ${quantity}`);
}

const success = (r, held) => r.status === 201 && r.quantity === held && r.said.some((t) => /added|moved/i.test(t));

// Steps of a bug-09: 999 in the cart, one way in pressed twice.
async function way(part, name, press) {
  const { context, page } = await setup(1500);
  await added(context, BOOK, 999);
  const first = await press(context, page);
  const second = await press(context, page);
  part(`a success message and the line at 1000`, success(first, 1000));
  part(`again, the line at 1001`, success(second, 1001));
  await page.goto('/cart', { waitUntil: 'networkidle' });
  log(`  cart page: ${(await textOf(tid(page, 'cart-page'))).slice(0, 300)}`);
  await picture(page, `-${name.split(' ')[0]}`);
}

const card = async (context, page) => {
  await page.goto('/', { waitUntil: 'networkidle' });
  return pressed(context, page, tid(page, `add-to-cart-button-${BOOK}`), 'card');
};

const bookPage = (context, page) => bookPageAdd(context, page, 1);

const move = async (context, page) => {
  await req(context, 'POST', '/api/wishlist', { bookId: BOOK });
  await page.goto('/wishlist', { waitUntil: 'networkidle' });
  return pressed(context, page, tid(page, `wishlist-move-${BOOK}`), 'Move to cart');
};

await run('V5', ['a bug-09', 'c BUG-19', 'd BUG-23'], async (variant) => {
  await variant(['a bug-09'], 'card', (part) => way(part, 'card', card));
  await variant(['a bug-09'], 'book page', (part) => way(part, 'book page', bookPage));
  await variant(['a bug-09'], 'wishlist', (part) => way(part, 'wishlist Move to cart', move));

  await variant(['a bug-09'], 'the order of a line of 1000 and the change to 1000', async (part) => {
    const { context } = await setup(1500);
    const line = await added(context, BOOK, 999);
    const put = await req(context, 'PUT', `/api/cart/${line.id}`, { quantity: 1000 });
    part('PUT 1000 is refused', put.status === 400);
    await added(context, BOOK, 1);
    need((await lineOf(context)).quantity === 1000, 'the line of 1000 was not made');
    const order = await req(context, 'POST', '/api/orders', ORDER);
    part('the order of the line of 1000 is accepted (201)', order.status === 201);
  });

  for (const [file, stock] of [['c BUG-19', 5000], ['d BUG-23', 2000]]) {
    await variant([file], `stock ${stock}, 999 then 1 on the book page`, async (part) => {
      const { context, page } = await setup(stock);
      const first = await bookPageAdd(context, page, 999);
      need(first.status === 201 && first.quantity === 999, `999 was not put in the cart (${first.status})`);
      const second = await bookPageAdd(context, page, 1);
      part('the second add answers 201 and the line holds 1000', second.status === 201 && second.quantity === 1000);
      await page.goto('/cart', { waitUntil: 'networkidle' });
      await picture(page, `-${stock}`);
      const line = await lineOf(context);
      const put = await req(context, 'PUT', `/api/cart/${line.id}`, { quantity: 1000 });
      part('a change to 1000 is refused', put.status === 400);
      if (stock === 5000) {
        const order = await req(context, 'POST', '/api/orders', ORDER);
        log(`  printed only: the order of ${line.quantity} copies -> ${order.status}`);
      }
    });
  }

  await variant(['c BUG-19'], 'two adds of 999 (printed only)', async () => {
    const { context } = await setup(5000);
    const line = await added(context, BOOK, 999);
    await req(context, 'POST', '/api/cart', { bookId: BOOK, quantity: 999 });
    log(`  line now ${(await lineOf(context)).quantity}`);
    await req(context, 'PUT', `/api/cart/${line.id}`, { quantity: (await lineOf(context)).quantity - 1 });
  });
});
