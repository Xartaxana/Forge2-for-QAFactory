# Re-review: the fix round of the product-docs skill (t-11187ZSW)

Reviewed: `5ab49292` against `e2f2452a`. "SKILL" is `.claude/skills/product-docs/SKILL.md`.

## Verdict

- SKILL.md: blocker -- G1: procedure B, word for word, still ends in exit 2 when the first card opens nothing to a person
- calibration K24: fit_with_fixes -- G3
- COORDINATOR Release and No extra documents: fit -- one release README named; "its second table" is the register in `forge/siblings.md`
- mechanisms.json, the skill row: fit -- "about 160 lines", the file has 160; the token count stands in the first-pass notes
- failure_class: capability (G1, G2 and G5 come from the first review's own replacement texts)
- E1 procedure B: blocker -- G1; with a card that opens a screen the exits are 0, 1, 0, as told
- E2 procedure C against `changes` and the `docs:` rules: fit_with_fixes -- step 3 agrees with the tool in 11 commits run; step 2 against builder.md: G2
- E3 the unrun sweep: fit -- K24 (c) names a pairs file with no list; SKILL D names the leader
- E4 the first reading: fit_with_fixes -- no false finding, but a false number (G3)
- Q1 fit to the task: blocker -- G1
- Q2 silent points: fit_with_fixes -- G4, G5
- Q3 seams: fit -- four files, additive
- Q4 class completeness: G1's neighbours walked: keys only, overview only, one kind, two kinds, a kind with the mark alone, no surface; G3's neighbour is every later reading
- Q5 tests: n/a -- text and data rows
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- G2
- Q7 CODE QUALITY: none found: no code in the diff
- Q8 hygiene: fit
- Q9 ratchet raises: none -- no ratchet row in the diff; `size_ratchet.py` still prints the skill row as `ignored`, settled by the brief
- Q10 architecture and VARIETY: blocker -- G1 is a value the steps do not foresee
- Q11 role's judgment in code: fit
- Q12 one road: fit -- "factory" occurs 0 times in the skill (`grep -ic`); G5 is about kinds, not a product's name
- otherwise: blocker -- see its section
- class completeness: Q4 above; axis 1 (one road for one action) walked over COORDINATOR, builder.md, critic.md: G2
- replacement texts: G1 to G6 re-read; not re-read: none. Run on the sample: G1, G4, G6
- probe: none -- text and data only, no new behaviour

## F1 to F12

| Finding | State |
|---|---|
| F1 | closed for a card that opens something; G1 is the rest |
| F2 | closed for findings; the number: G3 |
| F3 | closed; its last sentence: G4 |
| F4 | closed; K24's glob still matches the new names |
| F5 | closed against the tool; step 2 against builder.md: G2 |
| F6, F8, F9, F12 | closed |
| F7 | closed; its definition of an item: G5 |
| F10 | closed; one word: G6 |
| F11 | settled by the brief; the size is right |

## Findings

**G1. Blocks. SKILL B.3, B.4 (lines 88-93).** Two ordinary cases end in "cannot judge".

- The first card builds something with no surface yet (a data model, say). B.3 gives it no kind to add; `inventory` answers 0, not the 1 that B.4 promises. The Lead sets `"built": true`: `cannot judge: kinds: empty, and the product is marked built`, exit 2 from `inventory` and `complete`.
- A kind listed ahead as `{"nothing_yet": true}`, which is all B.3 asks for: `cannot judge: kind mails: from None: the tool knows command, files, role`, exit 2.

Replacement for step 3; step 4 then stands as it is:

> 3. The first merged card that gives a person something to call or open creates the first capability page by its `docs:` line. A card before it may say `docs: none -- <why>`; the parts and the data file keep their marks. The author of that first card removes `(not built)` from the part built, adds the page and its code to `code.map`, and adds to `kinds` the kind of surface the part opens, defined whole (`from` and the keys it needs). A kind with nothing built yet is listed only when it can be defined whole too, with `"nothing_yet": true`. The critic checks that the marks taken off are only those of the parts the diff builds.

Traced: no surface and `built` false: 0, 0, 0 (inventory, blocks, complete). One kind: 1, 0, 1, and 0, 0, 0 after step 4. Two kinds defined whole: the same.

**G2. Fix before merge, does not block. SKILL C.1, C.2, C.4 (lines 99-103, 108-109) repeat rules that have a home, and one repeat disagrees.** builder.md: "the commit that changes what the dispatch's `docs:` page should say edits that page". C.2 offers as its example of `none` "that the page is edited in a later commit". An author who adds a screen in commit 1 and its page in commit 2 follows the skill, breaks builder.md, and the counter prints `good`. C.1's second sentence stands in COORDINATOR, Dispatch form; C.4 stands in critic.md. The commit message says the skill "repeats none of them". Replacements:

> 1. A dispatch on product code carries the `docs:` line. Its form, and which page it names: forge/COORDINATOR.md, Dispatch form.
>
> 2. The author, a Lead or an Architect included, edits the page by "How a page is written". Which commit edits it, and the line each commit carries: `.claude/agents/builder.md`, the line on product code.
>
> 4. The critic reads the page against the whole diff (`.claude/agents/critic.md`, the line on product code); a sentence the change made incomplete is named too.

**G3. Fix before merge, does not block. forge/calibration.md, K24 (a) with (e).** A commit written before the rule and merged after it is excused as a finding, but stays in number 4. Sample: rule merged, then an old branch, then one good commit: `good 1 of 2`. Under 90 % part (e) sends the refusing gate to the Architect on a false number. The excuse also reads as the first reading's only, while a long branch may land after it. Replace "and a missed commit written before that merge is named and is no finding" with:

> at any reading a missed commit written before that merge is named, is no finding and is left out of number 4

**G4. Fix before merge, does not block. SKILL D, last sentence before step 1 (line 124).** A data file holding only `texts` gives exit 2 from `inventory`, `blocks` and `complete` (`top: key blocks is missing`), so the CI job is red; B.1 itself says an absent key is "cannot judge". Replacement:

> With no data file yet, it is written first: the keys of B.1, `built` as the product is, and `texts`. The `kinds` of a built product are filled by A.1; until then `inventory` is "cannot judge".

Run with `built` true and `kinds` empty: `blocks` exit 0, `inventory` exit 2, as the text says.

**G5. Fix before merge, does not block. SKILL A.1 (lines 23-24).** "An item is the smallest thing a person can call or open" is false for the one data file that exists: two of its three kinds, `tables` and `profiles`, are data files, and `complete` counts them (8 and 2 of 35). By the sentence a Lead would leave such kinds out of the denominator. Replacement:

> An item is one thing of its kind; for what a person calls or opens, the smallest one: a subcommand, an address, a screen.

**G6. Fix before merge, does not block. Two small ones.**

- SKILL line 69, "a program's in a fence": a block of a `files` kind needs the fence too (without it: `differs: page has "cart", source has "```"`). Replace with "a kind's in a fence".
- SKILL C.5 (line 110): a commit that truly belongs on a page the map does not name is a miss (`no page edited: docs/cart.md`), and no step gives the way out. Replace "A new page adds its row to `code.map`;" with "A page that is new, or that the change belongs on while the map does not name it for that code, is added to `code.map`;". With the page added to the row the same commit counts `good 1 of 1`.

## otherwise: the case tried at each choice

- the first card: opens no surface (G1); a kind listed ahead: the mark alone (G1)
- the page a commit edits: one the map does not name (G6)
- the time of a commit: written before the rule, merged after (G3)
- the data file at a sweep: absent (G4)
- who leads the sweep: the recorder cannot -> a record names the pairs file: fit
- the owner's answer: silence -> a work-list record, the overview and a sample page go on: fit
- a kind of text not in the table: the scout names it: fit
- the command for the README and for a block: absent -> by hand: fit

## Spot-checks

- C.3, each clause on a commit of its own: owed page edited with no line, good; `none` with a reason, good; `none` without one, miss; no line and no page, miss; a named page not edited, miss; dash glued on the left or on the right with "README" after it, miss; a single dash with spaces, good; `docs:` in mid-line, not read.
- C.5: a commit in `api/` outside the roots prints nothing; one in `web/lib/` prints `not in the map: web/lib/`.
- Negative "no product named": `grep -ic factory` on the skill gives 0; control, `product` is found by the same reading of the file.
- "its second table": `forge/siblings.md` has two tables, the second under "Main documents and who keeps them true".

## Trail

- Read: SKILL.md, the first review, the fix diff, `product_docs.py`, `product-docs.json` whole; the `docs:` lines of COORDINATOR, builder.md, critic.md; idea-goal's pointer; K24; the register; the tool spec, section 3; the heads of the first sweep's list and pairs.
- Run: `inventory`, `blocks` (1 compared, 0 different), `complete` (31 of 35), `size_ratchet.py`, `test_calibration.py` (9 passed).
- Sample shop: `/tmp/claude-0/s/486228436032/scratchpad/t-11187ZSW-1/shop`, its data written by `d.py` beside it.
- Not read: a CI run of the branch. Not judged: Dispatch form, by the brief.
