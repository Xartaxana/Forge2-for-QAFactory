# Factory defects, part B, nodes B5, B6, B7, B9, B10 -- code review (t-11614CWD)

At `642b6eb66`. "The name": the AWS secret key variable; V: an invented 40-character value.

verdict: fit_with_fixes, 0 blocking

B5: fit -- both doors say it; safety.md and knowledge.md are true
B6: fit -- no copy mixes: the install removes the receipt before the swap (`install/swap.go::lockedInstall`)
B7: fit_with_fixes -- F4
B9: fit_with_fixes -- F1
B10, plan and code: fit_with_fixes -- F2, F3

## Findings (all: fix this round, none blocks the merge)

**F1, B9, `secret-patterns.yaml::aws-secret-value`.** Edge 2 fails for a V that begins with `/`: `Store.pairs` takes it for a path. After the name and a line end such a V stands in the record and the pack. Any V also stays after `<name> is` + line end, in the row under a table's head, and on one line behind another long run (`old V1, new V2`; `from commit <hash>: V`). Replacement: `(?i)` -> `(?is)`; `[^\\r\\n]{0,40}?` -> `.{0,40}?`; the group -> `(?P<secret>[A-Za-z0-9/+]{40,}(?:[^\\r\\n]{0,40}?[A-Za-z0-9/+]{40,})*)`. Tests: the `TestRedactTextPairs` row takes a V with `/` first; `AWS value 40 away` gets a second V.

**F2, B10, `free.go::start`.** The 9 lines: the behaviour is needed (without them line 4 is named, not 2), the lines are surplus. They read the file twice; the check after them refuses the factory's own text: with a project pattern that matches it, `start --onboard` with no file says "In that file ... line 1". Edge 19: it passes. Replacement: both checks leave `start`; `readRequestFile(s, path)`, called twice in `onboard.go`, does as `readReply` does:

```go
	if err != nil {
		return "", err
	}
	return text, refuseSecret(s, "request", text)
```

`free.go` is then +7 -6 against the base, not +11 -2. Nothing else to cut.

**F3, B10, `next.go::refuseSecret`.** "test that `<name>` unset gives an error" is refused; "drop the sign after the name" changes nothing, so it returns. The same for a web address with a reference as its password. Replacement, after `the wrong password was rejected`: "; where the name or a web address is refused with no such sign, put plain words in place of it too, such as `the AWS secret key variable`." A request with those words starts.

**F4, B7, `START.md`, step 2.** Where git already holds the files, an ignore rule does nothing: git still showed the file as changed. Replacement from "unless": "unless a `.gitignore` of the project's own stands there; then, and under any other version control system, add that folder to the project's ignore rules now, or leave it out of every commit: what the factory records there is for its developers only. No ignore rule works on files git already holds: leave those out of every commit until the person lets `qa-collect` take them out."

## Edges

- Honest text: a hash, a path or a base64 picture near the name is masked in collect; nothing is newly refused, by the commit hook either.
- Masked: blank, arrows, JSON (escaped too), percent, table bar, quoted next line. Padded past 40: stays (edge 4).
- Time, 1 MiB on one line: 0.46 s with and without the row; full of names 0.63, was 0.54.
- `--onboard`: empty and too big are refused first, then not UTF-8, with its line.
- A refusal near 1 MiB, secret last: 7.4 s.

## Standing questions

- tests: fit -- no duplicate row
- duplication: F2; else none found (`.Check(`, `ReadText(`); code quality: fit
- one road: fit -- request and reply share one refusal
- project differs, free agent, harness: fit
- VARIETY, otherwise: tried a project's own pattern (F2), a split value (F1), files git holds (F4)
- class completeness: the other secret doors (`knowledge`, collect, `free ask`, host_adapter, journal, record) take single values or mask; every place on `knowledge.yaml` aside is true

replacement texts: F1 to F4 re-read. F1 to F3 ran green in a scratch copy: 27 forms, the two changed rows (red before), 18 tests of `free`.

## Trail

- probe: control `TestReplyWithASecretIsRefused` green; `mutate_once.py`, 2 mutants of `free.go::start` (onboard branch off; request unchecked): both `outcome: killed`; tree clean.
- Not run: `./tools/free` whole, CI (no run for the branch), staticcheck (builder: 0 findings).
