reviewed:03cff7e6
verdict: fit_with_fixes

Blocking the merge: 0. F1 to F3 are owed in this round.

## Resolved hunks

1. `free.go::Usage`: fit -- holds `[--flow <route word>]` and `with retry or go_on`; `resume` accepts both choices.
2. `free.go::closeList`: fit -- keeps `unreadByGate`, drops `goOn`. Main moved the chat's mark behind the taken answer, so a refused answer writes nothing: `answerAt` marks after `claim`, `endRequest` inside its claim, before `closeEnded`. A story's close needs no call here: the unreadable record goes through `endRequest`, the ordinary close through `next`, which marks.
3. `next.go::handCut`: fit -- `leadStage` with main's body. A story's cut step gets the same brief plus the new words (probe A).
4. `run.go::withWords`: fit -- main's body; `st.ID` is all it reads. `stageText` is whole.
5. `ceiling_test.go`: fit -- the `ofFree(...)` wrap is the only difference from main.

## Silent merges on a story with groups

- Words at a ceiling: fit -- `brief` ends in `withList`, so free and story stages share one road. Seven stops, seven briefs after them: each held every earlier word once, in order, groups a and b and the cut step included.
- Retry of group b, then a ceiling, then `go_on`: fit -- b is handed again, then c, to `done`.
- `wordsFit`, `endRequest`, `answerAt`: fit -- they read the request's rows only, which a story has too.
- Dashboard (`overruled`, `ceilingStop`): fit -- on the story's rows every ceiling stop is recognised and overrules no gate. A story's failed gate is followed by its own dead end, so main's gap case does not arise there.

## Findings

**F1. No test holds the words on a story.** `run.go::withWords`. Mutant: `if st.Story != nil { return text, nil }` at its top; all of `factory/tools/free` stays green. Before merge, not blocking.
Fix: one row in `story_test.go`: groups a and b, `stages=1`, `go_on --file` at each stop; the briefs of tests/b and report hold each word once.

**F2. A retry's words for one group reach the next groups.** `run.go::withWords`, `free.go::answerAt`. Input: tests/b at its dead end, `retry` with "retry-b". The brief of tests/c also holds "retry-b" under "What the person said when the step stopped ... they decide". The match is by stage only and the `resumed` row holds no group. The leak was in ef508861 already. Only a story meets it: a free checker group has no dead end. Before merge, not blocking.
Fix: `answerAt` copies the dead end's `group` into the `resumed` row; `withWords` takes the group and compares it for `retry` only; `go_on` stays for all. Test: the brief of c lacks b's words.

**F3. The new text speaks of a file a story's step does not write.** `assignments.yaml::part_ceiling_words`: "Where the file your brief asks for wants an account of it, write that it was not done". A story's stages before the report leave record rows (`part_story`), and a missing required section is a return, then a dead end. By reading; no model was run. Before merge, not blocking.
Fix: "Where the file or the record rows your brief asks for want an account of it, ..."; one wording for both roads.

## Verdict lines

- tests: fit_with_fixes -- main's rows kill the cut mutant; the story is unguarded (F1).
- one road: fit -- no branch by flow was added. Factory node: none, a merge.
- otherwise: fit -- tried: words with a cut step, at a group's first hand-out, after a retry. None ended without a door.
- VARIETY: fit.
- DUPLICATION AND CONSISTENCY: none found in the resolution: `grep withWords|pastCeilings|handCut|goOn(` shows one definition each.
- CODE QUALITY: none found: the five hunks read for dead branches and unread results.
- class completeness: brief makers walked: first, cut, retry; return, later page and answer turn by reading. Leftover: F2.

## Trail

- Read: the dispatch, CLAUDE.md, resolution.diff; `git diff ef508861 03cff7e6 -- factory`; in `free`: next, run, free, ceiling, lead, story*.go; `dashboard/factory.go` (parts).
- Earlier merge 0f1040fc: main's side touched nothing under `factory/`, so no function overlaps.
- DoD: `go build ./... && go vet ./... && go test -count=1 ./...`: every package ok (free 24.274s, dashboard 2.574s).
- Probes by `go test -overlay` from `scratchpad/t-11043EEQ-1` (`mutate_once.py` writes into the tree, which the dispatch forbids).
  - A, story with ceilings and words: PASS, `state done stops 7`. Its rows through the dashboard's functions: PASS.
  - B, retry then ceiling: `tests c retry-b in it: true`.
  - Mutant 1, a story skips `withWords`: survived (`ok factory/tools/free 20.953s`).
  - Mutant 2, `handCut` adds no words: the first form did not compile (invalid); the second was killed by `TestCeilingWordsOnACutStep` and `TestCeilingModes`.
  - Control: the DoD run, unmutated.
- `git status --porcelain` in the tree prints nothing after the last run; HEAD 03cff7e6.
