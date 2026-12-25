# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. merge of a guest cart and an account cart with the SAME book: higher quantity wins or sum?
who answered: HER WORD, verbatim

When the same book is in the guest cart and in the account cart, the larger quantity stays, as docs/AUTH.md says.

## 2. adding a book on the catalogue under a category filter or on page 2 returns the shopper to the unfiltered first page: intended?
who answered: operator

It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.

## 3. stock drops below the cart's quantity: the cart shows no warning, only the checkout refuses: should the cart warn?
who answered: operator, the same words as point 3 of the reply to question 6 of run

1) Баг. Сообщение об отказе человек должен успеть прочитать; меньше секунды — это не сообщение.
2) Баг. В поле количества корзины число должно набираться и заменяться как в обычном поле: стереть цифру и ввести другую. Набрал 4 вместо 2 — должно получиться 4, а не 24.
3) Баг в оформлении: заказ при нехватке остатка не создаётся — это верно, но человек должен ясно и не на мгновение видеть, какой книги не хватает и сколько осталось; серая пустая сводка вместо этого — неверно. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.

## 4. out of stock: the button is disabled and labelled, no message on a click: acceptable?
who answered: HER WORD, verbatim

A product with zero stock showing a disabled "Out of Stock" button is correct.

## 5. registration does not sign the user in, so the guest cart merges only after the later sign-in: acceptable?
who answered: operator

Acceptable. Registration does not sign the user in; the guest cart moves into the account at sign-in.
