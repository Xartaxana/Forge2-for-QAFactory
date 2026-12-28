import { test, expect, signIn } from '../../../core/fixtures/cart.fixture';
import { cfg } from '../../../core/config';

// Both tests use the seeded shopper's one cart, so they must not overlap
test.describe.configure({ mode: 'default' });
test.use({ storageState: { cookies: [], origins: [] } });

const shopper = { email: cfg.USER_EMAIL ?? '', password: cfg.USER_PASSWORD ?? '' };
const card = { number: '4242424242424242', expMonth: 12, expYear: new Date().getFullYear() + 3, cvc: '123' };
const order = { customerName: 'QA', customerEmail: 'qa@example.com', customerAddress: '1 Test Street, Town', shippingMethod: 'STANDARD', card };

test.describe('Cart / Checkout from the cart', () => {
  test.beforeEach(async ({ page }) => {
    await signIn(page.request, shopper);
    await page.request.delete('/api/cart');
  });

  test('@regression one cart cannot be ordered twice at the same moment', async ({ page, createBook }) => {
    const book = await createBook();
    const count = async (): Promise<number> => {
      const orders = await (await page.request.get('/api/orders')).json();
      return (orders.items ?? orders).length;
    };
    // A race: one attempt can come out right by luck, so it is tried several times
    for (let attempt = 0; attempt < 5; attempt++) {
      await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
      const before = await count();
      await Promise.all([1, 2].map(() => page.request.post('/api/orders', { data: order })));
      expect((await count()) - before).toBe(1);
    }
  });

  test('@regression the shopper is not charged a total they were not shown', async ({ page, createBook, updateBook }) => {
    const book = await createBook({ price: 20 });
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    await page.goto('/checkout');
    const total = page.getByTestId('summary-total');
    await expect(total).toBeVisible();
    const shown = Number((await total.innerText()).replace(/[^0-9.]/g, ''));
    await page.getByTestId('checkout-address-input').fill('1 Test Street, Town');
    await page.getByTestId('card-number-input').fill(card.number);
    await page.getByTestId('card-expiry-input').fill(`12/${String(card.expYear).slice(-2)}`);
    await page.getByTestId('card-cvc-input').fill(card.cvc);
    await updateBook(book.id, { price: 90 });

    const answer = page.waitForResponse((r) => r.url().endsWith('/api/orders') && r.request().method() === 'POST');
    await page.getByTestId('place-order-button').click();
    const response = await answer;

    // Refusing the order and asking to confirm the new price is fine; charging it silently is not
    if (response.ok()) expect((await response.json()).totalAmount).toBe(shown);
  });
});
