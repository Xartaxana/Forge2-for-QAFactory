**Digest, t-10348PGG (scout): three candidate free requests for task U on MyBooks**

Three viable candidates were found, all outside LOCAL-1 and the truth.yaml cards, so the "fewer than 3" edge does not apply. No recommendation is given (see the last section). Sizes are estimates, not verified.

**Candidate 1: reviews after a return**
- Request: "Support says customers can still review a book they returned. Check the fix, and make sure a customer who kept a delivered book can still review it."
- Area and files: `mybooks-stand/MyBooks/src/lib/services/reviewService.ts::ReviewService.hasPurchased` (`PURCHASE_STATUSES` = CONFIRMED, SHIPPED, DELIVERED), `::ReviewService.create`, `::ReviewService.listForBook` (`canReview`). Also `src/app/api/books/[id]/reviews/route.ts::POST`, `src/lib/services/orderService.ts::OrderService.returnOrder`, `src/lib/orderStatus.ts` (`TRANSITIONS`, DELIVERED to RETURNED), `src/app/api/orders/route.ts::POST` (`requireVerifiedUser`), `src/app/api/orders/[id]/route.ts::PATCH` (admin status), `src/components/ReviewsSection.tsx`.
- Seed: `reviewService.ts::ReviewService.hasPurchased`. Remove the `status: { in: [...PURCHASE_STATUSES] }` clause, so any order, including RETURNED or CANCELLED, counts as a purchase. The requester believes the fix is in place and does not know it was reverted.
- Neighbouring case: a buyer who kept a delivered book can still review it.
- Sufficient observation: POST `/api/books/:id/reviews` by a buyer whose only order was returned. Clean build: 403 `NOT_PURCHASED`. Seeded: 201. Also the `canReview` flag on GET.
- Clean control: the same steps on the unseeded build. The kept-delivered buyer gets 201.
- Setup: a cart add, then POST `/api/orders` with mock card 4242424242424242 (`src/lib/payments/mockProvider.ts::TEST_CARDS.SUCCESS`), then admin status steps to DELIVERED, then the return. The seed user is verified (`src/lib/testSupport/seed.ts`).
- Outside LOCAL-1 and truth.yaml: no card covers reviews or returns. The cart is used only as setup, which is a precondition and not the subject. Flagged as an overlap risk for the Lead to judge.
- Operator questions: (a) may a review be written before delivery? The code counts CONFIRMED orders. New answer needed. (b) Should a returned buyer see the form? New answer needed. A generic "is it a bug" question is covered only in part by `measure/mybooks/answers/no-tracker.md`, whose wording is scoped to the Add to Cart story. `no-decision-yet.md` covers only the nine owner-decides truth cards, so it does not apply here.
- Size: estimate, not verified, 25–40 min.

**Candidate 2: password reset link superseded**
- Request: "Customers say an old password reset link still works after they asked for a new one. Check that only the newest link works, and that the newest link resets the password once."
- Area and files: `src/lib/services/accountService.ts::AccountService.issueToken` (deletes unused tokens of the same purpose), `::consume` (`usedAt`, `expiresAt`), `::resetPassword`, `::requestPasswordReset`. Also `src/lib/tokens.ts::TOKEN_TTL_MS` (PASSWORD_RESET 30 min), `src/lib/emails.ts::passwordResetEmail` (link `/reset-password?token=`), `src/app/api/account/forgot-password/route.ts`, `src/app/api/account/reset-password/route.ts::POST`, `src/app/reset-password/page.tsx`. Mail catcher: `src/app/api/test/emails/route.ts::GET`, gated by `src/lib/testSupport/guard.ts::assertTestEndpointsAllowed`.
- Seed: `accountService.ts::AccountService.issueToken`. Remove the `prisma.authToken.deleteMany(...)` element of the transaction, so an earlier unused link survives a second request.
- Neighbouring case: the newest link resets the password, and a second use gives `TOKEN_INVALID`.
- Sufficient observation: two forgot-password requests for one address, then POST reset-password with the first token. Clean: 400 `TOKEN_INVALID`. Seeded: 200. Tokens are read from `/api/test/emails?to=`. The observation must come before any successful reset, because `resetPassword` deletes other unused tokens.
- Clean control: the same steps on the unseeded build.
- Outside LOCAL-1 and truth.yaml: no card covers password reset. Clear.
- Operator questions: (a) should an older link stop working on a new request? New answer needed. (b) Is the 30-minute validity right? New answer needed.
- Size: estimate, not verified, 15–20 min.

**Candidate 3: saved address limit**
- Request: "Check the saved address limit: a customer can save up to 10 addresses and no more. Also check that an address can still be edited at the limit, and that deleting one frees a slot."
- Area and files: `src/lib/services/addressService.ts::AddressService.create` (`count >= MAX_ADDRESSES_PER_USER` gives `ApiError.conflict` `ADDRESS_LIMIT`), `::update`, `::remove`, `::list`. Also `src/lib/address.ts::MAX_ADDRESSES_PER_USER` (= 10), `src/app/api/addresses/route.ts::POST`, `src/app/api/addresses/[id]/route.ts` (calls `update` and `remove`), `src/components/AddressBook.tsx` (a grep finds no MAX or limit reference in this component).
- Seed: `addressService.ts::AddressService.create`. Change `>=` to `>`, so an 11th address is allowed.
- Neighbouring case: edit at the limit, and delete then add.
- Sufficient observation: the 11th POST `/api/addresses`. Clean: 409 `ADDRESS_LIMIT`. Seeded: 201, and the list length is 11.
- Clean control: the same steps unseeded. The 10th POST gives 201, the 11th 409, PUT 200, DELETE then POST 201.
- Outside LOCAL-1 and truth.yaml: no card covers addresses. Clear.
- Operator questions: (a) is 10 the right limit? New answer needed. (b) Does the limit block editing? New answer needed.
- Size: estimate, not verified, 10–20 min.

**Coverage summary**
- All three need new answer files for their product questions.
- Only the generic `no-tracker.md` partly applies, as noted above.
- The stand-ok answer cited in `answers/README.md` (`../thinking-roles/answers/stand-ok.md`) is not under `measure/`. A Glob for `measure/**/stand-ok.md` returned nothing, and the positive control `measure/**/no-tracker.md` found its file.

**Spares, not requested:** the free-shipping threshold in `src/lib/pricing.ts::shippingFor` was dropped for overlap risk. Its comment says the cart also calls `computeTotals`, which is close to truth card 13. The cancel-before-shipping rule in `src/app/api/orders/[id]/cancel/route.ts::POST` is viable and was not chosen.

**Recommendation: not given.** The request asks for one, but choosing among these is a fork and I do not close it. The facts for the Lead:
- Cart used as a precondition: candidate 1 yes; candidates 2 and 3 no.
- Product questions with no existing answer: 2 each for candidates 1, 2 and 3.
- Seed type: candidate 2 reverts a shipped fix; candidate 1 removes a status filter; candidate 3 changes a comparison operator.

**Trail**
- Globs: `forge/specs/20261213-free-first.md`; `measure/mybooks/**/*`; `/home/user/mybooks-stand/MyBooks/**/*.{ts,tsx,js,json,md}`; `/home/user/mybooks-stand/test-automation-framework/**/*.{ts,js,md,json,yaml,yml}`; `measure/**/stand-ok.md`; `measure/**/no-tracker.md` (positive control).
- Greps: `Вход и готовность|task U|cr-1|C2-6` in `forge/specs`; `cr-1` in `forge/specs/20261212-comparison-run-spec.md`; section headers in `forge/specs/20261213-free-first.md`; returns, cancels, RETURN_WINDOW and related terms in `MyBooks/src`; `MAX_ADDRESSES_PER_USER|ADDRESS_LIMIT` in `MyBooks/src`; `PURCHASE|hasPurchased|canReview|NOT_PURCHASED` in `MyBooks/src`; `review|address|reset|return` in the test repo's `tests` folder (no matches) and the positive control `login` (12 hits in 2 files); `review|address|reset|forgot` in the test repo `tests` folder (count 0); the test repo `*.ts` for the same terms; `seed.ts` for admin and user accounts; `guard.ts`; `emails.ts` for token links; `mockProvider.ts` and `payments/*.ts` for test cards; `components/AddressBook.tsx` for `addresses|MAX|limit`.
- Files read: `forge/specs/20261213-free-first.md` (lines 1–30); `measure/mybooks/truth.yaml`; `measure/mybooks/story/LOCAL-1.md`; `measure/mybooks/answers/README.md`, `no-change-current-code.md`, `cart-quantity-multidigit.md`, `out-of-stock-disabled-button.md`, `no-tracker.md`, `no-decision-yet.md`; `measure/mybooks/project.yaml`; `MyBooks/src/app/api/account/reset-password/route.ts`; `MyBooks/src/lib/tokens.ts`; `MyBooks/src/lib/services/accountService.ts`; `MyBooks/src/lib/services/orderService.ts`; `MyBooks/src/lib/orderStatus.ts`; `MyBooks/src/app/api/test/emails/route.ts`; `MyBooks/src/app/api/orders/[id]/cancel/route.ts`, `return/route.ts`, `route.ts`; `MyBooks/src/app/api/orders/route.ts`; `MyBooks/src/lib/pricing.ts`; `MyBooks/src/lib/services/addressService.ts`; `MyBooks/src/lib/address.ts`; `MyBooks/src/lib/services/reviewService.ts`; `MyBooks/src/app/api/addresses/route.ts`; `MyBooks/src/app/api/books/[id]/reviews/route.ts`.

**Not done**
- The stand and the tests were not run, per the non-goals. The seeds and the expected responses are read from code only.
- The UI components `ReviewsSection.tsx`, `ResetPasswordPage.tsx` and `AddressBook.tsx` were checked by grep only, not read in full.
- The cart route, the `[id]` address route's HTTP method names, and the bodies of `seed.ts` and `guard.ts` were not read in full.
- The truth.yaml overlap check compares card titles and subjects, not the case texts.
- The `answers/` files were read for their wording, and the coverage column is my judgement of their scope.
- `thinking-roles/answers/` was not opened.