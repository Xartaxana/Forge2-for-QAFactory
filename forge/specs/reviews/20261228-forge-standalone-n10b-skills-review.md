# Plan review of N10b, the seven skills (L-705ZSB, t-11314ZSB)

critic. "Spec" and "texts" are the two drafts at 69433122c. Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11314ZSB-1`.

- `d` d918f6d63: the draft, built on f8dd41aac (N9 fixed).
- `f` **7b11c5ffd**, branch `n10b`: every fix below. Its parent 7ec02911c is my stand-in of N5, one docstring line; the builder takes the script and the texts, not that commit.
- **`texts-fixed.md`**: the texts file with fixes 1 to 6 in it.

verdict: blocker -- the CI row `rule-cuts` is red on the draft, one cut has no line; the cure is one line, and with the fixes every command of the card is green
failure_class: spec

## Findings

**1. One cut is not covered (blocks; texts, section 3).** The card's DoD on the draft: exit 1, `idea-goal ... cut "only what she alone" -- needs rule-cut`, `cuts: 12 fragments, 0 ids gone, 11 covered`. The fragment has four words, so one changed word drops it under 0.6. Add, before the line "that stood in main", and write "Fifteen" for "Fourteen":

```
rule-reworded: "only what she alone" -- "only what the owner alone"
```

**2. The numbers expected of `rule_cuts.py` are wrong (fix before merge; spec 4, 7).** Three lines are unused, not one, and the count depends on what has landed. Spec 4: heading "**`rule-reworded:` lines: 15.**"; "Expected:" becomes:

> Measured by the plan review: exit 0, `0 ids gone`, every fragment covered. On N9 alone 12 fragments and three `unused:` lines ("measured now, not remembered", "One session through the exam's adapter", "started detached"); on N10a's draft 13 and two, since N10a takes away the sentence of `builder.md` that "started detached" was paired with. All 15 lines stay.

**3. The skill does not send to the keys' form (fix before merge; texts, pair "holds the commands and exits"; spec F2).** The Lead ruled that N5 writes the keys into the docstring of `product_docs.py`, and N5's card says so. The draft still says only that the tool names a missing key, so a new project at B.1 is not told where the form stands. New text:

> (its docstring holds the commands, the exits and the keys of that file). While `docs_data` is `null` the tool judges nothing: whoever writes the data file writes its path there.

**4. The script runs before N3 and N5 (fix before merge; the class of N9's finding 6).** Without them "the command says so and exits 2" and "judges nothing" are false. After the check of `PAGES.md`:

```python
for rel, key, node in (("forge/tools/other_vendor.py", "other_vendor_adapter", "N3"), ("forge/tools/product_docs.py", "docs_data", "N5")):
    with open(os.path.join(ROOT, rel), encoding="utf-8") as handle:
        if key not in handle.read():
            stop("%s does not name the key %s: %s has not landed" % (rel, key, node))
```

**5. Words a reader alone cannot follow (fix before merge; texts, `PAIRS`).** N9's rule: a page writes a key once with its file. Three skills never do.
- evidence: "in Russian where `chat_language` of `forge/project/project.json` is `ru`:"
- session-handoff: "the project's `calibration_tool` (a key of `forge/project/project.json`), run as"
- session-retro: "the project's `chat_language` (a key of `forge/project/project.json`) or English."
- session-handoff, "a repo that gets no commit: <path>" is no sentence: "which repo gets no commit at all: forge/project/PAGES.md, where it exists."
- boot-diet, "a carrier of those two files": the files are named two bullets above. "a carrier of forge/carriers.json or its twin, with".
- idea-goal, step 3: with English as the chat language the reader is asked for English twice, and `memory.py` refuses a missing `--ru`. "in the project's chat language (`--ru`; `--ru none` when that is English) and in English."

**6. A sibling of "hygiene pt. 6" stays (fix before merge; idea-goal 14).** "(CLAUDE.md, the dispatch form)" points at a page that has no such section; it is the last heading of `forge/COORDINATOR.md`. Pair, before "after her yes":

```python
    (G, "(CLAUDE.md, the dispatch form)", "(forge/COORDINATOR.md, Dispatch form)"),
```

Spec 2: row "*idea-goal 76*" becomes "*idea-goal 14, 76*", adding "14 named the wrong page for the dispatch form".

**7. Other lines of the spec (fix before merge).**
- Section 1, last sentence: "its texts also rest on N3 and N5, and the script stops without them".
- Section 4, the `unused:` sentence goes with fix 2.
- Section 5, add: `| README.md (names the evidence page), forge/refs.json (scan row of the skills) | unchanged: path and glob stand |`. My search found both beyond the list.
- Section 6: Bytes "65,411 to 66,130; `PAGES.md` +1,115; `rule-origins.md` +3,023".
- Section 7: "`skills: bytes 65411 -> 66130`, `written: 66 pairs, 17 carry lines moved, 9 files`"; "the 15 lines".
- Section 8, F2: "The skill sends to that docstring."

replacement texts: 1 to 6 built, run and re-read in place, 7 re-read; not re-read: none. Inputs traced for 4: tree without N5, without N3, with both.

## Every edge of the dispatch

- Duty per pair: fit with 3, 5 -- diff of all seven skills read side by side; no other pair changes a duty.
- Moved lines whole, one home: fit -- the five sentences compared by eye, 33 ids in 17 places equal before and after by a script; each skill sends on.
- Pointers in `rule-origins.md`: fit -- 25 sections, none double, each heading exists in its skill, in file order. Twelve of 13 notes open one line exactly; the 13th ("Who. A scout") differs by bold marks only.
- Skill alone in a new project: fit_with_fixes (3, 5) -- six keys exist in `project.json`; `forge/project/PRINCIPLES.md` is one of N7's starters.
- Names left: fit -- searched for she/her, the names of `project.json`, `L-`, `t-`, retro and pull request ids, `P<n>`, card ids, dates. Left: rows B9, K22, K24, "Russian" tied to its key, the event dates. Control: the same search on the old pages hits.
- `rule_cuts.py`: blocker (1, 2).
- `carry`, `refs`, `words`, `ties`, `ci.py --only size,product-docs,project`: exit 0 on the draft and on 7b11c5ffd. `retry`: 19 passed. Ten files.
- Description lines: fit -- one word in one skill; the "Use when" part of all seven is untouched.
- Order: N9 with N12 before it: green. N10a's draft before it (its N5 stop bypassed, only to test the junction): green, no shared text. N12 after: as N9's review says, its commit 2 is made anew. N10b before N12: idea-goal names a page not yet there; N12's spec foresees it.
- Readers: fit with 7 -- `git grep` of the seven names and `.claude/skills` over the tree but history: 19 files outside `factory`, `measure`. Control: it finds `dispatch.py::EVIDENCE`.
- Script: fit with 4. Changed pair, changed `carry:` line, second run, `PAGES.md` absent, empty, cut: each stops, nothing written. CRLF is kept.

## Seam and class notes

- Q1 requirements and edges: blocker -- 1.
- Q2 silent points: fit_with_fixes -- 3.
- Q3 seams: fit -- only its files, blocks at the end.
- class completeness: walked: all seven skills for each class; dead pointers (6), key written with its file (5), node guards (4), twins, `null` of each key.
- Q6: none found: grepped the moved sentences' words over rule files, skills, tools; one home each.
- Q9: no raise; nine ties rows leave, none enters.
- Q10: I3, I5 hold. VARIETY: fit -- each `null` has a named way.
- Q11: fit. Q12: fit -- the project's part is reached by a key or its own page.
- Node answers: fit -- `project differs:`, `free agent:` given; any harness.
- otherwise: fit_with_fixes. Tried: chat language `en` (5), `de` (`--ru` takes it, N5); adapter set and its file absent (exit 2, "whatever the reason" covers it); no frame spec; `docs_data` naming no file (exit 2); a line of main with no class (`ties` red, to the Lead).
- Forks: F1 to F3 as ruled break nothing; F2 needs 3.
- Exclusions that stay: Codex on the owner's computer (other-vendor), host ties of session-handoff (both R5, the frame); the Russian question and `Память:` (F6 of the frame).
- Volume: no `test:` table, no code; 0 and 0.
- `base 69433122c is origin/main: no` (55f23c563); local main. No skill and no origins line changed up to ec9b95d53.

probe: none -- rule texts and a one-off script, no new behaviour in code.

## Not run, and one red

- Actions; the real N3, N5 and N10a; a new project started by N7.
- `test_rule_cuts`, `test_home`: 3 failed, 15 errors, the same list on f8dd41aac without N10b.

## Trail

Whole: both drafts, seams, N9's spec and review, facts file, seven skills, `rule_cuts.py`. In part: N9's texts, frame (R1 to R11, N10), principles table, N1, N3 (6.2), N5 (3.7, 4, card A), N7, N8 (4), N12, `memory.py`, `ratchets.py`, `product_docs.py`. N10a not judged.
Runner `dod.sh`; outputs `od` (draft), `of` (fixed), `side12.txt`, `sidea.txt` (both before one last rewording of the evidence line). Scripts `orig.py`, `edges.py`.
