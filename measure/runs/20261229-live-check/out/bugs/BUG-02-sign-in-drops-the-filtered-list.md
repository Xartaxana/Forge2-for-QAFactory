# Signing in from the filtered list leads to the unfiltered first page

**Requirement:** added by the product owner for this story: "when I sign in from the filtered list, I come back to the same list with the filter still on."

**Severity:** minor. It happens on every sign-in with the Login button from a filtered list; pressing Back twice brings the list back, or the filters can be set again.

**Impact:** the shopper loses the box, the other filters and the page, and sees sold-out books again.

**Origin:** was there before, by the record of the change: the story does not touch the sign-in page or the navigation (`git diff --stat main..story/MB-214`). The same steps were not run on `main`.

**Build:** Next.js buildId FydYqXbpZKESfhOujHOfF. **Stand:** local, http://localhost:3001, seeded data.

**Start:** a guest with the stand's regular user account at hand.

**Steps**
1. On the catalogue choose Mystery and tick "In stock only".
2. Press Login.
3. Sign in.

**Expected:** the same list (`/?category=mystery&inStock=true`), box on.

**Actual:** `/`, box off, "All Books (38)".

**Breaks at:** step 2: the Login button opens `/login` with no return address, and the sign-in page then goes to `/`. Control: signing in at `/login?callbackUrl=%2F%3Fcategory%3Dmystery%26inStock%3Dtrue` returns to the filtered list with the box on.

**Ways it shows**
- Box alone (`/?inStock=true`).
- Box with a category (`/?category=mystery&inStock=true`).
- Box on page 2 (`/?inStock=true&page=2`).
- Without the box (`/?category=mystery`) the other filters are lost the same way.

**Evidence:** `out/evidence/31-signin-b-before.png`, `31-signin-b-after.png`, `31-signin-return.txt`, `33-signin-neighbours.txt`, `33-signin-control.png`, `run-03.txt`.

**Red test:** `tests/e2e/catalog/in_stock_filter.spec.ts`, "@regression signing in from the filtered list returns to it with "In stock only" on":
`npx playwright test tests/e2e/catalog -g "signing in from the filtered list" --project=chromium`

**Not tried:** registering a new account from the filtered list; the admin account.

**Duplicates:** this story's other bug is a different cause; the project's tracker was not searched: it cannot be reached from the stand.
