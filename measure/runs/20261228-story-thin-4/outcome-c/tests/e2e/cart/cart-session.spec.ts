import { test, expect, cartLines, signIn } from '../../../core/fixtures/cart.fixture';

// Every test starts as a guest with an empty cart
test.use({ storageState: { cookies: [], origins: [] } });

test.describe('Cart / Session changes', () => {
  test('@regression a guest who signs in on the way to checkout lands on checkout', async ({ page, createBook, account }) => {
    const book = await createBook();
    await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 1 } });
    await page.goto('/cart');
    await page.getByTestId('proceed-to-checkout-button').click();
    await page.getByTestId('login-email-input').fill(account.email);
    await page.getByTestId('login-password-input').fill(account.password);
    await page.getByTestId('login-submit-button').click();
    // Signing in worked; what is under test is where the shopper ends up
    await expect(page.getByTestId('nav-logout-button')).toBeVisible();
    await expect(page).toHaveURL(/\/checkout$/);
  });

  test('@regression move to cart after signing out in another tab does not report success', async ({ page, context, createBook, account }) => {
    const book = await createBook();
    await signIn(page.request, account);
    await page.request.post('/api/wishlist', { data: { bookId: book.id } });
    await page.goto('/wishlist');
    const move = page.getByTestId(`wishlist-move-${book.id}`);
    await expect(move).toBeVisible();

    const other = await context.newPage();
    await other.goto('/');
    await other.getByTestId('nav-logout-button').click();
    await expect(other.getByTestId('nav-login-button')).toBeVisible();

    await move.click();
    // Give a wrong success message the time to appear
    await page.waitForTimeout(1000);
    expect(await page.getByText('Moved to cart').count()).toBe(0);
  });

  test('@regression a line removed in another tab leaves the stale cart page', async ({ page, createBook }) => {
    const book = await createBook();
    const line = await (await page.request.post('/api/cart', { data: { bookId: book.id, quantity: 2 } })).json();
    await page.goto('/cart');
    const remove = page.getByTestId(`remove-cart-item-${line.id}`);
    await expect(remove).toBeVisible();
    await page.request.delete(`/api/cart/${line.id}`);
    expect(await cartLines(page.request)).toEqual([]);
    await remove.click();
    await expect(remove).toHaveCount(0);
  });
});
