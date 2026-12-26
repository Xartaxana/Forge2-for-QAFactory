# BUG-3: Cart page quantity field loses focus after each typed digit, so multi-digit quantities cannot be typed
Severity: minor - the value is saved correctly for the first key and the spinner arrows work, but typing e.g. 12 or 50 key by key loses the next keys.
Build: unnamed; local stand.
Expectation (plain logic): typing into a field keeps focus and the whole value.
Steps (guest, one item "1984" in cart): 1. Open /cart. 2. Click the Quantity field (value 1). 3. Press End, then key "2".
Expected: value 12, field still focused. Actual: value 12 saved (subtotal $167.88, badge 12) but document.activeElement is not the field; a following key is lost. With Backspace, "5", "0" the final value was 1 and total $13.99, i.e. the typed 50 was lost. Reproduced 2/2.
Cause (code): CartPage.handleUpdateQuantity calls loadCart(), which sets loading=true and replaces the list with a skeleton, remounting the input.
Red test: none written (UI keyed typing; evidence out/evidence/ui-observations.md).
Origin: cannot be established.
