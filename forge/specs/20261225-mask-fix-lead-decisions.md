# Mask fix (Q52): what the coordinator decided while the owner was away

Cloud session a7c9b3db of 25.12.2026 led one task: `knowledge.Redacted` misses a token on the line after its word (ruling Q52 of `forge/specs/20261224-story-flow-seams.md`, section 13). By the host's session data its model is `claude-fable-5-2`, the Architect's model, so by `forge/COORDINATOR.md` (Tiers and roles) the session is an Architect leading Lead-class work its task gave it; the accept is written `--by architect`. The owner was away for the whole of it (W-789CWD). Each item is reversible and stands "decided by the Lead, until the owner's word". Nothing here was merged or pushed to `main`.

The work: task `t-11045VCS`, branch `w/t-11045VCS`, the brief `forge/specs/20261225-mask-line-after-brief.md`.

## Where a measurement contradicts the task's text

- C1. **The caller list.** The task names five caller files of `knowledge.Redacted`. On `main` at 84f85dad there are six call sites in three files, all under `factory/tools/free` (`state.go` 2, `ask.go` 3, `free.go` 1; `git grep -n "knowledge\.Redacted" -- 'factory/*.go'` less tests). `factory/tools/journal/account.go` and `factory/tools/dashboard/testing.go` call `knowledge.OneLine`, not `Redacted`.
- C2. **`OneLine` had the hole too.** The task says `OneLine` catches the token. It does not when the word ends a header line: `"Authorization: Bearer\n"+token` came out of `OneLine` with the token raw (its first pass masks the header line and the word with it; the joined pass no longer sees the word). Measured by a probe on `main`; the brief's section 1, row 5.
- C3. **`password:` then the value.** The gap is not in the data table: the row that reads `password:` and a bare value is extension 3 in the code of `factory/tools/secret_rows/secret_rows.go`. The data table's `key-assignment` row already reads a line end.

## Decisions

- D1. **The home is the masker in `factory/tools/knowledge/knowledge.go`, not a data row.** The table has a second reader (the forge's commit scanner, `forge/hooks/secret_scan.py`), `local.Store.Check` refuses a record by the same function, extension 3 is code outside the task's zone, and a project's own `secret_patterns` row would stay uncovered. Undo: nothing to undo, no data row was touched.
- D2. **The rule.** `Redacted` shows a byte only if two readings both show it: today's reading (the floor, untouched) and the table's reading of the same text on one line (every run of white space one space, the lead `- ` before it, the form `OneLine` already judges). So a line end, a blank line, an indent or CR LF between a word and its token read as a space; the error goes toward masking; nothing that today's `Redacted` hides is shown. Undo: revert the task's commits; no caller changed.
- D3. **The honest look-alike.** `password:` and an ordinary sentence on the next line is judged exactly as the same words on one line are judged today: a first word under 8 characters leaves the text whole; a longer first word is masked with `password:` and the rest of the sentence stands. This is today's one-line behaviour, not a new rule. A header name and a sentence (`Set-Cookie:` then `SameSite=Lax is missing ...`) stays whole.
- D4. **`OneLine`'s hole (C2) is closed in the same round**, through `Redacted`; `OneLine`'s body is not rewritten. Its output changes only where it leaked.
- D5. **`view`'s other doors keep today's reading** (`Outside`, `Quoted`, `flat`, `viewed`, the rows and the index). They print outside documents and stored rows, where a key named `password:` with nested keys on the next lines is common: `"password:\n  description: the login password"` loses `password:` and `description:` under the one-line reading (measured). That is a cost for an agent reading a project's documents (P7), so it needs a measurement on real check output first. Left as a record for the Architect, not decided here.
- D6. **Three rounds, two of them my own spec defects.** Attempt 1 followed the brief's first order (the table after the one-line reading) and its builder measured that a header value hidden today was shown. Fix round 1 followed the brief's second order (a union inside `view`) and its builder measured the same class through `view`'s two forms. Both rejects are `failure_class: spec`. After the second, by `forge/COORDINATOR.md` (Escalation and delegation) the card is judged as a task: the cause was one idea, putting the new reading inside the layers of a masker that gives no spans and reads its own output; the answer is to keep today's output as a floor and take the new reading as an independent second view. No designer was called (journal `dispatch_skipped`): the option was already measured by the fix builder, and a designer has no shell to measure.
- D7. **A seeded random probe is part of the test** (20,000 texts; 200,000 once by hand): the floor is a property over all texts, and two rounds of hand-picked rows missed it.
- D8. **The mask word is written once in `knowledge.go`** as a named constant that points at its home (`secret_rows.go::marker`, unexported, outside the task's zone). With any other mask word (the test doubles) a redaction is read as one changed run, as `local.Store.RedactJoined` does.
- D9. **The estimate.** The dispatch named 40 nonblank code lines; the task's own text asked for the smallest change. The span reading costs more (the final count stands in the pull request text). Over twice the estimate owes an audit for unneeded code (COORDINATOR, Package changes): the critic's dispatch carries that question.

## What stays open (not done here, each with its place)

- O1. `Authorization:` and a bare opaque value on the next line (`"Authorization:\nBasic <value>"`) is masked by neither reading.
- O2. `view`'s other doors (D5).
- O3. `local.Store.Check` accepts a record whose pair is split over two lines; the secret is then stored and masked only at print.
- O4. Direct callers of `Store.RedactText` that print text with its lines: 28 sites in 14 files of `factory/tools`.
- O5. A pair split only by U+001C to U+001E (line ends to the model view, no white space to Go's `strings.Fields`) is not read as split.
- O6. The build's own records of this class live on `claude/wonderful-galileo-pt6864` (`L-653EEQ`, `L-654EEQ`); they were not on `main` when this session ended, so no note was put on them here.
