# BUG-9: Cart page quantity field: 0, negative and fractional values and an erased field give no message, and 2.5 is saved as 2
Severity: minor - nothing is lost, but the person gets no answer and one value is changed silently.
Expectation (product owner, answer:r-xxxxxxxx/1, reply 5): in a cart row 1..stock and at most 999 are allowed; "Quantity outside this (0, negative, fractional) is refused with a clear message and the row does not change. The field must allow erasing the number and typing another."
Start: guest, cart with "1984" x1 (stock 15). Steps (each from the same start): type 0; type -2; type 2.5; erase the field.
Actual: 0 and -2: nothing happens, no message; 2.5: silently saved as 2; erased field: the page sends {"quantity":null} and the server answers 400 with no message shown to the person. Reproduced by the earlier checker (evidence/checkers/cart-qty-edges.png). Code: CartPage.handleUpdateQuantity `if (quantity < 1) return`.
Related but separate cause: BUG-3 (focus lost after each key, which also makes erasing and retyping unreliable).
Red test: none (UI). Origin: cannot be established. Duplicates: BUG-3 shares the field, not the cause.
