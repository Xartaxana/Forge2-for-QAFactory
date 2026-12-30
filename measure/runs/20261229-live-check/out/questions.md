# MB-214: questions to the product owner

## Still open (the answer: decide later, the report lists them as open)
1. With the box on, the number beside each category name still counts all books, sold-out ones included. Is that right, or must it count only books in stock?
3. An address typed by hand, such as inStock=1 or inStock=yes, shows the box unticked while the list fails to load. Is that acceptable, or must the page ignore the value and show all books?
4. If the list fails to load right after the box is ticked, a short error appears but the previous list stays under the ticked box (other filters did this before the story). Is that acceptable?

## Answered
- Requirements list (REQ-1..REQ-37, ASM-1..ASM-6): "Yes, go on."
- 2 (rule 5 and the rewritten page buttons): "Test what you named as it is." The story is tested as it is, the catalogue's page buttons must behave as before, and the admin tabs are not opened.
- Check plan: "I add nothing. Go on."
- Added requirements: return to the filtered list after sign-in; the tab title says the filter is on.

## Open, new at the end of testing
5. The catalogue says "Classics and contemporary titles, in stock and ready to ship" while, with the box off, it lists sold-out books. The text is the same on main and no source speaks of it. (a) The text is right: nothing changes. (b) It must be reworded: a minor bug outside this story; the verdict stays.
6. The product has no version route, so the report names the build by the Next.js buildId read from the page /. How does this project name a build? (a) The buildId is fine. (b) A commit, tag or version number: say where to read it. The verdict does not depend on it.
