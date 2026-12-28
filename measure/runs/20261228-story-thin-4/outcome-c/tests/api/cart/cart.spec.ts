import { test, expect, cartLines, newClient, signIn } from '../../../core/fixtures/cart.fixture';

test.describe('Cart / API', () => {
  for (const quantity of [0, -1, 1.5, 1000]) {
    test(`@api @regression quantity ${quantity} is refused and nothing is added`, async ({ createBook }) => {
      const book = await createBook();
      const guest = await newClient();
      const response = await guest.post('/api/cart', { data: { bookId: book.id, quantity } });
      expect(response.status()).toBe(400);
      expect(await cartLines(guest)).toEqual([]);
    });
  }

  test('@api @regression repeated adds stop at the stock', async ({ createBook }) => {
    const book = await createBook({ stockQuantity: 3 });
    const guest = await newClient();
    expect((await guest.post('/api/cart', { data: { bookId: book.id, quantity: 2 } })).status()).toBe(201);
    const over = await guest.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    expect(over.status()).toBe(400);
    expect((await over.json()).code).toBe('INSUFFICIENT_STOCK');
    expect((await guest.post('/api/cart', { data: { bookId: book.id, quantity: 1 } })).status()).toBe(201);
    expect(await cartLines(guest)).toEqual([{ bookId: book.id, quantity: 3 }]);
  });

  test('@api @regression another guest cannot change or remove a cart line', async ({ createBook }) => {
    const book = await createBook();
    const owner = await newClient();
    const line = await (await owner.post('/api/cart', { data: { bookId: book.id, quantity: 2 } })).json();
    const stranger = await newClient();
    expect((await stranger.put(`/api/cart/${line.id}`, { data: { quantity: 1 } })).status()).toBe(404);
    expect((await stranger.delete(`/api/cart/${line.id}`)).status()).toBe(404);
    expect(await cartLines(owner)).toEqual([{ bookId: book.id, quantity: 2 }]);
  });

  test('@api @regression the cart total follows a price change', async ({ createBook, updateBook }) => {
    const book = await createBook({ price: 10 });
    const guest = await newClient();
    await guest.post('/api/cart', { data: { bookId: book.id, quantity: 3 } });
    await updateBook(book.id, { price: 11.1 });
    expect(await (await guest.get('/api/cart/total')).json()).toBe(33.3);
  });

  test('@api @regression guest items move into an empty account cart', async ({ createBook, account }) => {
    const book = await createBook();
    const client = await newClient();
    await client.post('/api/cart', { data: { bookId: book.id, quantity: 2 } });
    await signIn(client, account);
    expect((await client.post('/api/cart/merge')).status()).toBe(200);
    expect(await cartLines(client)).toEqual([{ bookId: book.id, quantity: 2 }]);
  });

  test('@api @regression simultaneous adds of one book are all counted', async ({ createBook }) => {
    const book = await createBook();
    // A race: one attempt can come out right by luck, so it is tried several times
    for (let attempt = 0; attempt < 5; attempt++) {
      const guest = await newClient();
      await guest.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
      const responses = await Promise.all(
        Array.from({ length: 5 }, () => guest.post('/api/cart', { data: { bookId: book.id, quantity: 1 } })),
      );
      expect(responses.filter((r) => r.status() === 201).length).toBe(5);
      expect(await cartLines(guest)).toEqual([{ bookId: book.id, quantity: 6 }]);
    }
  });

  test('@api @regression repeated adds cannot push a line past 999 copies', async ({ createBook }) => {
    const book = await createBook({ stockQuantity: 5000 });
    const guest = await newClient();
    expect((await guest.post('/api/cart', { data: { bookId: book.id, quantity: 999 } })).status()).toBe(201);
    const over = await guest.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    expect(over.status()).toBe(400);
    expect(await cartLines(guest)).toEqual([{ bookId: book.id, quantity: 999 }]);
  });

  test('@api @regression a book id out of range is a client error', async () => {
    const guest = await newClient();
    const response = await guest.post('/api/cart', { data: { bookId: 3_000_000_000, quantity: 1 } });
    expect(response.status()).toBeGreaterThanOrEqual(400);
    expect(response.status()).toBeLessThan(500);
  });
});
