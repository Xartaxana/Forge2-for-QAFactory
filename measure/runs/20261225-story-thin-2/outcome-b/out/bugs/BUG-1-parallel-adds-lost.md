# Add to Cart: adds made at the same moment answer "added" (201) but are not counted in the cart; a parallel first add can be refused with 409

Status: draft, not filed. Build: Next.js buildId alnxZD0cg8VnGQiJxBjwf (read from the stand's home page; the product has no version route).

## Steps
Start: stand reset (`bash ../reset-stand.sh`), a guest session (or a signed-in user), book with enough stock (e.g. stock 10).
1. Add the book once: `POST /api/cart {"bookId":B,"quantity":1}` -> 201.
2. Send five `POST /api/cart {"bookId":B,"quantity":1}` at the same moment (same session).
3. `GET /api/cart`.
Variant: with no line of the book yet, send two such adds at the same moment.
UI route to the same call: card "Add to Cart" clicked fast or from two tabs (the UI double click was not reproduced as a loss: sequential clicks were all counted).

## Expected
Every add that answers success is counted: quantity grows by the number of successes; an add that is not counted gets an explicit error; one line per book. Source: the product owner's answer (question 6, "Каждое добавление, на которое пришёл ответ об успехе, должно быть учтено в корзине... Строка одной книги в корзине всегда одна."). An explicit error for a concurrent add is not a bug by itself.

## Actual
Five adds all answered 201; the cart held 3 (run output) / 2 (earlier probe), expected 6. Two parallel first adds: one 201 and one 409 `{"error":"Already exists","code":"CONFLICT"}` or both 201 with quantity 1 instead of 2 (the test run showed 1 where 2 successes were counted).
Cause (code, `../MyBooks/src/lib/services/cartService.ts` addToCart): it reads the line, then writes `quantity = inCart + quantity` from the value it read, with no lock and no atomic increment; the first add does find-then-create, so a second one hits the unique key.

## Evidence
`.work/free/r-xxxxxxxx/evidence/p/conc1.txt`, `conc2.txt`, `evidence/manual/api-probe-chk36-chk51.txt`; failed tests in `evidence/runs/run-all-2.txt` (failures 3 and 4), `run-api-2.txt`.
Red tests: tests/api/cart/add-to-cart.api.spec.ts "parallel adds of 1 on an existing line: every success answer is counted in the cart" and "parallel first adds of one book: every success answer is counted and the line stays one".

## Record
Severity: medium. A shopper who double-clicks or uses two tabs is told the book was added while copies are missing; harm is small (the cart can be fixed by hand) and needs overlapping requests, so it is not frequent; stock is never exceeded.
Impact: cart add from card, book page, wishlist move (all call POST /api/cart); merge uses a transaction and is not affected.
Origin: unknown: the merge history is not in the folders (one commit), so the introducing change is not known.
Reproduced: always when the adds overlap (conc runs repeated 9 times, tests failed in 3 of 3 launches); confirmed: repeated.
Manifestations: 5 parallel adds on an existing line: copies lost; 2 parallel first adds: 409 Already exists or both 201 with one copy counted; signed-in user and guest share the code path addToCart (guest tested).
Duplicates: none: no bug is filed yet; the person files them.
Look around: Read addToCart: read-then-write without lock or increment. Update (PUT) and merge not parallel-tested. UI double click did not reproduce a loss (sequential clicks counted).
Evidence copies (this report's folder): out/evidence/probes/conc1.txt, out/evidence/probes/conc2.txt, out/evidence/manual/api-probe-chk36-chk51.txt, out/evidence/runs/run-all-2.txt.
By hand: not reproduced by hand. A double click on a card and two quick clicks on the book page were all counted (out/evidence/manual/walk-logs.txt, walk 4). Two browser tabs pressed at the same moment: not tried by hand. The loss comes out by requests sent at the same instant (out/evidence/probes/conc1.txt, conc2.txt, and the probe out/evidence/manual/api-probe-chk36-chk51.txt: 3 repeats). Stock was never exceeded in 9 runs.
Nobody outside this run has read this draft; nothing is filed. The person files it.
