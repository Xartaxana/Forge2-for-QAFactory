# Mask doors: what the coordinator decided (session 9cf18f42, 25.12.2026)

Cloud session 9cf18f42 led one task: close the secret mask's open readings at one home and fix the "reply used" print (records L-658VCS, L-659CWD, L-654EEQ part 2). The Architect's local session started it by the owner's word of 25.12.2026 and checks this list afterwards. By the host's session data the session's model is the one the host binds to the Architect, so by `forge/COORDINATOR.md` (Tiers and roles) it is an Architect leading Lead-class work its task gave it; an accept is written `--by architect`. The owner was away for all of it and was asked nothing. Every item is reversible and stands "decided by the Lead, until the owner's word". Nothing here was merged or pushed to `main`.

The work: brief `forge/specs/20261225-mask-doors-brief.md`, measurement `measure/runs/20261225-mask-doors/README.md`, branch `w/mask-doors`.

## The ruling this work follows

D-136CWD of 25.12.2026 is not on `main`; its text as the task gave it:

1. One home. The reading "a token on the line after its word, the lines kept" moves from `knowledge.Redacted` down to `local.Store.RedactText`, so every direct caller (27 sites in 14 files of `factory/tools`) prints through it with no change at a call site. `knowledge.Redacted` keeps today's output as a floor: its existing test rows stay green byte for byte.
2. O1: a header name of the shipped secret table followed by a line holding a scheme word and an opaque value (`Authorization:` then `Basic <value>`), or one opaque value alone, is masked by that same reading.
3. O2: the other doors of `view` print through the same home with their lines kept. The one-line reading is NOT added there: it hides ordinary nested keys.
4. O3: `local.Store.Check` refuses a record whose pair is split over two lines, by the same reading, with the refusal the one-line pair gets.
5. Before any code, a measurement on real project text; a newly masked ordinary line is a defect of the reading: narrow the reading (the value must have a secret shape of the shipped table or follow a scheme word), never spare a caller.
6. Error direction: toward masking for an opaque value of a secret shape; a line of ordinary words is never masked. Awkward inputs, each a test row: Windows line ends, a blank line between the word and the value, indentation, a header word at the very end of the text, the word `<secret>` already in the text, a YAML key with nested ordinary keys under it, a value that is a URL, a 0-byte text.
7. `askedText` says "reply used" only of a reply a stage was handed; a second reply that reached no stage is named as not taken in.
8. If one home cannot serve O2 or O4 without sparing callers or masking ordinary lines, that part stops and returns as a fork. No new command, file format or document. At most 150 nonblank code lines in `factory/`, tests aside.

## Where a measurement differs from the task's text

- C1. **Three callers print past the home.** Besides the 27 sites of `RedactText`, three places call the raw table function: `local/store.go::RedactJoined`, `collect/collect.go::words` and `cmd/factory/project.go::prepare` (`git grep -n "\.Redact(" -- 'factory/*.go'` less tests). `words` redacts and then calls `Check`; once `Check` reads pairs it would refuse words the command has just redacted. All three are routed to the home in node A (one word each).
- C2. **`knowledge.Redacted` loses no code.** The ruling says the reading "moves down". Its rows include the look-alike of the earlier fix (`password:` and a sentence whose first word is 8 characters or longer is masked as on one line), which only the wide one-line reading gives. So `Redacted` keeps its own reading for the person's words, and the home below gets a second, narrower one. Both stand; the rows are green on the prototype with no edit.
- C3. **Two line ends are already read by today's table.** `password:`, U+2028 or U+001C, then a value is hidden whole today: the code row's value class counts those characters as part of the value. The floor keeps that output.

## Decisions

- D1. **The reading asks the table, pair by pair.** For a line that looks like a value, the last non-blank line before it is its word line; the pair is masked when the table hides the value on one line and leaves it shown as the text stands. No word list, no pattern, no data row: the table stays the one judge (AR-15), a project's own `secret_patterns` included. Undo: revert node A's commit; no caller changed.
- D2. **What a value line is (the narrowing of ruling item 5).** One field, or a scheme word and one field, a lead `- ` aside; the value is made of the bearer row's characters and holds a digit, or of the key-assignment row's characters and is 16 or longer. Measured: 0 newly masked lines of 34,572 in the four text sets, against 1 ordinary line for the wide reading. Undo: one function.
- D3. **Named limits of D2, each shown as today (error toward showing an ordinary line).** `Cookie:` then `name=value` on the next line; a value under 16 characters with no digit (`Basic` and a 12-letter value); a value holding a character outside those sets (`@`, `:`, `$`); the word and its separator on different lines. The last is still masked for the person's words by `knowledge.Redacted`. Why: each wider form masked an ordinary line in the controls (a `KEY=` line above a `NAME=value` line, a code call, an identifier). A fork for the Architect is F1 below.
- D4. **A URL value is not masked by the pair reading.** `://` is outside both character sets. A credential inside a URL is read by today's rows on its own line.
- D5. **The lines stand; only the value's bytes become the mask word.** The word line is not masked by this reading (`Authorization:` stays), unlike the one-line mask of `knowledge.Redacted`, which joins word and value into one mask. Indent, a lead `- ` and every line end stand byte for byte.
- D6. **The mask word gets one home, `local.Mask`.** `local` must write it, `secret_rows` and `knowledge` already import `local`, so both are defined by it (the earlier fix's D8 left two copies).
- D7. **A blank line between word and value reads as nothing**, any number of them.
- D8. **No designer.** The brief touches more than three files; a designer was not called (journal `dispatch_skipped`): the reading is the measurement's own prototype and a designer has no shell. The independent context is the plan critic, owed anyway.
- D9. **The measurement prototype was written by the coordinator** in the scratchpad (journal `dispatch_skipped`), kept as `measure/runs/20261225-mask-doors/store-candidate.diff`. It is a probe; the builder writes the code from the brief.
- D10. **"Reply used" is counted in the row that hands the brief.** The `answer` list of the `stage_start` row holds the question's number once per reply handed; no new field. The story road on `origin/w/story-flow` counts `bug_answer` the same way. Undo: revert node B's commit; an old row reads as before.
- D11. **Named cost of D10.** A record written before this change holds the number once even when two replies were handed in one turn; its second reply is then named "not taken in". No reply is lost from the print.
- D12. **A reply still waiting for its stage, and a changes question's option, keep the word "reply used".** The first is handed when its stage ends; the second is read by code. No third word was added.
- D13. **The public project was cloned read-only outside the tree** (`/home/user/e-semenyuk/mybooks`, commit a25b0801), nothing of it committed; the measurement printed file, line and class only.

## Forks returned to the Architect

- F1. **The named limits of D3: mask them, or leave them shown.** Ruling item 6 says an opaque value of a secret shape errs toward masking. Four forms of a split pair are shown by the reading as it is built: a cookie pair on the line after `Cookie:`; a short value with no digit after a scheme word; a value holding `@`, `:` or `$`; a word and its `:` on different lines. Each was tried wider in the measurement's controls and each wider form masked an ordinary line (an environment key above its sibling, a code call, an identifier), which ruling item 5 forbids, so the narrow form was taken (safest and reversible: one function). What the Architect decides: whether any of the four is worth a data row of its own in `factory/data/secret-patterns.yaml` (a row reads across a line end at no cost in code), measured the same way. Nothing is built for it here.
