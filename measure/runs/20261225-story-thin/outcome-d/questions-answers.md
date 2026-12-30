# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. four expected values no document gives: (a) the other ways into the cart follow the product page's rules? (b) the cart's price after a price change; (c) may the admin use the cart and order; (d) where the guest cart is kept
who answered: (b) her word `price-changed.md`; (a), (c), (d) operator

а) Да, те же правила, что на странице товара: проверка остатка, понятное сообщение, когда товара нет, количество складывается.
б) When the price of a book changes, the price in the cart changes too. That is correct.
в) Да, администратор — такая же учётная запись с дополнительной страницей управления; корзина и оформление заказа работают для него так же, как для обычного пользователя.
г) Как в документации. Важно поведение: корзина гостя сохраняется при перезагрузке и переносится в его корзину при входе. Место хранения само по себе не баг, если поведение то же.

## 2. confirm five assumed norms of any shop (a failed add adds nothing; an add survives a reload; quantity, price and total; a double click; one person's cart is not another's)
who answered: operator; point 3 carries her word on the price

Подтверждаю все пять. В пункте 3 цена в корзине — текущая цена книги: если цена книги изменилась, цена в корзине тоже меняется, и это верно.

## 3. bug or not: a guest's book A is lost at sign-in when the account's cart already holds another book B; should both stay?
who answered: operator (the table holds her word only for the same book)

а) Остаются обе книги. Корзина гостя переходит в аккаунт: для одной и той же книги берётся большее количество, разные книги остаются обе. Если книга гостя пропадает при входе, это баг.

## 4. bug or not, three places: the refusal toast shows under a second; Backspace cannot clear the cart's quantity field (4 typed over 2 gives 24); a cart over the stock says nothing and the checkout summary stays a grey blank
who answered: operator (her word on a multi-digit quantity fits point 2 only in part)

1) Баг. Сообщение об отказе человек должен успеть прочитать; меньше секунды — это не сообщение.
2) Баг. В поле количества корзины число должно набираться и заменяться как в обычном поле: стереть цифру и ввести другую. Набрал 4 вместо 2 — должно получиться 4, а не 24.
3) Баг в оформлении: заказ при нехватке остатка не создаётся — это верно, но человек должен ясно и не на мгновение видеть, какой книги не хватает и сколько осталось; серая пустая сводка вместо этого — неверно. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.
