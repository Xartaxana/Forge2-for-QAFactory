# Questions to the product owner: Add to Cart

"By the code" means read from the sources.

## Answered: before testing

1. Out of stock: ticket XPANBFLFA-44 expects a message after a click on "Add to Cart"; by the code the button is disabled and labelled "Out of Stock". **Answer:** the disabled button is correct.
2. Price of a book already in the cart after an admin changes it. **Answer:** the cart price changes too.
3. Stock drops below the cart quantity. **Answer:** the cart page warns the shopper (no warning is a minor bug); refusal at checkout is right.
4. By the code, adding from the catalog drops the category and returns to page 1. **Answer:** adding must not change the shopper's place: the category and the page stay.
5. Rules not written down (visible refusals, private carts, kept quantities, "Move to cart", admin use, icon counts copies). **Answer:** all confirmed, with two corrections:
   - a connection dropped during an add: a message is not enough, the system must complete the action;
   - two presses of "Move to cart", also on a slow connection, put one copy; two copies are a minor bug.
6. The 22 "tested by" issues of the ticket cannot be opened. **Answer:** no export will be sent; go on without them and say so in the report.

## Answered: on the check plan

7. A connection dropped during an add: how far must completion reach? **Answer:** also after a reload or on the next visit.
8. May a cart line exceed 999 copies when added in parts? **Answer:** no; not a realistic case.
9. May an add after the session ended go silently into a guest cart? **Answer:** no; the shopper must be asked to sign in.
10. Must the shopper be told when sign-in lowers or drops books? **Answer:** yes; a silent change is a bug of low severity.
11. A price changes while checkout is open and the shopper pays. **Answer:** charging a sum that was not on the screen, with no warning, is a bug.

## Answered: after testing

12. A book added in another tab while checkout is open is charged. **Answer:** the same rule applies; it is a bug.
13. A line removed in one tab stays on screen in another. **Answer:** acceptable; a message refusing the change is enough.
14. On a phone the "added to cart" notice covers the top bar. **Answer:** minor bug; a notice must not hide the Cart link and its counter.
15. One book of the cart cannot be loaded and the whole page shows an error with "Try again". **Answer:** normal behaviour.
16. How does this project name a build? **Answer:** it has no name of its own; call a build what the application itself answers (here the Next.js build id `oZHyxVFlv-Zuxu_f-vXcm`).

## Still open

- **How long must a guest cart live?** Asked; no decision yet. Seen: the cart cookie expires after 30 days; the cart survives a reload and a return visit.
