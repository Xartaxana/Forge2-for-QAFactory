# On a phone the pop-up notice covers the Cart link and its counter

- Severity: minor (product owner).
- Impact: the cart cannot be seen or opened while the notice is shown, about 4 seconds.
- Requirement: A notice must not hide the Cart link and its counter, on a phone screen too.
- Expectation from: product owner's answer (question 6, item 3)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Window 375 px wide.

## Steps
1. Add a book (success notice), or add one the stock does not allow (refusal notice)

## Expected
Cart link and counter stay uncovered.

## Actual
The notice lies over both.

## Breaks at
the notice's position.

## Cause (from reading the code)
sonner Toaster at top-center, over the navigation (AppProviders.tsx).

## Looked around
At 1280 px only the Home link is covered, which the owner accepts.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/refusals_and_failures.spec.ts --project=chromium --retries=0 -g "on a phone"` (both rows red)

## Evidence
- out/evidence/run-fix-2.txt
- out/evidence/p3-m-narrow-card-added.png
