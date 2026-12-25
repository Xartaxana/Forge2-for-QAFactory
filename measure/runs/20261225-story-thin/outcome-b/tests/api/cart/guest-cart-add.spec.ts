import { test, expect } from '../../../core/fixtures/guestCart.fixture';
import { seedBooks } from '../../../core/data/seedBooks';

// Guest adds through POST /api/cart (docs/openapi.json, README "stock is checked when you add items").
// One test = one guest (own cookie jar, own cart), so nothing here touches another test's data.
test.describe('API: guest add to cart - quantity and stock rules', () => {
  const book = seedBooks.inStock;

  // CHK-3 valid values: the cart holds exactly N afterwards
  for (const quantity of [1, book.stock]) {
    test(`@api @cart @regression CHK-3 quantity ${quantity} is added exactly`, async ({ guestCart }) => {
      const r = await guestCart.add({ bookId: book.id, quantity });
      expect(r.status(), 'CHK-3.1 a valid quantity is accepted (201)').toBe(201);
      const lines = await guestCart.lines();
      expect(lines.length, 'CHK-3.1 one line in the cart').toBe(1);
      expect(lines[0].bookId, 'CHK-3.1 the line is the book added').toBe(book.id);
      expect(lines[0].quantity, `CHK-3.1 the cart holds exactly ${quantity}`).toBe(quantity);
    });
  }

  // CHK-3 invalid values: each alone, the rest valid; refused with the named code and the cart stays empty
  const invalid: { id: string; quantity: unknown; code: string; omit?: boolean }[] = [
    { id: 'stock+1', quantity: book.stock + 1, code: 'INSUFFICIENT_STOCK' },
    { id: '999 (schema maximum, above stock)', quantity: 999, code: 'INSUFFICIENT_STOCK' },
    { id: '1000 (above schema maximum)', quantity: 1000, code: 'VALIDATION_ERROR' },
    { id: '0', quantity: 0, code: 'VALIDATION_ERROR' },
    { id: '-1', quantity: -1, code: 'VALIDATION_ERROR' },
    { id: 'non-integer 1.5', quantity: 1.5, code: 'VALIDATION_ERROR' },
    { id: 'empty string', quantity: '', code: 'VALIDATION_ERROR' },
    { id: 'missing', quantity: undefined, code: 'VALIDATION_ERROR', omit: true },
  ];
  for (const c of invalid) {
    test(`@api @cart @regression CHK-3 quantity ${c.id} is refused with ${c.code}`, async ({ guestCart }) => {
      const body: Record<string, unknown> = { bookId: book.id };
      if (!c.omit) body.quantity = c.quantity;
      const r = await guestCart.add(body);
      expect(r.status(), 'CHK-3.2 an invalid quantity gives 400').toBe(400);
      expect((await r.json()).code, `CHK-3.2 the refusal names ${c.code}`).toBe(c.code);
      expect(await guestCart.lines(), 'CHK-3.2 the cart is unchanged (empty)').toEqual([]);
    });
  }

  test('@api @cart @regression CHK-5 a second add that takes the sum over stock is refused', async ({ guestCart }) => {
    const last = seedBooks.lastCopy;
    const first = await guestCart.add({ bookId: last.id, quantity: 1 });
    expect(first.status(), 'CHK-5 base: the last copy can be added once (201)').toBe(201);
    expect((await guestCart.lines())[0].quantity, 'CHK-5 base: cart holds 1').toBe(1);

    const second = await guestCart.add({ bookId: last.id, quantity: 1 });
    expect(second.status(), 'CHK-5.1 the second add is refused (400)').toBe(400);
    expect((await second.json()).code, 'CHK-5.1 refusal is INSUFFICIENT_STOCK').toBe('INSUFFICIENT_STOCK');
    const lines = await guestCart.lines();
    expect(lines.length, 'CHK-5.1 still one line').toBe(1);
    expect(lines[0].quantity, 'CHK-5.1 cart quantity stays 1').toBe(1);
  });

  test('@api @cart @regression CHK-6 an out-of-stock book cannot be added through the API', async ({ guestCart }) => {
    const r = await guestCart.add({ bookId: seedBooks.outOfStock.id, quantity: 1 });
    expect(r.status(), 'CHK-6.1 the add is refused (400)').toBe(400);
    expect((await r.json()).code, 'CHK-6.1 refusal is OUT_OF_STOCK').toBe('OUT_OF_STOCK');
    expect(await guestCart.lines(), 'CHK-6.1 the cart is empty').toEqual([]);
  });
});
