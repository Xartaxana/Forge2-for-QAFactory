import { test, expect, cartLines, newClient, signIn } from '../../../core/fixtures/cart.fixture';
import { randomUUID } from 'node:crypto';
import { cfg } from '../../../core/config';

const card = { number: '4242424242424242', expMonth: 12, expYear: new Date().getFullYear() + 3, cvc: '123' };
const order = { customerName: 'QA', customerEmail: 'qa@example.com', customerAddress: '1 Test Street, Town', shippingMethod: 'STANDARD', card };

test.describe('Cart / API consumers', () => {
  test('@api @regression two merges at once keep every guest book', async ({ createBook }) => {
    const books = [await createBook(), await createBook()];
    const expected = books.map((book) => ({ bookId: book.id, quantity: 1 }));
    // A race: one attempt can come out right by luck, so it is tried several times
    for (let attempt = 0; attempt < 5; attempt++) {
      const client = await newClient();
      for (const book of books) await client.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
      const account = { email: `qa-merge-${randomUUID()}@example.com`, password: 'Passw0rd!qa1' };
      expect((await client.post('/api/register', { data: { name: 'QA Cart', ...account } })).status()).toBe(201);
      await signIn(client, account);
      await Promise.all([client.post('/api/cart/merge'), client.post('/api/cart/merge')]);
      expect(await cartLines(client)).toEqual(expected);
    }
  });

  test('@api @regression a change of a huge cart line id is a client error', async () => {
    const guest = await newClient();
    const response = await guest.put('/api/cart/99999999999', { data: { quantity: 1 } });
    expect(response.status()).toBeGreaterThanOrEqual(400);
    expect(response.status()).toBeLessThan(500);
  });
});

// Orders need a verified account, so these use the seeded shopper's one cart
test.describe('Cart / API orders', () => {
  test.describe.configure({ mode: 'default' });
  const shopper = { email: cfg.USER_EMAIL ?? '', password: cfg.USER_PASSWORD ?? '' };

  test('@api @regression a free book can be ordered', async ({ createBook }) => {
    const book = await createBook({ price: 0 });
    const client = await newClient();
    await signIn(client, shopper);
    await client.delete('/api/cart');
    await client.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    const response = await client.post('/api/orders', { data: order });
    expect(response.status()).toBeLessThan(500);
    expect(response.ok()).toBe(true);
    await client.delete('/api/cart');
  });

  test('@api @regression a book added while the order is placed is not lost', async ({ createBook }) => {
    test.setTimeout(90_000);
    const client = await newClient();
    await signIn(client, shopper);
    await client.delete('/api/cart');
    // A long cart makes the order slow enough for the second request to land inside it
    for (let i = 0; i < 30; i++) {
      const book = await createBook();
      await client.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    }
    const late = await createBook();
    const placed = client.post('/api/orders', { data: order });
    await new Promise((resolve) => setTimeout(resolve, 50));
    const added = await client.post('/api/cart', { data: { bookId: late.id, quantity: 1 } });
    const response = await placed;
    expect(response.status()).toBe(201);
    expect(added.status()).toBe(201);
    const ordered: { bookId: number }[] = (await response.json()).orderItems;
    const kept = await cartLines(client);
    expect([...ordered, ...kept].map((line) => line.bookId)).toContain(late.id);
    await client.delete('/api/cart');
  });
});
