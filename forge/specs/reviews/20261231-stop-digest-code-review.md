# Code review: the stops of the story, a digest and the full list (t-11804CWD)

Commit `e74e49847` on ff5d897ce, against spec version 2 (sha256 `9356368c72ee`).

stop-digest diff: fit_with_fixes -- the file, the texts and the consent work as ordered; five small fixes before merge, none blocks

## Findings

**N1. Fix before merge. A cut in the middle of the file's write leaves a short list for good.** `factory/tools/free/stop.go:165`. `Create` opens the final name and then writes; the next `next` meets "exists already" and leaves it. Reproduced in a scratch clone: a list of 261 bytes cut to 40 is still 40 after the next look. The person would agree to a "full list" that is not full, and nothing says so. The window is tiny, hence no block. The builder named it.
Fix, in place of lines 165-168; `Write` goes through a temporary name:
```go
	if _, err := r.s.Read(name); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return r.s.Write(name, []byte(agentLine.ReplaceAllString(q.Text, ""))) // whole or not at all
```

**N2. Fix before merge. The repeat never says "digest".** `factory/data/assignments.yaml:468`. The chat command's page now excepts only a question whose line "orders a digest"; this row orders "tell them ... in a few lines". Read literally, the page still wants the repeat word for word.
Fix: "then tell them in their language, in a digest of a few lines:".

**N3. Fix before merge. "Go on with what stands after it": "it" has lost its noun.** Same row, last paragraph. The cut clause held "show the person this". This is the sentence that says not to wait. The spec ordered the cut, so the slip is the spec's.
Fix: "For the agent only: go on with what is printed after this question, without waiting."

**N4. Fix before merge. A docs sentence is now false.** `factory/docs/story.md:58`: "Your agreement holds for what you were shown". They are shown a digest; seven lines above, `go_on` covers the whole list.
Fix: "Your agreement holds for the whole list of that stop."; in the next sentence "a row you saw" becomes "a row of it".

**N5. Fix before merge. A repeat's file after a cut is untested.** Mutant `q := stops[0]` survives: with it, a repeat left open by a cut is printed with a dead path.
Fix in `stop_test.go`, `TestAChangeIsShownByItsWords`, around `shows(4, "left open by a cut")`: before it `list := filepath.Join(rec.Dir, "questions", "4.txt")` and `testpkg.Must(t, os.Remove(list))`; after it `testpkg.Ok(os.Stat(list))(t)`.

**For the Lead, on the spec.** The plan review's F4 asked for the list in the chat "in their language". The spec and all four rows say only "show it in the chat", so the person may get the English rows again. Add the three words, or say why not.

## The eleven points of the plan review
F1 in the diff (START, the page and its golden copy, the last paragraph; the clause on a cut way on kept), except N2 and N3. F2, F3, F5, F6, F7, F8, F9, F10, F11 in the diff. F4 in the diff except "in their language".

## Read as the chat's agent
- What to write: clear, in order, one line per row.
- What never to leave out: clear; EVERY wins over one screen, and groups shrink first.
- When to wait: clear at the three stops ("Show the digest, end your turn and wait"); at the repeat, after N3.
- "The sources that were read" for "the sources read": same meaning, accepted.

## Edges
- E1: holds; `2.txt` is its own, `1.txt` is never reopened.
- E2: holds; the file is written before either carry. Comparison prints nothing; a lifted stop prints its one line, now naming the `.txt`.
- E3: holds; the text is masked before both writes, and the test sees it.
- E4: holds by reading: `writeQuestion` returns its refusal before `listBeside`.
- E5: a cut after the question heals (kill 2); a cut inside the write does not, N1. Two at once: the second finds the file, no error.
- Permission question: still word for word; its line orders no digest.
- Text left that orders the whole list: `part_ask_list` (`assignments.yaml:212`) shows other open questions word for word. No shipped row reaches it with a stop: only `story_sources` and `story_plan_check` stop, and neither is last on its route. No fix. `.claude/` has none.

## Verdict lines
- Tests: fit_with_fixes -- the builder's check would have shown the effect failing: its red runs name the missing file, and I repeated one. The expected text is built apart from the code's pattern. One new test, no duplicate; 25 test lines to 24 of code. Gap: N5. No code can show whether a digest is good; that waits for the next run.
- Duplication and consistency: none found: `For the agent only` and `questions/` over `tools/**/*.go`; one stripper, one writer.
- Code quality: none found beyond N1; `listBeside` is 11 lines.
- One road: fit -- no language, project or program name in code or texts.
- project differs / free agent / harness: fit -- answered in the spec; path, link, chat.
- otherwise: fit -- tried: a step with no text of its own (general row); an unfamiliar performer (counted under its word); an older package's stop (shown as before); a file already there (kept).
- Architecture: fit -- question, `shown` and consent unchanged; producer and texts in one commit.
- Variety: fit -- nothing blocks on an unknown value.
- Hygiene: fit -- no CRLF added; no ratchet row or universality exclusion touched.

class completeness: surface = texts that order how a stop is shown, and the file's writes; walked START, page, golden copy, five rows, docs, `.claude/`; missing, short, existing and repeated file.
replacement texts: N1 to N5 re-read; N1 and N5 run in scratch, `ok` (first stop, repeat, removed file, lifted, comparison); not re-read: none

## Trail
- Control, clean clone of `e74e49847`: five stop tests, `ok factory/tools/free 4.741s`.
- Probes by `mutate_once.py --root` on that clone, tree clean after each:
  1. agent lines left in the file: `outcome: killed`
  2. `openStop` call without its stops: `outcome: killed` (look 1, file not found)
  3. `q := stops[0]`: `outcome: survived` (N5)
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11804CWD-1`. The builder's tree: status empty.
- Read: the given files; the full diff; `ask.go:195-210, 398-435, 685-700, 738-800, 868-915`; `run.go:575-625`; `store.go:444-527`; `story.md:47-75`; `assignments.yaml:212, 230, 315`; stops in `free-stages.yaml`; ROLES `## critic`.
- Not done: the branch is not on origin, so there is no CI run to read; staticcheck and the ratchets are taken from the builder's report.
