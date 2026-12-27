# BUG-21: A second add refused on a double click says only "Already exists" next to "Book added to cart" (not reproduced by hand)

Requirement: A refusal tells the customer what happened.  
Source of the expectation: product owner: "отказ должен быть понятен покупателю: сообщение «Already exists» рядом с «Book added to cart» не объясняет, что произошло, — это баг в сообщении"  

Severity: minor: nothing is lost or added in excess, only the message is unclear; it was brought out by a tool's double click, not by hand  
Impact: The customer sees a success and an error at once and cannot tell whether the book is in the cart or how many copies they have.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed out; empty cart; the home page open.
Steps:
1. Double-click "Add to Cart" on a book card with no pause between the two clicks (a step a program does: the browser tool's own double click).

Expected: If the second add is refused, the message says what happened in words a customer understands.  
Fact: Two messages at once: "Book added to cart" and a red "Already exists". The two requests answer 201 and 409; the cart holds 1 copy.  

Manifestations:
- Catalogue card (3 of 3)
- Wishlist "Move to cart" (seen once in the first look; in later repeats the double click sent only one request)

Evidence: out/evidence/probes/double-click-card.png, out/evidence/probes/probe.txt (part P5)  
Reproduced: 3 of 3 on the card with a tool's double click. With a paused double click by script both clicks were counted and no refusal appeared. A real hand double click was not tried.  

Red test: none: the ruling that makes this a bug arrived after the tests were run, and no test checks the wording  
Links: BUG-14 and BUG-15 (other results of adds sent at the same time)  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft is about this message. The project tracker is not reachable, so it was not searched.  
Look around: The refusal itself is acceptable by the product owner's answer. The book page disables its button while adding, so a double click there adds once without an error.  
Person's answer: answered as quoted  

Status: draft; nothing was filed anywhere.
