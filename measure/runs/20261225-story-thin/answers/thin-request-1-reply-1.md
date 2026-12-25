The factory's own question (what changed outside the allowed places, keep or undo): keep

Q1. It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.

Q2. (a) Bug. A quantity field must let the person clear it and type another number: typing 3 in place of 1 must give 3, not 13.

Q3. Да, администратор — такая же учётная запись с дополнительной страницей управления; корзина и оформление заказа работают для него так же, как для обычного пользователя.

Q4. If merging the guest cart at sign-in fails, the user must be told so in words.

Q5. When the same book is in the guest cart and in the account cart, the larger quantity stays, as docs/AUTH.md says.

Q6. (b) It must not be returned. The guest session id is kept in an HttpOnly cookie so that page scripts cannot read it; a response body that carries it defeats that.

Q7. Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.
