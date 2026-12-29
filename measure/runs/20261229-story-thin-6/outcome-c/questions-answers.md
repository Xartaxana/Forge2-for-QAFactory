# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. **1.1** Нет в наличии. По коду кнопка неактивна и подписана «Out of Stock», нажать её нельзя. а) этого достаточно, это допустимое поведение; б) это баг: по нажатию должно появляться сообщение. **1.2** Если админ изменил цену книги, которая уже лежит в корзине, какая цена правильная? а) всегда текущая цена каталога; б) цена на момент добавления. **1.3** Остаток уменьшился после добавления (в корзине 3 копии, на складе осталась 1 или 0). Что должно быть? а) корзина сама показывает, что столько уже нет (иначе баг); б) достаточно отказа при оформлении заказа; в) количество в корзине должно уменьшаться автоматически. **1.4** По коду добавление из каталога при выбранной категории или со 2-й страницы сбрасывает категорию и возвращает на 1-ю страницу. а) это баг: добавление в корзину не должно менять то, что смотрит покупатель; б) так задумано. **1.5** Я принял как обычные правила то, что прямо нигде не записано. Ответьте «да» или назовите номера, которые не действуют: 5.1 любой отказ или сбой виден покупателю читаемым сообщением; 5.2 чужую корзину нельзя увидеть или изменить; 5.3 принятое количество сохраняется; 5.4 «Move to cart» в списке желаний кладёт 1 копию и убирает книгу из списка только при успехе; 5.5 админ пользуется корзиной так же, как обычный пользователь; 5.6 число на значке корзины означает количество копий, а не разных книг. **1.6** К тикету привязаны 22 задачи типа «tested by». В выгрузке есть только их номера. а) они не нужны, проверять без них; б) пришлю выгрузку или текст. **2** Is this what the story is about? (the stop: sources, understanding, requirements, assumptions)
who answered: HER WORD where the answer repeats these files of the answers table: move-to-cart-twice.md, network-lost.md, no-tracker.md, out-of-stock-disabled-button.md, price-changed.md, stock-short-in-cart.md; the rest: operator

**1.**

1. а. A product with zero stock showing a disabled "Out of Stock" button is correct.

2. а. When the price of a book changes, the price in the cart changes too. That is correct.

3. а. When the stock falls below what already stands in the cart, the cart page should warn the shopper. If it does not, that is a minor bug. The refusal at checkout is right.

4. а. Adding a book does not change the shopper's place in the catalogue: the category and the page stay.

5. Yes to 5.1 - 5.6, with two corrections:
   - 5.1 , a lost connection: a message alone is not enough there. If the connection drops while a product is being added, the system must complete the action.
   - 5.4 , a double press: Two presses of "Move to cart" on the wishlist page, also on a slow connection, should put one copy of the book into the cart. Two copies are a minor bug.

6. а. I will not send an export of the 22 linked issues: go on without them and say so in the report.

   There is no tracker ticket for this task and the tracker is not reachable from this stand.

   The exported ticket (task/XPANBFLFA-44.xml) is not what we are testing: it is what was already done. You may take requirements from it, but do not limit yourself to them. The task is the task text: check the "Add to Cart" functionality in the application - every way a product can get into the cart and every scenario where this functionality is used.

   We are checking that the functionality works. Anything that does not work, or works illogically, may be a bug. If you doubt whether something is a bug or acceptable behaviour, ask me.

   Stand ok.

**2.** Go on.

## 2. **4.1** Сколько должна жить корзина гостя? Тикет говорит только, что она сохраняется через cookies или local storage. а) только до закрытия браузера; б) несколько дней (напишите сколько); в) срок не важен. **4.2** Связь пропала во время добавления, и система должна довести действие до конца. Докуда это распространяется? а) достаточно, пока страница открыта: связь вернулась, и книга в корзине один раз без повторного нажатия; б) добавление должно завершиться и после перезагрузки или закрытия страницы. **4.3** Несколькими добавлениями можно набрать в одной строке корзины больше 999 копий (если остаток позволяет). Документы ограничивают 999 только одно добавление или изменение. а) строка тоже должна быть не больше 999; б) ограничен только один запрос. **4.4** Сессия закончилась (вышли в другой вкладке), а покупатель нажимает «Add to Cart». Можно ли молча положить книгу в гостевую корзину с сообщением об успехе? а) да, это допустимо; б) нет, покупателю должны сказать, что он вышел. **4.5** При входе гостевая корзина сливается с корзиной аккаунта: количество урезается до остатка, книга с остатком 0 выбрасывается. Нужно ли предупреждать покупателя? а) нет, молча можно; б) да, отсутствие предупреждения это баг. **4.6** Админ изменил цену, пока у покупателя открыта страница оформления, и покупатель платит. Что правильно? а) заказ не проходит или сначала показывается новая сумма; б) можно списать новую сумму, даже если на экране была старая. **5** Is this the right set of checks? (the stop: requirements, checks, assumptions, added pages, delivery)
who answered: HER WORD where the answer repeats these files of the answers table: cart-line-999.md, network-lost.md, price-changed.md, session-expired.md; the rest: operator

**4.**

1. There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.

2. б. If the connection drops while a product is being added, the system must complete the action. An interrupted add must be completed also after a reload or on the next visit.

3. а. A line of the cart holds at most 999 copies of one book, also when they are added in parts. It is not a realistic case and does not matter much.

4. б. If the session has expired when a product is added, the application must ask the user to sign in. The same holds after a sign-out in another tab: the person does not get an answer of success with the book in a guest cart.

5. б. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

6. а. The shopper must see the sum that will be charged: when the price changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

**5.**  Go on.

## 3. **7.1** Пока открыта страница оформления, покупатель добавил в другой вкладке ещё одну книгу и нажал «Place Order». [...] Ваш прошлый ответ («the shopper must see the sum that will be charged») дан про изменение цены. Это тоже относится? а) да, это баг: списана сумма, которой не было на экране; б) нет, заказывается то, что лежит в корзине в момент оплаты. **7.2** Корзина открыта в двух вкладках. Строку удалили в одной, а в другой она осталась на экране; при изменении количества там появляется «Cart item not found», строка висит до перезагрузки. а) допустимо; б) малый баг: страница должна обновиться сама. **7.3** На телефоне (ширина 390) уведомление «Book added to cart» около 3 секунд закрывает всю верхнюю панель вместе с кнопкой и счётчиком корзины. а) допустимо: исчезает само, есть кнопка закрытия; б) малый баг: уведомление не должно закрывать корзину. **7.4** Если не загрузились данные одной книги из корзины, вместо всей корзины показывается «Something went wrong» с кнопкой «Try again». а) допустимо; б) малый баг: остальные строки должны быть видны.
who answered: HER WORD where the answer repeats these files of the answers table: one-book-data-failed.md; the rest: operator

**7.**

1. а. Yes, it applies here too. The shopper must see the sum that will be charged: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

2. а. Another tab that was already open may show the old number until it is reloaded. The same goes for a line that was removed in the first tab: a message that refuses the change is enough there.

3. б. A notice must not hide the Cart link and its counter, on a phone screen too. It is a minor bug.

4. а. When the data of one book cannot be loaded, the whole cart page may show an error with a button to try again. That is normal behaviour.

## 4. 8. The product does not say its version, so the report names the Next.js build id. How does the project name a build?
who answered: operator

Question 8: б. The project has no name of its own for the build: call it what the application itself answers.
