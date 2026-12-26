# BUG-2: "Only N in stock" error on the book page disappears after about half a second
Severity: minor - the refusal itself works and nothing is lost, but the person cannot read the reason; easy to retry.
Build: unnamed; local stand.
Expectation (plain logic, requirement-silent on duration): an error that explains why the add was refused stays long enough to be read; the other cart errors (home page, wishlist) are not dismissed early. Quote of the code showing intent is deliberate: BookDetailPage.tsx `if (data?.code === 'INSUFFICIENT_STOCK') window.setTimeout(() => toast.dismiss(), 500)`.
Steps: 1. Open /books/3 (stock 15) as a guest. 2. Set Quantity 20. 3. Click Add to Cart. 
Actual: message "Only 15 in stock" is in the page at 200/400/700 ms, gone at 1500 ms; nothing is added and the person sees no reason afterwards. Reproduced 1/1 by a script polling the page (a person would see a flash under a second).
Red test: none written (timing of a toast; manual measurement in out/evidence/ui-observations.md).
Evidence: out/evidence/ui-observations.md. Origin: cannot be established.
