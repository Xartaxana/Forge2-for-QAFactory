# BUG-11: Adding from a category or a later catalogue page throws the shopper to page 1 and drops the category

Requirement: Adding a book does not change what the shopper is looking at: category and page stay.  
Source of the expectation: product owner: "Добавление книги в корзину не должно менять место покупателя в каталоге: выбранная категория и страница остаются"  

Severity: minor: happens on every add from a category or from page 2 onward; the shopper can navigate back  
Impact: The shopper loses their place after each add.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: the home page.  
Steps:  
1. Choose a category (or go to page 2).
2. Press Add to Cart on a card.

Expected: Adding a book does not change what the shopper is looking at: category and page stay.  
Fact: The category is removed from the address, the list becomes All Books and page 1 is shown.  

Manifestations:  
- ?category=fantasy
- ?category=classics&sort=price_asc
- ?page=2
- ?query=the&sort=price_desc&page=2
- ?category=classics&page=2

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/walks/catalogue-state-after-add.log, out/evidence/walks/catalogue-state-after-add-after.png, out/evidence/walks/page-2.log, out/evidence/walks/page-2-after-first.png  
Reproduced: red in chromium and firefox; walked by hand  

Red test: tests/e2e/cart/add-to-cart.spec.ts -- npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "stays on that view" --project=chromium  
Links: none  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Author, price, search and sort on page 1 stay (control). Code: HomePage.tsx `if (current.category || current.page > 1) go({ category: undefined })`.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
