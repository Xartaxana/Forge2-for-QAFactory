import { test, expect, cartOf, quantities, addViaBrowser } from '../../../core/fixtures/cart.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';

test.describe('E2E: Repeated add',  => {
  test('@regression @e2e @cart every confirmed quick click on a card is counted', async ({ page, shop }) => {
    await shop.signedIn(page);
    const book = await shop.book({ stockQuantity: 20 });
    await addViaBrowser(page, book.id, 1);
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    const answers: number[] = [];
    page.on('response', (r) => { if (r.url.endsWith('/api/cart') && r.request.method === 'POST') answers.push(r.status); });

    // Five clicks one after another at the same spot, without waiting for any answer
    await catalog.addButton(book.id).scrollIntoViewIfNeeded;
    const box = (await catalog.addButton(book.id).boundingBox)!;
    for (let i = 0; i < 5; i++) await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await expect.poll( => answers.length).toBe(5);
    const accepted = answers.filter((status) => status === 201).length;
    expect(quantities(await cartOf(page))).toEqual({ [book.id]: 1 + accepted });
  });

  test('@regression @e2e @cart a double click on a card keeps the cart equal to the successes', async ({ page, shop }) => {
    await shop.signedIn(page);
    const book = await shop.book;
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    const answers: number[] = [];
    page.on('response', (r) => { if (r.url.endsWith('/api/cart') && r.request.method === 'POST') answers.push(r.status); });

    await catalog.addButton(book.id).dblclick({ delay: 75 });
    await expect.poll( => answers.length).toBe(2);
    const lines = await cartOf(page);
    expect(lines).toHaveLength(1);
    expect(lines[0].quantity).toBe(answers.filter((status) => status === 201).length);
  });

  test('@regression @e2e @cart a double click on Move to cart keeps the cart equal to the successes', async ({ page, shop }) => {
    await shop.signedIn(page);
    const book = await shop.book;
    await page.request.post('/api/wishlist', { data: { bookId: book.id } });
    const wishlist = new WishlistPage(page);
    await wishlist.open;
    const answers: number[] = [];
    page.on('response', (r) => { if (r.url.endsWith('/api/cart') && r.request.method === 'POST') answers.push(r.status); });

    await wishlist.moveButton(book.id).dblclick({ delay: 75 });
    await expect(wishlist.item(book.id)).toBeHidden;
    await expect.poll( => answers.length).toBeGreaterThan(0);
    await page.waitForTimeout(500);
    const lines = await cartOf(page);
    expect(lines).toHaveLength(1);
    expect(lines[0].quantity).toBe(answers.filter((status) => status === 201).length);
  });
});
