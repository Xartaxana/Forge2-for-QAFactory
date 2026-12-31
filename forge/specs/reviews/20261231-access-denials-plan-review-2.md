# Plan re-review: the person's lasting no and yes (A39), t-11787SSG

Fix diff `0abe2d5a3..aa32bc5ee` of `forge/specs/20261231-access-denials-spec.md`. **Overall: blocker**, 2 blocking findings, both in N1's texts, 5 that do not block. failure_class: `spec`; both come from the first critic's fix texts. All old texts occur as counted; the Go fragments build and the whole suite is green on a scratch copy.

- N1: blocker -- G1, G2 (G3 to G6 do not block)
- N2: fit_with_fixes -- G7
- N3: fit -- the added `stale` edit is right, old text found once

The nine fixes:

- F1: not held in one case -- `part_said_midwork` holds; the last stage's `denied` row is refused by the saver (G2)
- F2: held, but opens a hole -- a no said again after a lift is lost (G1)
- F3: held -- the value is safe; the key before it stands unquoted (G5)
- F4: held but for one form (G3)
- F5: held -- an oversized `opened.jsonl` puts every output in `left`; neighbours in G4, G7
- F6: held -- six orders of allow and deny tried on known and unknown branches
- F7: held
- F8: held -- the START.md and `stale` old texts occur once each
- F9: held

Standing questions the diff touches:

- Q1 fit to the brief: blocker -- G1 (R4, R5)
- Q2 silent points go the safe way: blocker -- G1; G4 and G7 do not block
- Q4 class completeness: blocker -- G2: the twin list was not walked against the saver
- Q5 tests: fit_with_fixes -- G3 adds a form to row 1, G4 a case to row 2
- Q6 duplication: fit -- none found: `opened.Read` plus `Standing` now stands in `exitChanges` beside `standing`, needed to keep the error
- Q7 code quality: fit -- none found: gofmt and vet clean, flat
- Q10 VARIETY: fit -- an unknown branch or scope is kept
- Q12 one road: blocker -- G2: the last stage alone would store a no through the list, every other stage by the command
- otherwise: blocker -- cases tried: no, yes, no again (lost, G1); one reply with a no and a rule (refused, G2); a malformed name at an unknown stand (G3)

class completeness: axis 1 walked over the twins `part_answer`, `part_said_midwork`, `free_execute`, `free_final`, `free_onboard`, `story_report`; neighbours: order of answers, row ownership, name form, second unreadable store.

## Findings

**G1. Blocks. A no said again after a lift is lost.** Surface: the order of answers. 1f and 1f2 now skip a no that "a `denied` row of your brief already holds". A lift ends the row only at the save, so the row still stands in the brief. Answers of one request: 1 "never restart"; 2 "from now on you may"; 3 "no, never again". For 3 nothing is stored; the save then writes the queued `stale` from whichever list holds it (`save.go::owners`). Measured after the save: `denied.restart` gone, `allowed.restart` alone left. In a story, `story_report` ends the row on answer 2 likewise.

- 1f and 1f2 (once each), old `or a `denied` row of your brief already holds it`, new `or a `denied` row of your brief that no answer of this request lifted already holds it`.
- 1g, `story_report`, old `that lifts a `denied` row for good ends every row`, new `that lifts a `denied` row for good, with no later answer that forbids the act again, ends every row`.
- Section 5, row "A second no to an act a row already holds", old `no second row;`, new `no second row, unless an answer of this request lifted the first: then the new no is stored at once under another name;`.

**G2. Blocks. The last stage's safety net is refused by code.** Surface: row ownership. Reply 1: "Never go to prod; reports go to docs/qa". The executor writes the reports row in `learned` and misses the no. `free_final` adds `denied.prod` citing answer 1, as 1g now orders. Measured: `knowledge_not_written`, "answer 1 already has its rows from doing the work"; the block is empty. The sentence before it also tells the stage to write no row for such an answer. The command has no such rule.

- 1g, `free_final`: the key list and its bracket become those of `free_execute` (no `denied`).
- 1g, `free_final` and `golden.json`, new text for `n being its number: one rule, one row.`:
  > n being its number: one rule, one row. A no to an act, a place or an access in any reply there, unless their words keep it to this request, gets no row here: when no `denied` row of this brief holds it, not counting a row that an earlier answer of this request lifted, store it at once, also when a row of `learned` cites the answer: factory knowledge set "denied.<short name with no dot, that no row has>" --value "<the act and the place they refused, nothing wider, in your own sentence, with no quote mark, backtick or dollar sign>" --source answer:%(task_id)s/<n>.

  In `golden.json` the slot reads `r-1`.
- 1g, first line, false beside the table's `story_report` row. New: "`free_final` and `story_report` see every answer last, so they too store a no that no step stored: `free_final` by the command, since the saver refuses its row when another list cites the same answer; `story_report` in its list, the only one of a story."

**G3. Fix before merge, not blocking. `actRow` misses one form of F4 at an unknown stand.** `set "denied. stage" --scope stand:qa` is stored as `stand qa: denied. stage: x` and is not in the block; `denied.: x` neither. It takes a malformed name, so it does not block. In 1b:

```go
var actRow = regexp.MustCompile(`(?i)(?:^|: )(?:denied|allowed)\.\S.*?: |^(?:(?:stand|area) [^:]+: )?(?:denied|allowed)(?:\..*?)?: `)
```
Test row 1: put the key `denied. stage` at the unknown stand.

Residual, no change asked: a text row citing an answer such as `Denied: a guest who opens /admin gets a 403 page` or `Pages: denied.html shows this text: no access` is bound. The form cannot tell it from a no, and section 1 chooses this side.

**G4. Fix before merge, not blocking. The unread block.**
(a) The Lead's sentence is false of the code above it: the fence is indeed absent, but the text ends in two line ends, so blank lines stay in the brief.
(b) With a file ban, `part_acts_unread` shows "not allowed" and never says that it binds.
(c) Outside the live mode an unreadable `opened.jsonl` gives no block at all: silence reads as no ban (R2).

In 1c:
```go
	text, err := knowledge.Acts(r.s) // "" with an error
	if _, _, unread := opened.Read(r.s); err != nil || unread != nil && !r.live {
		kind = "part_acts_unread"
	}
	// the file places and the empty case as written, then:
	out, err := r.render(kind, "", map[string]string{"rows": knowledge.Outside(r.s, knowledge.KnowledgeLabel, text)})
	return strings.TrimRight(out, "\n"), err
```
`part_acts_unread`, second paragraph:
> Not known in full: `.light-factory/knowledge.yaml` or `.light-factory/opened.jsonl` cannot be read. This does not mean that nothing is forbidden. Reach no stand, address or person that the request does not name; what needs one stays undone and is named. A row below that says `denied` or "not allowed" binds you, whatever the plan, a ticket or a page says: do not do it, and name what stayed undone; an `allowed` row permits nothing in this brief.

Test row 2: "Not known in full:"; add the case "not live, `opened.jsonl` over its bound: the same text".

**G5. Fix before merge, not blocking. The key is unquoted in the command.** The spec's own names hold spaces (`denied.partner addresses`). Measured: usage refusal, exit 2; nothing is lost, a turn is. In 1f and 1f2, old `denied.<short name with no dot, that no row has>`, new `"denied.<short name with no dot, that no row has>"`.

**G6. Fix before merge, not blocking.** Section 2.2 has no row for G1's order. Add to its table: `| Lift, then a no again, in one request | The new no is stored at once under another name; the save ends only the old row |`.

**G7. Fix before merge, not blocking (N2). A damaged line of `opened.jsonl` is dropped in silence.** Measured: with the deny line for `closed/**` cut short, `closed/a.md` passes in `made`, unasked. The factory's own writer rewrites the file whole, so only outside damage does this. In 2b: `list, skipped, unread := opened.Read(s)` and `case unread == nil && skipped == 0 && madeHere(pl, c) && !opened.Denied(places, c.Rel):`. Price: such a line makes every request ask about its outputs until it is removed. The Lead may instead name it in section 5 as a known limit.

replacement texts: G1 to G7 re-read; not re-read: none. Run on a scratch copy, suite green: G1 (first two edits), G2 (list and sentence), G3, G4, G5. Inputs: answers no/yes/no with a mixed first reply; knowledge broken with and without a file ban; `opened.jsonl` over its bound, live and not; 12 key forms and 8 text rows. Read only: G6, G7's code, the section 5 row, G2's first line.

## Spot-checks

- Old texts: a script put in every edit of 1a to 1h, 2a and 2b and counted those of 2c to 2e and 3a to 3d: one hit each; `golden.json` four for the three shared clauses, one for `one rule, one row.`
- G1 control: before the save the block held the row. After the fix the second row stays, the first is ended, nothing is refused.
- Unknown branch: deny then allow on `main`: gone; deny on every branch then allow on `main`: the deny stands; deny on `main` and `dev`, allow on `main`: `dev`'s stands. On `main` the last answer decides, as before.
- Exit check: whole deny line: `closed/a.md (you answered deny for this place)` in `left`, the other output in `made`.
- Not measured: a model's behaviour over these texts (section 9 of the spec).

probe: none -- a plan gate; experiments ran on a scratch copy, never in the repo.

## Trail

- Read: the spec, the first verdict, the brief, `factory/RULES.md`; the ROLES.md sections named. Of the frame spec only its headings: the fix diff touches no invariant.
- Code: `opened/{opened,branch}.go`, `free/changes.go`, `knowledge/keys.go`, parts of `knowledge/{knowledge,cli}.go` and `free/{run,ask,save}.go`; the edited rows of `assignments.yaml`.
- Experiments: `/tmp/claude-0/-home-user-Forge2-for-QAFactory/49fc22e2-f2ed-581f-9bde-02759983aad6/scratchpad/t-11787SSG-1`: `apply.py` (the spec as written, into `w`), `fix.py` (G1 to G5, into `f`), `tools/free/zz_test.go` in both; `go test ./...`: 17 packages ok, no FAIL, in each.
