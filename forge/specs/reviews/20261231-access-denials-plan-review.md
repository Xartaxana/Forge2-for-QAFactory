# Plan review: the person's lasting no and yes (A39), t-11786SSG

Spec `forge/specs/20261231-access-denials-spec.md` at 0abe2d5a3. **Overall: blocker**, 6 blocking findings, 3 fixes that do not block. failure_class: `spec`. The design holds: N1's code and N2 were built as written on a scratch copy, and all Go packages stayed green. What fails is in the words stages read and in three unknowns that pass.

- N1: blocker -- F1 to F5
- N2: blocker -- F5, F6 (F7 does not block)
- N3: fit_with_fixes -- F8

Standing questions:

- Q1 fit to the spec's brief: blocker -- F1 (R8: "any answer in any request"), F2 (R4)
- Q2 silent points go the safe way: blocker -- F4, F5
- Q3 seams: fit -- P3b, P3c and P3d stay untouched; P3c's reader gets story acts only with F9
- Q4 class completeness: blocker -- F1, F2: `part_said_midwork` and `story_report` are twins of `part_answer` left out
- Q5 tests: blocker -- F6: a row rests on a false premise
- Q6 duplication and consistency: fit -- none found: one walk `decides`, one render site; grepped `Allowed(`, `Standing(`, `wholeRows(`, `Backward(` over `factory/tools`
- Q7 code quality: fit -- none found in the quoted code: it is short, flat, gofmt and vet clean
- Q10 architecture, VARIETY: fit_with_fixes -- invariants are named; an unknown branch, scope or kind of no is kept; an unreadable store is F5
- Q11 judgment in code: fit -- code reads a key and a source; `actRow` reads a label an agent wrote, not the person's words
- Q12 one road: blocker -- a lift works on a free request and not in a story (F2)
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in the spec
- otherwise: blocker -- cases tried: a no said late (lost, F1); a second no to one act (doubled, F2); a store cut or too large (F5); an unknown stand (kept)
- volume: fit -- see Spot-checks

## Findings

**F1. Blocks. A no heard outside `part_answer` never becomes binding.** Surface: the roads by which words reach a stage. When the person adds words to a question whose stage has passed, the stage at work gets `part_said_midwork` (`ask.go::answerTurn`, `::withMidwork`), which holds no storing command. The last stage cannot catch it: 1g gives it `allowed.` only, "anything else is a text row", and a text row is not in the block. Input: "and never touch qa", added while the executor works. Result: a plain note.

Also, 1g's "no `denied` row of this brief cites" makes the last stage skip a whole answer. "Never go to prod; reports go to docs/qa" loses the second half.

- 1f, new edit: in `part_said_midwork`, before ``The file: ` ``, insert (the end of that text is pinned by `stop_test.go`):
  > A no to an act, a place or an access in this reply you store at once, unless their words keep it to this request or a `denied` row of your brief already holds it: factory knowledge set denied.<short name with no dot, that no row has> --value "<the act and the place they refused, nothing wider, in your own sentence, with no quote mark, backtick or dollar sign>" --source answer:<the last folder name of `%(task)s`>/%(n)s.
- 1g, `free_final` and its golden text, key list: `only for denied.<short name with no dot> (a no to an act, a place or an access that no `denied` row of this brief holds yet), allowed.<short name with no dot> (an act the person allowed for later requests too), stand.name,`; and `(denied, allowed, areas and secret_patterns only from`.
- 1g, `free_final`, drop the `whose reply settles ...` edit. Instead, old `n being its number: one rule, one row.` (once in the row, once in `golden.json`), new `n being its number: one rule, one row, but none for a no that a `denied` row of this brief already holds.`
- `story_report`: the text in F2.

**F2. Blocks. A lift can be lost, or leave a second no standing.**
(a) Story: the block says "end the row in the list where your brief keeps knowledge rows". A story step before its last has no such list ("what outlives the request is kept by the last step, not by you"), and `story_report` ends only `stops` rows. "Yes, from now on you may", said to the tester, ends nothing, and the no binds for good.
(b) Section 2.2 step 4, answer "No": the spec says nothing changes, but 1f orders every no stored under a name "that no row has". Measured: the taken name is refused, so the stage takes another. The person later lifts one `KN-<n>` and the twin still binds.
(c) "From now on you may" ends the no and orders no `allowed` row, so the next request asks again.

- 1f, old `unless their words keep it to this request (the word deny`, new `unless their words keep it to this request or a `denied` row of your brief already holds it (the word deny`.
- 1d, old `If their answer lifts it for good, end the row in the list where your brief keeps knowledge rows: {...}.` New: `If their answer lifts it for good, end every row that holds this act, in the list where your brief keeps knowledge rows; a step of a story before its last has none and leaves it to the last step: {...}. When the act is one that waits for their word, such a yes is an `allowed` row too.` The `{...}` is unchanged.
- 1g, `story_report`, new text:
  > `knowledge`: each reply above that settles something lasting becomes a row (an act they allowed for good: the key allowed.<short name with no dot>; a no to an act, a place or an access that no `denied` row of this brief holds yet: the key denied.<short name with no dot>); a result of this story does not. An answer of this request that lifts a `denied` row for good ends every row that holds that act: {"stale": "<the KN-<n> of that row>", "why": "<what they said>", "source": "answer:%(task_id)s/<n>"}.

**F3. Blocks. The storing command can run the forbidden act.** 1f has the agent put the no between double quotes and bars only quotes. A no is often about a command. A POSIX shell runs what stands in backticks or `$(...)` there: `"never run `echo EXECUTED`"` printed `never run EXECUTED`.
- 1f, old `in your own sentence, without quotes>`, new `in your own sentence, with no quote mark, backtick or dollar sign>`.

**F4. Blocks. `actRow` misses a stored no and binds ordinary rows.** Measured with the installed program:
- Missed: `set "denied. stage"` prints `ok KN-2`, a real key row, and the block lacks it. `Denied.uat` becomes a text row and is missed too.
- Wrongly bound (rows citing an answer): `Access of a guest to /admin: denied: a 403 page is shown`; `Upload types: allowed.pdf and .png`; `Roles: denied.html is the page a guest sees`. A stage would then not test `/admin` as a guest.

Fix, 1b: a key row is told by its key, a text row by the label's whole form.
```go
var actRow = regexp.MustCompile(`(?i)(?:^|: )(?:denied|allowed)\.\S.*?: |^(?:(?:stand|area) [^:]+: )?(?:denied|allowed): `)
// in the loop of Acts, in place of `text` and the old condition:
name, _, _ := strings.Cut(e.Key, ".")
if fromAnswer(e.Source) && (name == "denied" || name == "allowed" || e.Key == "" && actRow.MatchString(e.Text)) {
```

**F5. Blocks. Two unreadable stores read as no ban.**
(a) `opened.jsonl` over 1 MiB, `c/**` denied, the plan names `c/`: measured `left 0 made 1`, a pass unasked. The spec calls it a known limit; the function's own comment says "Unsure is shown, never passed", and two lines close it. In `exitChanges`:
```go
list, _, unread := opened.Read(s)
places := opened.Standing(list, opened.Branch(s.Project))
...
case unread == nil && madeHere(pl, c) && !opened.Denied(places, c.Rel):
```
Section 5's row becomes: "no row stands and no plan output passes: all is asked".
(b) `knowledge.yaml` broken, not live, `c/**` denied: 1c returns early and the readable file bans go unsaid. End `part_acts_unread` with an empty line and `%(rows)s`, and in `acts`:
```go
kind := "part_acts"
text, err := knowledge.Acts(r.s)
if err != nil {
	kind, text = "part_acts_unread", ""
}
// the file places as written, then:
if text == "" && kind == "part_acts" {
	return "", nil
}
return r.render(kind, "", ...) // the slots as written
```

**F6. Blocks N2. "Detached HEAD" is not the unknown branch.** `opened/branch.go::headOf` returns the commit id there; measured, a deny given on `main` does not stand. Test row 2 fails for a branch deny. Second, on a truly unknown branch 2a skips an allow before it can replace a deny, so `m/**` denied and then allowed on `main` is shown to the person as "not allowed".
- Test row 2: "with an unreadable `.git/HEAD` a deny stands, an allow does not, and a deny that a later allow of the same glob and branch lifted does not".
- 2a, `Standing`:
```go
if branch != Unknown && r.Branch != branch && r.Branch != Any {
	continue
}
last = append(slices.DeleteFunc(last, func(o Row) bool {
	return o.Glob == r.Glob && (branch != Unknown || r.Branch == Any || r.Branch == o.Branch)
}), r)
// after the loop:
if branch == Unknown {
	last = slices.DeleteFunc(last, func(o Row) bool { return o.Option != "deny" })
}
```
- Section 5, Branch unknown, add: "A detached HEAD is known by its commit: a deny of another branch does not stand there, as today."

**F7. Fix before merge, not blocking. 1h says something false.** "A place where you did not allow changes" also fits every place nobody asked about, and results there are not listed. In both 1h texts: `or one in a place where you answered deny,`; the marker: ` (you answered deny for this place)`.

**F8. Fix before merge, not blocking. Product pages left false.**
- `factory/START.md` tells of the same exit check and is in no `owns`. Add it to N2. Old `A deleted file is never taken for a result` (one hit), new `A deleted file, or one in a place where you answered `deny`, is never taken for a result`.
- `docs/knowledge.md`, `stale` part (3c): old `For `areas`, `secret_patterns` and `stops` a `set` whose source is not an answer is refused first` (one hit), new `For `areas`, `secret_patterns`, `stops`, `denied` and `allowed` a `set` whose source is not an answer is refused first`.

**F9. Fix before merge, not blocking. `on_earlier_answer` has no place in a story step or a checker's file.** Their record is `findings` rows or a Markdown file, and P3c reads only `work.json` and `save.json`. 1d, after ``(`at` in `<n>.json`)``: `; a step of a story before its last writes this as a `findings` row that begins `On an earlier answer:`, a checker as such a line of its checks file, and the last step carries those into that list of save.json.`

## Seam and class notes

class completeness: axis 1 (one road for one action) walked over every place that hands a stage the person's words: `part_answer` (F3), `part_said_midwork` (F1), `part_answer_list` (rendered with `part_answer`: covered), `part_ceiling_words` and `part_retry_words` (no `answer:` source: fork F5, ruled); over the last stages: `free_final`, `story_report` (F1, F2); over the pages on the exit check: `free-request.md`, `story.md`, `README.md`, `safety.md`, `START.md` (F8). `free_execute` and `free_onboard` need no `denied` key: they get the command.

Order of events: a no before the mark is stored. Two nos at once: the lock waits 10 s, then the refusal is visible. A lift never saved: the no stands. A no in a cut brief: the known gap, one step.

F1's departure from R6 and the gap of F3 (forks of section 10) are the Lead's rulings, not reopened. The safe-side rule that a bare "no" lasts is visible to the person through the last stage; a stopped request shows it only when it later holds something back.

replacement texts: F1 to F9 re-read; not re-read: none. Run on the scratch copy, whole Go suite green: F3, F4, F5, F6, the `part_said_midwork` text, both 1f edits, F9 and F2's 1d edit but for its last sentence. Inputs traced: readable, absent and oversized `opened.jsonl`; healthy, absent and broken knowledge, live and not, with and without a file ban; 14 row forms for `actRow`; branch known and unknown. Not run, read only: the `free_final` and `story_report` texts, F2's last sentence, F7, F8.

## Spot-checks

- Old texts: every quoted old text occurs as counted, by script (one each; four in `golden.json` for the three shared clauses, one for `whose reply settles`).
- `knowledge set` with `answer:` before the onboarding mark and while a request runs: works, `ok KN-1`, exit 0; the next brief carries the row. Before the answer exists: refused. With a `found:` source: refused.
- Lock held: refused after the wait with `record busy: retry the operation`, exit 1. Emergency stop: refused.
- `on_earlier_answer`: `gateWork` and `gateSave` give no problem with it or without it.
- `part_acts` over an empty store: nothing is added. Unknown stand: `stand qa: denied.qa: ...` stands in the block.
- Volume: tests 42 (30 + 12, the plan's estimate) plus 0 on the branch; code 63 nonblank lines measured from the built nodes, comments included (46 + 17; the plan says 53), plus 0 on the branch. It holds. The fixes add about 10 code lines and one case to a planned test row.
- base 0abe2d5a3 is origin/main: no. 5 commits behind, none touches `factory/`; harmless, re-measure at the cut.
- Not measured: any behaviour of a model over these texts; that is section 9.

probe: none -- a plan gate; the experiments ran on a scratch copy, never in the repo.

## Trail

- Read: the spec, its brief, `factory/RULES.md`, both PRINCIPLES files (long lines cut at 900 characters), `forge/TESTING.md`, `forge/siblings.md`, `forge/project/ROLES.md`; section 1 of the frame spec (lines cut the same way); P3a and Q2 of the phase-3 spec; of the free-fixes spec only the lines a grep for N1 and Q2 gave.
- Code: `knowledge/{keys,knowledge,cli}.go`, `opened/{opened,branch}.go`, `free/{changes,save}.go`; parts of `free/{run,ask,next,gates,free}.go` and `cmd/factory/main.go`; the rows of `assignments.yaml` named above.
- Experiments: `/tmp/claude-0/-home-user-Forge2-for-QAFactory/49fc22e2-f2ed-581f-9bde-02759983aad6/scratchpad/t-11786SSG-1`: `old.py` (old texts), `apply.py` (N1 code and texts but 1g and the wording of 1h, N2 code), `walk.sh` (installed program), `fix.py`, `fix2.py` (the fixes); `go test ./...` after each: no FAIL at the end. One earlier version of the F1 text failed `stop_test.go:479` and was moved.
