verdict: fit_with_fixes -- 0b2626a skips only the scope-mismatch arm for forge/worklist.yaml; existence, supersession and unknown scope are still judged there. But the widening mutant survived (finding 1), so the DoD's second kill is not met. 5dd81bf and cc0095a are fit.

0b2626a words.py arm: fit_with_fixes -- the code is right; the "only" has no test row
0b2626a test rows: fit_with_fixes -- both new rows have force (M1, M3 killed); a row is missing (finding 1)
0b2626a card B3 sentence: fit_with_fixes -- it claims more than the code does (finding 2)
5dd81bf: fit -- worklist check exit 0; the quotes match COORDINATOR; no live mention of the interim file is left
cc0095a: fit -- refs check green
DUPLICATION AND CONSISTENCY: finding 3
CODE QUALITY: none found: one conjunct plus a constant; CRLF count 0 at base and tip
one road / VARIETY: the skip is keyed by the path of a data store, not by a language or project; no unknown value is defaulted
class completeness: the arms walked were missing, superseded, unknown and mismatch; ledger neighbours (finding 4); COORDINATOR markers (finding 5)
probe: 3 mutants on a byte copy with an unmutated control beside them; the live sha256 dcc31c93... was the same before and after, and the tree was clean

## Findings
1. forge/tests/test_words.py, CHECK table. Mutant M2 widened the skip to all of forge/ and passed 60/60. No row checks that a forge rule file other than the work list stays red when it cites a factory-scoped record named by the owner. Fix, one row: `([FACT], {"forge/COORDINATOR.md": "(case: W-3)"}, 1, ["forge/COORDINATOR.md:1: W-3 scope mismatch"], "card B3 check: only forge/worklist.yaml is skipped")`. Fix before merge. This is not a blocker: it adds a test row and no product logic.
2. In the card B3 sentence (part4b) and the words.py comment above WORKLIST, "never for scope" claims more than the code does. words.py still lists `scope: unknown` for a work-list cite, because that arm runs first. The DoD wants that behaviour. Fix: "never for scope mismatch" in both places. Not blocking.
3. words.py's WORKLIST is a second definition of the same path as `LIST` in forge/tools/worklist.py. worklist.py imports words, so the fix that works is for worklist.py to take `LIST = words.WORKLIST`. That file is B11's, so the Lead assigns it. Not blocking.
4. 5dd81bf edited the FR-1053, FR-1080 and FR-2058 rows but kept line locators that have drifted by 2. The locators :56, :97 and :85 now point at lines 58, 99 and 87; the quoted text still matches. Fix: use the `forge/COORDINATOR.md::<section>` form that the new quotes already use. Not blocking.
5. An analog outside the owns, in forge/COORDINATOR.md, section Owner's words and questions: "(a work-list record, B11, not built)" and "(tool: none yet)" on the operator-question bullet are stale now that worklist.py is built. This is the Lead's file. Not blocking.

## Spot-checks
- I read the COORDINATOR lines directly with Read. The new quote "A task, idea, bug or open owner question is written nowhere but through `forge/tools/worklist.py`" is verbatim, and so are the kept quotes "(4) tool-written stores ... written only through their tools" and "written as a work-list row ... never left dissolved in the chat".
- Search for worklist-interim, -i: 4 hits, all in excluded places (one logs snapshot, three reviews). The pattern `interim carrier|interim list|worklist.interim` with logs, reviews and reports excluded gave 0. The positive control was the same Grep and glob plus `|worklist\.yaml`: 34 hits in 16 files.
- rule_files scans forge/worklist.yaml; the live check counts 63 citations.

## Trail
- Read: the dispatch; the three commits; words.py cite_findings and rule_files; test_words.py; the COORDINATOR sections from Escalation to Owner's words; worklist.py imports and LIST.
- pytest test_words.py: 60 passed. words check: 63 citations, exit 0. worklist check --base origin/main: "born: no list at the base", exit 0. refs check: green, exit 0. origin/main df88df3 is an ancestor of HEAD.
- Control in the scratch copy: 60 passed. M1 (drop the condition): killed by the never-judged-for-scope row. M2 (widen to forge/): survived. M3 (early return for WORKLIST): killed by the existence row. The copy was restored from words.orig each time.
