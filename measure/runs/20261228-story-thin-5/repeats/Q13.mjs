// card: L-698CWD -- walk Q13: sign-in lowers or drops books without a word (b 26, c 12, d 19). Base: P4.
import {
  run, log, cut, need, user, admin, setStock, lines, newPage, picture, tid, signInOnPage, watch, add, textOf, where,
} from './q.mjs';

const B = 'b BUG-26-sign-in-changes-cart-silently.md';
const C = 'c 12-merge-changes-silently.md';
const D = 'd BUG-19-sign-in-changes-cart-silently.md';
const A = 3; // book A: 1984
const BEE = 6; // book B: Brave New World
// A label such as "Only 2 left" says nothing about the cart having changed, so stock words are not counted.
const CHANGE_WORDS = /reduc|adjust|removed|changed|lowered|updated|no longer/i;

// A guest fills the cart, the admin lowers the stock, the guest signs in to an account with an empty cart.
async function signIn(part, { guest, stocks, want, shot }) {
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  need((await lines(owner)).length === 0, 'the account cart was not emptied');
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  for (const [book, quantity] of guest) await add(context, book, quantity);
  const boss = await admin();
  for (const [book, stock] of stocks) await setStock(boss, book, stock);
  await tid(page, 'nav-login-button').click();
  await tid(page, 'login-email-input').waitFor();
  log(`  sign in on ${where(page)}`);
  const watching = watch(page, 8);
  await signInOnPage(page);
  const atSignIn = (await watching).messages;
  await tid(page, 'nav-logout-button').waitFor();
  await tid(page, 'nav-cart-button').click();
  await tid(page, 'cart-page').waitFor();
  const onCart = (await watch(page, 4)).messages;
  const text = await textOf(tid(page, 'cart-page'));
  const held = await lines(context);
  log(`  ${where(page)}: ${cut(text)}`);
  log(`  cart by the API [book, quantity] ${JSON.stringify(held)}`);
  if (shot) await picture(page);
  const said = [...atSignIn, ...onCart].map((m) => m.text);
  part(`the cart holds ${JSON.stringify(want)} [book, quantity]`, JSON.stringify(held) === JSON.stringify(want));
  part('the only message is "Successfully logged in!", no text says what changed',
    said.length > 0 && said.every((t) => t === 'Successfully logged in!') && !CHANGE_WORDS.test(text));
  await context.close();
}

await run('Q13', [B, C, D], async (variant) => {
  await variant([B], 'b 26: A x5 and B x1, stock 2 and 0', (p) => signIn(p,
    { guest: [[A, 5], [BEE, 1]], stocks: [[A, 2], [BEE, 0]], want: [[A, 2]], shot: true }));
  for (const [copies, of] of [[4, C], [3, D]]) {
    for (const stock of [2, 0]) {
      await variant([of], `${copies} copies, stock ${stock}`, (p) => signIn(p,
        { guest: [[A, copies]], stocks: [[A, stock]], want: stock ? [[A, stock]] : [] }));
    }
  }
});
