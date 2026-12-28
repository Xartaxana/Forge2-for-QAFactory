# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1 stock dropped under a cart; 2 lowering 5 to 4 with 2 in stock is refused; 3 a double click adds 2; 4 the sign-in merge cuts and removes silently; 5 the guest cart's 30 days; 6 a deactivated account with an open session adds into a guest cart; 7 removal with no confirmation
who answered: 1: operator, the words of op-low-stock-expected-only.md; 3: operator, the words of the repeated pass; 2, 4, 6, 7: operator, new; 5: no-decision-yet.md (not a bug-or-not question the product's logic settles)

Answers to your questions (numbers as in out/questions.md):

1. Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.
2. Отказ верен: в строке корзины допустимо от 1 до остатка на складе; 4 при остатке 2 вне этого, и сообщение называет остаток.
3. Двойной клик или два быстрых добавления не теряют и не удваивают добавление сверх сделанных кликов: два нажатия — два добавления.
4. Количество сверх остатка после входа уменьшается до остатка, и книги, которой нет в наличии, после входа в корзине быть не должно — это верно. Но покупатель должен узнать, что корзина изменена: молчаливое изменение — баг низкой серьёзности.
5. There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.
6. Баг. Отключённая учётная запись не должна действовать как вошедшая: человек должен быть выведен из сессии или получить отказ, а не ответ об успехе с добавлением в гостевую корзину.
7. Допустимо: удаление позиции сразу, без подтверждения, — не баг.
