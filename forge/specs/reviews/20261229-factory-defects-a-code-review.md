# Code review: factory defects, part A (t-11602CWD, critic, 29.12.2026)

part A (`git diff w/factory-texts...HEAD`, code at 96c11abe3): fit_with_fixes -- the code does what the spec orders; two new texts mislead on the road (F1, F2), one contradicts its own paragraph (F3), the tests have three small faults (F4 to F6).

No finding is a blocker; all six are fixed before merge. F1 to F3 come from the spec's texts.

## Findings

**F1. The refusal calls innocent words a secret and names no place** (`factory/tools/free/next.go::readReply`).
Order: a checker's reply holds `Sign-in with a wrong password: rejected with 401.`; the leading agent passes it with `said --checker`; the answer is `secret detected`. There is no secret, and no line is named in a reply that may be long. Until it is recorded every `next` refuses (`needSaid`), in night and comparison too. The agent can reword the file, but only by guessing. Before this diff the reply was taken. Also refused: `Reset password: https://...`, a JSON body with `"password":"wrong"`, a `Set-Cookie: sid=...` line.

**F2. "given in the chat" loses the password a step asked for** (same place).
Order: a step asks for the test user's password; the person gives it; the reply is refused; the agent writes the refusal's second example; the step reads "given in the chat", but a subagent has no chat. It cannot sign in. Before, the raw value stood in `questions/<n>.answer.md`. The right move is in `factory/craft/stand.md`: name the variable.

Replacement for F1 and F2, the whole `if` block (a match that exists only across two lines names no line):

```go
	if err = s.Check(text); err != nil { // as the request (start)
		at := ""
		if i := slices.IndexFunc(strings.Split(text, "\n"), func(line string) bool { return s.Check(line) != nil }); i >= 0 {
			at = fmt.Sprintf(" (first at line %d)", i+1)
		}
		return "", fmt.Errorf("free: the reply: %w%s; nothing was recorded. In that file put plain words in place of the secret and of the name and sign before it, such as `the test user's password, in the team vault` or `the test user's password, in the variable MEMBER_PASSWORD`; where it is no secret, drop the sign after the name, such as `the wrong password was rejected`. The steps see only the words of this file: a value a step needs must first stand where the project keeps such values, and the words name that place; save the file as UTF-8 and give the same command again", err, at)
	}
```

**F3. The new sentence of item 20 is surplus, and wrong in one case** (`factory/docs/knowledge.md`, "A request also adds knowledge").
The paragraph already says "one of them that stands only in another file is left out without a message". The new "unless it comes from your answer in this request" is too wide: `plan.json` and `work.json` both cite answer 1; `save.go::owners` gives it to the planner's list; the `work.json` row is dropped silently. Replacement: delete the added sentence.

**F4. The test copies a helper** (`factory/tools/free/next_test.go::TestReplyWithASecretIsRefused`).
The closure `files` is `testpkg.Snapshot`, used by `ceiling_test.go`. Replacement: delete it; `before := testpkg.Snapshot(t, c.s.Work)`; in the condition `!maps.Equal(testpkg.Snapshot(t, c.s.Work), before)`; import `maps`.

**F5. The test claims edge 8 and does not hold it** (`factory/tools/free/save_test.go::TestUnreadableClosingFileEndsTheRequest`).
With the end taken out of `saveOnboard`'s marker branch it stays green (probe 3). Replacement, in the table: `onboardPlan + " ": {"onboard.json": "{}", "../../knowledge.yaml": "not json"}`.

**F6. An inverted assertion passes on an unreadable journal** (`save_test.go::TestSaverNamesWhatItCouldNotDo`, the refused line).
Replacement: `err != nil || !strings.Contains(...)` for `err == nil && !strings.Contains(...)`.

## The edges asked

- A checker's evidence with a password: refused, nothing written; one rewording gets on. Night and comparison: the leading agent rewords, no person is needed.
- One offered word in a file: still taken as the option.
- N2, run twice: no second end. A cut before the end repeats the note, then ends. A cut after the end of a request with no path steps adds "the journal already ended the request"; true, harmless. An `onboard.json` mended between runs still gets its mark.
- `gate_return`: true at every stage, by reading. An answer turn keeps `returned`; story and checker leftovers become debts; only `plan_form` stops.

## The 41 lines

Nothing to cut. The excess over 16 is forced: 9 data lines, about 8 comment lines, 3 realigned fields, changed calls and refusal words. Tests: 67 against 41; F4 takes about 9, about 13 are rewordings; no row to cut.

## Standing questions

Spec fit (Q1), silent points (Q2), seams (Q3): fit. The report skips the F13 question; grep of `free/*_test.go`: no test pins it.
Class (Q4): below. Tests (Q5): F4 to F6; the empty-path end has no row (grep, not probed).
DUPLICATION AND CONSISTENCY (Q6): F3, F4; product code none found: `readReply` has 4 callers, all changed (grep).
CODE QUALITY (Q7): none found: no long function, no dead branch.
CRLF (Q8), ratchets (Q9): not judged; no CI run found for the branch.
VARIETY (Q10), Q11, one road (Q12): fit; invariants named; no `on_unknown` left (grep).
`project differs:`, `free agent:`: present. Harness: any.
`otherwise:` cases tried: F1, F2; a UTF-16 file: refused with the UTF-8 advice; an unreadable `knowledge.yaml` at the mark: ends.
class completeness: words after a secret's name by quote, JSON, address, header, line break, variable, encoding; doors: the four callers, `start`, `collect words`; early returns of `save.go`: a knowledge or rows error is returned, all others end.
replacement texts: F1 to F6 re-read; not re-read: none. Run by `-overlay`: innocent line 2 (named), a password, UTF-16, the examples (taken).

## Trail

Read: the given files, the diff, `next.go`, `save.go`; others in part.
Control, the three tests named above in `./tools/free`: ok, 15.864s.
Probes, `mutate_once.py --root`: 1. `readReply`'s check never fires: `outcome: killed`. 2. `save`, unreadable `save.json`, no end: `outcome: killed`. 3. marker branch, no end: `outcome: survived`; with F5's row, by `-overlay`, it fails.
With the replacements, by `-overlay`, plus `TestRetryWithTheirWords`, `TestCeilingWordsOnACutStep`: ok, 14.237s; F4: ok, 6.230s.
Tree clean after the probes. Whole `./tools/free` not run.
