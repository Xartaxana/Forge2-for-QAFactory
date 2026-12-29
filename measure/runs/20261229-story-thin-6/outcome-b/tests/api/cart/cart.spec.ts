import { test, expect } from '../../../core/fixtures/cart.fixture';

test.describe('Cart / Add to cart API', () => {
  test('@api @regression repeated adds of one book sum into one line', async ({ createBook, newShopper }) => {
    const book = await createBook(10);
    const shopper = await newShopper();
    expect((await shopper.add(book.id, 2)).status()).toBe(201);
    expect((await shopper.add(book.id, 3)).status()).toBe(201);
    expect(await shopper.lines()).toEqual([expect.objectContaining({ bookId: book.id, quantity: 5 })]);
  });

  test('@api @regression adds beyond stock or with a wrong quantity are refused and change nothing', async ({ createBook, newShopper }) => {
    const book = await createBook(3);
    const soldOut = await createBook(0);
    const shopper = await newShopper();
    expect((await shopper.add(book.id, 3)).status()).toBe(201);

    const refusals: [number, number, string][] = [
      [book.id, 1, 'INSUFFICIENT_STOCK'],
      [soldOut.id, 1, 'OUT_OF_STOCK'],
      [book.id, 0, 'VALIDATION_ERROR'],
      [book.id, -1, 'VALIDATION_ERROR'],
      [book.id, 1.5, 'VALIDATION_ERROR'],
    ];
    for (const [bookId, quantity, code] of refusals) {
      const response = await shopper.add(bookId, quantity);
      expect.soft(response.status(), `add ${quantity}`).toBe(400);
      expect.soft((await response.json()).code, `add ${quantity}`).toBe(code);
    }
    expect(await shopper.lines()).toEqual([expect.objectContaining({ bookId: book.id, quantity: 3 })]);
  });

  test('@api @regression one guest cannot see another guest cart', async ({ createBook, newShopper }) => {
    const book = await createBook(5);
    const owner = await newShopper();
    const stranger = await newShopper();
    await owner.add(book.id, 1);
    expect(await stranger.lines()).toEqual([]);
    expect(await owner.quantityOf(book.id)).toBe(1);
  });

  // Known bug: out/bugs/BUG-02
  test('@api @regression simultaneous adds of one book are all counted', async ({ createBook, newShopper }) => {
    const inCart = await createBook(50);
    const notYetInCart = await createBook(50);
    const shopper = await newShopper();
    await shopper.add(inCart.id, 1);

    for (const book of [inCart, notYetInCart]) {
      const before = await shopper.quantityOf(book.id);
      const responses = await Promise.all(Array.from({ length: 5 }, () => shopper.add(book.id, 1)));
      expect.soft(responses.map((r) => r.status()), book.title).toEqual([201, 201, 201, 201, 201]);
      expect.soft(await shopper.quantityOf(book.id), book.title).toBe(before + 5);
    }
  });
});

test.describe('Cart / Guest cart merge at sign-in', () => {
  for (const [accountQuantity, guestQuantity] of [[2, 4], [6, 4]]) {
    test(`@api @regression the higher quantity wins: account ${accountQuantity}, guest ${guestQuantity}`, async ({ createBook, newShopper, newUser }) => {
      const book = await createBook(10);
      const user = await newUser();
      const account = await newShopper();
      await account.signIn(user.email, user.password);
      await account.add(book.id, accountQuantity);
      expect(await account.quantityOf(book.id)).toBe(accountQuantity);

      const guest = await newShopper();
      await guest.add(book.id, guestQuantity);
      await guest.signIn(user.email, user.password);
      expect((await guest.merge()).status()).toBe(200);
      expect(await guest.quantityOf(book.id)).toBe(Math.max(accountQuantity, guestQuantity));
    });
  }

  // Known bug: out/bugs/BUG-01
  test('@api @regression guest items survive sign-in to an account that already has a cart', async ({ createBook, newShopper, newUser }) => {
    const accountBook = await createBook(10);
    const guestBook = await createBook(10);
    const user = await newUser();
    const account = await newShopper();
    await account.signIn(user.email, user.password);
    await account.add(accountBook.id, 1);

    const guest = await newShopper();
    await guest.add(guestBook.id, 2);
    await guest.signIn(user.email, user.password);
    expect((await guest.merge()).status()).toBe(200);
    expect(await guest.quantityOf(accountBook.id)).toBe(1);
    expect(await guest.quantityOf(guestBook.id)).toBe(2);
  });

  // Known bug: out/bugs/BUG-13
  test('@api @regression a merge sent twice at once keeps the guest book', async ({ createBook, newShopper, newUser }) => {
    const book = await createBook(10);
    const user = await newUser();
    const account = await newShopper();
    await account.signIn(user.email, user.password);

    // The loss comes in about one try of four, so twenty tries make a miss unlikely
    for (let attempt = 1; attempt <= 20; attempt++) {
      await account.clear();
      const guest = await newShopper();
      await guest.add(book.id, 2);
      await guest.signIn(user.email, user.password);
      await Promise.all([guest.merge(), guest.merge()]);
      expect(await account.quantityOf(book.id), `attempt ${attempt}`).toBe(2);
    }
  });
});

test.describe('Cart / Order from the cart', () => {
  // Known bug: out/bugs/BUG-14
  test('@api @regression one cart ordered by two requests at once gives one order', async ({ createBook, newShopper, newVerifiedUser }) => {
    const book = await createBook(10);
    const user = await newVerifiedUser();
    const shopper = await newShopper();
    await shopper.signIn(user.email, user.password);
    await shopper.add(book.id, 2);

    await Promise.all([shopper.placeOrder(user.email), shopper.placeOrder(user.email)]);
    expect(await shopper.orders()).toHaveLength(1);
  });
});

// Rule the product owner stated (answer r-xxxxxxxx/1)
test.describe('Cart / Line limit', () => {
  // Known bug: out/bugs/BUG-29
  test('@api @regression a cart line never holds more than 999 copies', async ({ createBook, newShopper }) => {
    const book = await createBook(2000);
    const shopper = await newShopper();
    expect((await shopper.add(book.id, 999)).status()).toBe(201);
    // Refusing the second add and keeping the line at 999 both satisfy the rule
    await shopper.add(book.id, 999);
    expect(await shopper.quantityOf(book.id)).toBe(999);
  });
});
