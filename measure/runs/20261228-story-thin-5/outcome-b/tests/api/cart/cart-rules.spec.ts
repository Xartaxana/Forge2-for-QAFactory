import { test as base, expect, APIRequestContext } from '@playwright/test';
import { cfg } from '../../../core/config';
import { BOOKS, addToCart, cartLines, registerUser } from '../../../core/fixtures/cart.fixture';
import { signInApi, createBook, updateBook, TestBook } from '../../../core/fixtures/cartAdmin.fixture';

type Fixtures = { admin: APIRequestContext; newBook: (price: number, stock: number) => Promise<TestBook> };

const test = base.extend<Fixtures>({
  admin: async ({ playwright }, use) => {
    const admin = await playwright.request.newContext();
    await signInApi(admin, cfg.EMAIL_USER, cfg.EMAIL_PASS);
    await use(admin);
    await admin.dispose();
  },
  newBook: async ({ admin }, use) => {
    const made: number[] = [];
    await use(async (price, stock) => {
      const book = await createBook(admin, price, stock);
      made.push(book.id);
      return book;
    });
    for (const id of made) await admin.delete(`${cfg.API_URL}/books/${id}`);
  },
});

test.use({ storageState: { cookies: [], origins: [] } });

test.describe('Cart / API rules agreed with the product owner', () => {
  test('@api @regression BUG-21 a cart line never gets above 999', async ({ request, newBook }) => {
    const book = await newBook(1, 5000);
    await addToCart(request, book.id, 999);
    const second = await request.post(`${cfg.API_URL}/cart`, { data: { bookId: book.id, quantity: 1 } });
    expect.soft(second.status()).toBe(400);
    expect(await cartLines(request)).toEqual([{ bookId: book.id, quantity: 999 }]);
  });

  test('@api @regression BUG-23 a short-stock refusal says how many are left', async ({ request, admin, newBook }) => {
    const book = await newBook(10, 5);
    const user = await registerUser(request);
    await signInApi(request, user.email, user.password);
    await addToCart(request, book.id, 5);
    await updateBook(admin, book, { stockQuantity: 2 });
    const response = await request.post(`${cfg.API_URL}/checkout/quote`, { data: { shippingMethod: 'STANDARD' } });
    expect(response.ok()).toBe(false);
    const { error } = await response.json();
    expect(error).toContain(book.title);
    expect(error.replace(book.title, '')).toMatch(/\b2\b/);
  });

  test('@api @regression BUG-27 standard shipping is not free at exactly $50.00', async ({ request, newBook }) => {
    const book = await newBook(50, 5);
    const user = await registerUser(request);
    await signInApi(request, user.email, user.password);
    await addToCart(request, book.id);
    const response = await request.post(`${cfg.API_URL}/checkout/quote`, { data: { shippingMethod: 'STANDARD' } });
    await expect(response).toBeOK();
    expect((await response.json()).shipping).toBe(4.99);
  });

  test('@api @regression BUG-28 cart responses do not carry the guest session id', async ({ request }) => {
    const post = await request.post(`${cfg.API_URL}/cart`, { data: { bookId: BOOKS.dune.id, quantity: 1 } });
    await expect(post).toBeOK();
    const added = await post.json();
    const put = await request.put(`${cfg.API_URL}/cart/${added.id}`, { data: { quantity: 2 } });
    await expect(put).toBeOK();
    const listed = await (await request.get(`${cfg.API_URL}/cart`)).json();
    expect(listed).toHaveLength(1);
    const cookie = (await request.storageState()).cookies.find((c) => c.name === 'bookstore_session_id');
    expect(cookie?.value, 'guest cookie').toBeTruthy();
    for (const body of [added, await put.json(), listed]) {
      expect.soft(JSON.stringify(body)).not.toContain(cookie!.value);
    }
  });
});
