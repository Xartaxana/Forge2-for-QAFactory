// card: L-698CWD -- walk P4: sign-in lowers or drops books without a word (a 10, d 02). Base: V2, A19.
import {
  run, log, cut, need, user, admin, setStock, cartLines, newPage, picture, tid, signInOnPage, watch, added, textOf, where,
} from './common.mjs';

const A = 'a 10-sign-in-merge-silent.md';
const D = 'd 02-merge-changes-silently.md';
const H = 1; // The Great Gatsby
const S = 2; // To Kill a Mockingbird
const CHANGE_WORDS = /reduc|adjust|removed|changed|\bcut\b|limit|lower|only\s*\d|\d+\s*(left|available|in stock)|exceed|stock|sold out/i;

// account and guest: [[book, quantity]]; stocks: [[book, stock]] the admin sets before the guest signs in.
async function variantOf(part, label, { account = [], guest, stocks, want }) {
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  for (const [bookId, quantity] of account) await owner.call('POST', '/api/cart', { body: { bookId, quantity } });
  need(JSON.stringify(await cartLines(owner)) === JSON.stringify(account), 'the account cart was not prepared');
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  for (const [book, quantity] of guest) await added(context, book, quantity);
  const boss = await admin();
  for (const [book, stock] of stocks) await setStock(boss, book, stock);
  await tid(page, 'nav-login-button').click();
  await tid(page, 'login-email-input').waitFor();
  log(`  sign in on ${where(page)}`);
  const messages = watch(page, 8);
  await signInOnPage(page);
  const atSignIn = (await messages).messages;
  await tid(page, 'nav-logout-button').waitFor();
  await tid(page, 'nav-cart-button').click();
  await tid(page, 'cart-page').waitFor();
  const onCart = (await watch(page, 4)).messages;
  const text = await textOf(tid(page, 'cart-page'));
  const held = (await (await context.request.get('/api/cart')).json()).map((i) => [i.bookId, i.quantity]).sort();
  log(`  address ${where(page)}; cart page text: ${cut(text)}`);
  log(`  cart by the API [book, quantity]: ${JSON.stringify(held)}`);
  await picture(page, `-${label}`);
  const said = [...atSignIn, ...onCart].map((m) => m.text);
  part(`the cart holds ${JSON.stringify(want)} [book, quantity]`, JSON.stringify(held) === JSON.stringify(want));
  part('only "Successfully logged in!"; no text says what changed',
    said.length > 0 && said.every((t) => t === 'Successfully logged in!') && !CHANGE_WORDS.test(text));
}

await run('P4', [A, D], async (variant) => {
  await variant([A], '(i) guest 4, stock 2', (p) => variantOf(p, 'a-i', { guest: [[H, 4]], stocks: [[H, 2]], want: [[H, 2]] }));
  await variant([A], '(ii) account 4, guest 1, stock 2', (p) => variantOf(p, 'a-ii',
    { account: [[H, 4]], guest: [[H, 1]], stocks: [[H, 2]], want: [[H, 2]] }));
  await variant([A], '(iii) two guest books, one falls to 0', (p) => variantOf(p, 'a-iii',
    { guest: [[H, 4], [S, 2]], stocks: [[S, 0]], want: [[H, 4]] }));
  await variant([D], 'H x4 to stock 2 and S x2 to stock 0', (p) => variantOf(p, 'd',
    { guest: [[H, 4], [S, 2]], stocks: [[H, 2], [S, 0]], want: [[H, 2]] }));
});
