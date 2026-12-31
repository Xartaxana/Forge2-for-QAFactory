# Re-review: the checkers' time and many states of one behaviour (t-11812CWD, L-767CWD)

Fix diff 7aded5d2d..793583726 of w/t-11810CWD, against the first verdict.

fix diff: blocker -- 1 blocking (N1), no other finding; failure_class: spec (the hole is in the first critic's own R1, R2, R4)

## S1 to S7

- S1: not closed -- a place must now be looked at, but in any state, also one where the fault cannot show (N1)
- S2: closed -- the read also shows "that the state was really set"
- S3: closed -- the read stands in place of images and of the look; both lists say so
- S4: closed -- disagreement, no agreeing means and an unexpected read each have a move
- S5: closed -- the sentence stands in the three rows and the spec
- S6: closed -- another way to the action is allowed; browser, device and language go to their pages
- S7: record parts closed -- the head commit names the invariants (in words), the spec says how the minutes were counted and that they are rough. No pull request yet, as the dispatch says

## Findings

**N1. Blocks, high. `manual-pass.md`: the bullet "One behaviour in many states" ("in at least one state"), its How checked line, the critic's line there and in `craft-pages.yaml`.** The state of the look is free, and "one or two" lets the tester walk the ordinary state alone. Input: a switch hides works in two tabs; tab 2 keeps an old list. The tester looks at both tabs with the switch off: all is shown, as it should be. With it on, an API says "hidden" and that the switch is set; off, it says "shown", as the screen did. Every condition is met, all is passed, and nobody ever saw the switch hide anything; tab 2 still shows the works. The critic's line passes it too. This is S1's bug by one more step, and it misses the owner's "the look itself is still checked by eye".

Replace, on the page and in the spec, "is looked at on the screen in at least one state;" with:
> is looked at on the screen in at least one state where its effect should be seen there (a switch that hides: while it hides, not while all is shown);

How checked, replace "was each place that shows it looked at, and is it said" with:
> was each place that shows it looked at in a state where its effect should be seen there, and is it said

The critic's line, on the page, in `craft-pages.yaml` and the spec, replace "each place was looked at in at least one state, and" with:
> each place was looked at in at least one state where the effect should be seen there, and

## Edges

1. Above.
2. Agrees with the way to the screen, the stop at a deviation, the quote per Then (the kept output is the capture), the completion proof, evidence by kind, "nothing changed", and perception. `compatibility.md` and `localization.md` do say how their targets are walked.
3. Skipping: the action, no; a place, no; a look, yes (N1). Quicker: yes. The bullet grew from 166 to 300 words, but the work is one or two walked states, one trial of the means, then one script that acts, reads and keeps its output; N1 adds at most one look a place. A switch that the data obeys and the screen does not, in a state only read, can still slip by an API: that is the price of the owner's word, not a finding.
4. Right in all three: "anything else this brief asks for" is bounded by the brief, covers the critic's five questions, and leaves "as far as the risk is worth it" and the request's own limit standing.

## Verdict lines

- one road: fit -- one page for the story and the free request
- factory node: fit -- `project differs:`, `free agent:` and harness answered in the head commit
- otherwise: fit_with_fixes -- tried: ordinary state only (N1), a means right in one tab only (N1), an account role as a state (read, or its look walked), no agreeing means (walked)
- VARIETY: fit -- no code blocks or defaults
- Architecture: fit -- invariants named in words; no producer or reader changed
- tests: fit -- texts only, none owed
- DUPLICATION AND CONSISTENCY: none found: each replacement text counted in page, spec and data rows; the page's critic list and the index agree
- CODE QUALITY: none found: no code in the diff
- class completeness: walked: state, place, action, means, looks, targets; siblings on presence, images and evidence on the page and in the critic's list; N1's three carriers named, leftovers: none
- replacement texts: N1's three re-read with four inputs (tab 2 stale; only "off" walked; a sort order, where any state shows the effect; a place the behaviour does not touch, not owed); not re-read: none
- probe: none -- texts only, no new behaviour in code

## Trail

- Read: the fix diff, the first verdict, spec sections 5 and 6, `manual-pass.md` whole, the three rows (the critic's to its last paragraphs), RULES.md in part, `compatibility.md` and `localization.md` in part; other pages by search.
- Script: S5's sentence 3 times in `assignments.yaml`; R1 to R4 once each on page and spec, R4 once in `craft-pages.yaml`.
- `go -C factory test -count=1 ./tools/pages_check`: ok, 2.184s; tree clean after it.
- `gh pr list --head w/t-11810CWD --state all`: `[]`.
