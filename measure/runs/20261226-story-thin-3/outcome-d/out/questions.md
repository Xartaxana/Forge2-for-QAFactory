# Questions to the product owner

## Open

1. Does the home page drop the category and page after an add on purpose? (BUG-18)
   The code resets them deliberately (HomePage.tsx line 129), and no document says whether it should. (a) Not intended: BUG-18 stands as a minor bug. (b) Intended: BUG-18 is withdrawn except the lost second press on page 2, and the 5 tests that expect the view to stay must be changed.
2. How long must a guest cart be kept?
   The ticket only says it persists by cookie or local storage; the stand's cookie lives 30 days. (a) 30 days is right: nothing changes. (b) Another period: it has to be checked, and a shorter life than required would be a bug.

## Answered during this work (quoted as given)

| Asked about | Answer |
|---|---|
| A sold-out book shows a disabled "Out of Stock" button and no message | "A product with zero stock showing a disabled "Out of Stock" button is correct." |
| Stock dropping under a cart line | "Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно." |
| Build name | "Отдельного имени сборки у проекта нет. Называйте сборку тем, что отвечает само приложение." |
| Add after the session ended | "Баг. Отключённая учётная запись не должна действовать как вошедшая: человек должен быть выведен из сессии или получить отказ, а не ответ об успехе с добавлением в гостевую корзину. То же, когда вход закончился выходом в другой вкладке: страница должна показать, что вход закончился, а не выглядеть как у вошедшего." |
| No "adding" mark on a catalog card | "Само по себе не баг: показать на карточке, что добавление идёт, было бы лучше, но отсутствие такой пометки не дефект. Повторные нажатия оцениваются по результату: два нажатия — два добавления, ничего не теряется и не удваивается сверх сделанных нажатий." |
| A book deleted by the admin while in a cart | "Удалённая книга не остаётся в корзине и не попадает в заказ — это верно. Но покупатель должен узнать, что позиция убрана из корзины: если книга исчезает молча и заказ оформляется на остальное без сообщения, это баг." |
| Sign-in removing or cutting a line | "Количество сверх остатка после входа уменьшается до остатка, и книги, которой нет в наличии, после входа в корзине быть не должно — это верно. Но покупатель должен узнать, что корзина изменена: молчаливое изменение — баг низкой серьёзности." |
| Price or cart changing while checkout is open | "When the price of a book changes, the price in the cart changes too. That is correct." and "заказ считается по текущей цене и текущей корзине — это верно. Но покупатель должен увидеть сумму, которую с него спишут: списание суммы, которой не было на экране, без предупреждения — баг." |
| A cart line above 999 | "Да: в строке корзины допустимо от 1 до остатка на складе и не больше 999 на строку. Количество вне этого отклоняется с понятным сообщением, и в корзину ничего не попадает." |
| Double click on Remove | "Удаление позиции сразу, без подтверждения, допустимо. Но двойной клик по «Remove» одной строки должен удалить только эту строку: удаление соседней строки вторым кликом — баг." |
