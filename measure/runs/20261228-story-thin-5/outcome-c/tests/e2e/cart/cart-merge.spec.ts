import { ShopApi } from '../../../core/api/ShopApi';
import { cfg } from '../../../core/config';
import { expect, test } from '../../../core/fixtures/shop.fixture';
import { HomePage } from '../../../core/pages/HomePage';
import { LoginPage } from '../../../core/pages/LoginPage';

// The shopper starts as a guest, not with the admin session of global-setup
test.use({ storageState: { cookies: [], origins: [] } });

type Title = 'A' | 'B' | 'C' | 'D';

const guestCart: Array<[Title, number]> = [['B', 1], ['C', 2], ['D', 3]];

const cases: Array<{ name: string; accountCart: Array<[Title, number]>; expected: Partial<Record<Title, number>>; count: number }> = [
  {
    name: ' account cart already has other books',
    accountCart: [['A', 1], ['B', 3], ['D', 1]],
    expected: { A: 1, B: 3, C: 2, D: 3 },
    count: 9,
  },
  {
    name: ' control: account cart is empty',
    accountCart: [],
    expected: { B: 1, C: 2, D: 3 },
    count: 6,
  },
];

test.describe('Cart: guest cart merge at sign-in', () => {
  for (const { name, accountCart, expected, count } of cases) {
    test(`@regression @smoke ${name}`, async ({ page, shop }) => {
      const books = {
        A: await shop.createBook('merge A', 10),
        B: await shop.createBook('merge B', 10),
        C: await shop.createBook('merge C', 10),
        D: await shop.createBook('merge D', 10),
      };
      const account = await shop.createShopper(accountCart.map(([title, quantity]) => [books[title], quantity]));
      const guest = new ShopApi(page.request);
      for (const [title, quantity] of guestCart) await guest.addToCart(books[title].id, quantity);

      const loginPage = new LoginPage(page);
      const homePage = new HomePage(page);
      await page.goto(cfg.BASE_URL);
      await loginPage.login(account.email, account.password);
      // The merge request is finished before this message is shown
      await expect(loginPage.successToast).toBeVisible();

      const lines = await guest.cartLines();
      for (const [title, quantity] of Object.entries(expected)) {
        expect
          .soft(
            lines.filter((line) => line.bookId === books[title as Title].id).map((line) => line.quantity),
            `after sign-in the cart holds book ${title} as one line of ${quantity}`,
          )
          .toEqual([quantity]);
      }
      await expect.soft(homePage.cartCountBadge, `navigation counter shows ${count}`).toHaveText(String(count));
    });
  }
});
