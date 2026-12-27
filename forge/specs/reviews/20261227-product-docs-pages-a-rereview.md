# Re-review: the fix round of install.md and craft-pages.md (t-11171ERL)

Reviewed: `git diff 1ef61512..5936a060` of the two pages, against the first verdict 20261227-product-docs-pages-a-review.md. The binary used for the runs prints the source digest of this head (b1435496...), and its `data/` and `craft/` equal the head's. "Blocking" means the sentence is false as written.

## Verdict lines

- factory/docs/install.md: fit_with_fixes -- all nine findings are fixed; two added lines are true but can mislead (N3, N4), neither blocks
- factory/docs/craft-pages.md: blocker -- one added sentence is false (N1), and one table row can mislead (N2, does not block); both are one-line text fixes
- failure_class: spec -- the builders placed the first verdict's texts word for word; N1 to N4 come from those texts
- class completeness: walked the two pages' neighbour sentences of every hunk; N1 and N2 are one class (a condition or plural wider than the code), N3 and N4 were found by trying the same on the other added lines
- changes nobody asked for (R4): none; each hunk belongs to one of I1 to I9, C1 to C4
- otherwise: tried an unknown option, a missing value, a bad boolean, `--help`, `--digest`, a 64 and a 65 letter value, a missing receipt with and without a stop, a mistyped call, an own secret pattern, the page copy missing at three steps, three routes to the end; the gaps are N1 to N4
- one road: fit -- no host, language or project gets its own road in the added text
- factory node, tests, duplication, code quality: not judged -- text only, no code in the diff
- replacement texts: N1 to N4 re-read in their places; not re-read: none
- probe: none -- a docs-only gate, no new behaviour

## The first verdict's findings

- fixed: I1
- fixed: I2
- fixed: I3
- fixed: I4
- fixed: I5
- fixed: I6
- fixed: I7 (wording: N4)
- fixed: I8 (place: N3)
- fixed: I9
- fixed: C1
- not fixed: C2 -- the text stands where the verdict put it, but its new condition is false (N1)
- fixed: C3
- fixed: C4 (wording: N2)

## Findings on the added sentences

**N1, blocking** (craft-pages.md, line 82). "when it is a checker's second or later page, the message begins "feed: page"."
What decides is the step that needs the page, not the page's place in the plan. tools/free/brief.go::executor reads the work step's pages through `page`, whose text begins `brief:`; only tools/free/feed.go::pageText writes `feed:`. Run with `manual-pass` in the work step's pages and as page 2 of checker 1, its copy moved away:
- at the work step: `brief: page manual-pass of .light-factory/free/r-c19c8c29: is missing`
- when page 2 was due to the checker: `feed: page manual-pass of .light-factory/free/r-b8331146: is missing`

The case is common: the page itself says, under "What the program checks in the plan", that `deep-look` and `manual-pass` must be given to both steps when the product is tested.
Replacement for the whole item: `- a page copy gone from the record when a brief needs it: "brief: page ... of ...: is missing"; when the missing page is the one due to a checker as its second or later page, the message begins "feed: page".`

**N2, not blocking** (craft-pages.md, line 113). "notes that finished requests leave: the actions, and the pages handed over whole"
See remark 1. Replacement row: "| `collect/paths/` | notes about finished requests: the actions, and the pages handed over whole; a request answered in the planning step leaves none |"

**N3, not blocking** (install.md, line 161). "`register`, when the text it would print matches a secret pattern, shipped or your own."
See remark 2. Replacement: delete this item, and add to the list under "Both `list` and `register` also refuse in these cases:" the item "- The text to print matches a secret pattern, shipped or your own: `secret detected: mask the value before recording it`."

**N4, not blocking** (install.md, line 72). "An option is unknown, or has no value after it"
`--digest` and `--after-cut` take no value: `factory install --digest` has none after it and works, exit 0. Replacement row: "| An option is unknown, or one that takes a value has none after it | the problem, then the form |"

## The builders' remarks (R5)

1. **C4, the answer route.** The row is not false on a plain reading, but it lets a reader expect a note from every finished request. Run: a request on the `answer` route ended with `state: done`, and `collect/paths/` held the same one file as before; a request on the `work` route added one. Smallest true wording: N2.
2. **I8, `list`.** No sentence is false: "prints the profiles" and "It writes nothing" stand. The place misleads, because the item names `register` alone just above a list of what both commands refuse. Run with the own pattern `Codex`: `list` printed the `claude-code` line, then `secret detected: ...`, exit 1. Fix: N3.
3. **I4, mistyped calls and a stop.** Not false; no change. The sentence tells what a missing receipt does to a command. A mistyped call does not get that far, and the page says at its start that a mistyped command is refused with exit code 2. A stop is its own refusal, listed under "What this command refuses". Run with no receipt and a stop: `host_adapter list` gave the stop line, `free status` gave the receipt line. Neither case lets a command through, so the reader loses nothing.

## Spot-checks that hold

- I1: a `.git/x` at the top left the digest at 1bb4e33e...; `craft/.git/x` changed it to de964464....
- I2: read in code, swap.go::lockedInstall: lock folder, copy, compare, remove the old receipt, move, write the receipt. "The install keeps a folder" further down repeats the folder's name and does not contradict.
- I3: `git check-ignore -v` names the `*` line of `collect/.gitignore` and of `dashboard/.gitignore`; `git status` lists `knowledge.yaml`. No other code writes a `.gitignore` but the install (grep over tools and cmd; the three writers are its positive control).
- I4, I6: with no receipt, `host_adapter list`, `register --print`, `knowledge list`, `journal tickets`, `collect pack` and `free status` refuse with the receipt line; `version`, `install --digest`, `stop` and `stop --lift` work. From the release folder `host_adapter list` says `run the installed factory copy`, and `stop` works.
- I5: `remove the old receipt: removeat install.json: directory not empty`, exit 1; cleared, the same command gave `install: replaced`. The texts for the swap and for the new receipt each name the rerun (swap.go).
- I7: `flag provided but not defined: -bogus; use factory install ...`; `flag needs an argument: -project; use factory install ...`.
- I9: 64 letters accepted, 65 refused with exit 2.
- C1: `craft` stands at the top of the package and holds 33 lowercase page files, none with a capital letter.
- C3: `next` prints with each page `Before that, give the checker's reply: factory free said ... (first write the checker's reply word for word to that file with your file-writing tool)`; a `next` without the reply is refused with the same command.
- C4: the work request's note held `write-bug` and the pages `deep-look`, `manual-pass`.
- R6: no non-ASCII character in the added lines (the same grep finds a planted one), no secret-like string; the commands in code spans are spelled as the usage lines spell them.

## Trail

Read: the first verdict, the fix diff (equal to git's own), both pages whole; factory/tools/install/{install,state,swap,tree}.go; host_adapter/adapter.go to commandBlock; free/{save,feed}.go, brief.go and next.go in part; collect/collect.go and dashboard/page.go in part; stop/stop.go in part; cmd/factory/{main,project}.go; data/{assignments,free-stages}.yaml in part; RULES.md in part.

Runs in scratch t-11171ERL-1: `proj` (fresh install), `m` (a copy of the first critic's onboarded project), `pk` (a copy of pkg3, changed for I1). Own secret patterns were set by a hand-written `knowledge.yaml` in `proj`. Not run: a package changed during the copy (the first verdict ran it), a failed swap, Windows, macOS.
