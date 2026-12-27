// card: L-646CWD -- walk V2: sign-in cuts or removes guest quantities and says only "Successfully logged in!"
// (a bug-03, b BUG-10, d BUG-9).
import {
  run, log, cut, need, user, admin, setStock, cartLines, newPage, picture, tid, signInOnPage, watch, added, textOf, where,
} from './lib3.mjs';

const A = 1; // The Great Gatsby
const B = 2; // To Kill a Mockingbird
const CUT_WORDS = /reduc|adjust|removed|changed|cut|limit|lower|only\s*\d|\d+\s*(left|available|in stock)|exceed/i;

// guest: [book, quantity, stock the admin sets]. The guest signs in from the header, then opens the cart.
async function variantOf(part, label, guest) {
  const owner = await user();
  await owner.call('DELETE', '/api/cart', { quiet: true });
  need((await cartLines(owner)).length === 0, 'the account cart is not empty');
  const { context, page } = await newPage();
  await page.goto('/', { waitUntil: 'networkidle' });
  for (const [book, quantity] of guest) await added(context, book, quantity);
  const boss = await admin();
  for (const [book, , stock] of guest) await setStock(boss, book, stock);
  await tid(page, 'nav-login-button').click();
  await tid(page, 'login-email-input').waitFor();
  const messages = watch(page, 8);
  await signInOnPage(page);
  const atSignIn = (await messages).messages;
  await tid(page, 'nav-logout-button').waitFor();
  await tid(page, 'nav-cart-button').click();
  await tid(page, 'cart-page').waitFor();
  const onCart = (await watch(page, 4)).messages;
  const text = await textOf(tid(page, 'cart-page'));
  const held = (await (await context.request.get('/api/cart')).json()).map((i) => [i.bookId, i.quantity]);
  log(`  address ${where(page)}; cart page text: ${cut(text)}`);
  log(`  cart by the API [book, quantity]: ${JSON.stringify(held)}`);
  await picture(page, `-${label}`);
  const said = [...atSignIn, ...onCart].map((m) => m.text);
  const want = guest.map(([b, q, s]) => [b, Math.min(q, s)]).filter(([, q]) => q > 0);
  part(`the cart holds ${JSON.stringify(want)} [book, quantity]`, JSON.stringify([...held].sort()) === JSON.stringify(want));
  part('the only message is "Successfully logged in!"',
    said.length > 0 && said.every((t) => t === 'Successfully logged in!') && !CUT_WORDS.test(text));
}

await run('V2', ['a bug-03', 'b BUG-10', 'd BUG-9'], async (variant) => {
  await variant(['a bug-03'], 'cut 3 to stock 1', (p) => variantOf(p, 'cut1', [[A, 3, 1]]));
  await variant(['a bug-03', 'd BUG-9'], 'stock 0, the guest book is removed', (p) => variantOf(p, 'removed', [[A, 3, 0]]));
  await variant(['b BUG-10'], 'A 5 to stock 2 and B to stock 0', (p) => variantOf(p, 'two', [[A, 5, 2], [B, 1, 0]]));
  await variant(['d BUG-9'], 'cut 3 to stock 2', (p) => variantOf(p, 'cut2', [[A, 3, 2]]));
});
