# Code re-review 3: N2 fix round 3 (t-10471LOQ on t-10466LOQ, diff 1836926c..748e5f3d)

Against: `forge/specs/reviews/20261219-t-10466LOQ-n2-code-rereview2.md` (R1). Case: `re-review: tier`. Scope: the fix diff only (6 files, +105/-26). Tree `/home/user/wt/t-10466LOQ` at 748e5f3d; `git status --porcelain` printed nothing before the run.

## Verdict lines

- verdict: blocker -- 1 blocking finding (F1); failure_class capability.
- R1 (one statement of "her answer can set <name>"): fixed for validate, not at its whole root. `keys.go::answerSets` is the row + permits + validate predicate. KeyInfo, settable and SetAnswer call it. `ask --key work_root` is refused and is not listed. The rows are red without the fix: the old KeyInfo returned `<nil>` for work_root, and the old settable listed it. SetAnswer still runs one name-dependent refusal outside the predicate: the key half of `valid(s, "--key", a.Key, ...)`. So answerSets says yes to a name that every value then fails (F1).
- Stand-in value: sound on the value axis. With byPerson=true, `permits` reads no value; the only value test is the place check, which byPerson skips. `validate` on a person set reads the value only in validateValue's `e.Value == ""`. `"<option>"` is never empty. A real v is in Options, and CheckOptions refuses `""`, so a real v is never empty either: an empty v fails with CheckOptions anyway, before and after. That rules out a false no. A false yes comes only from the name (F1), never from the value.
- SetAnswer unchanged: yes, for every input, text and order. When loadRules fails, rs is a nil map, lookup returns the zero row, and `can` is errNotAnswerKey with no panic; the first case returns err as before. `"%s %w"` with errNotAnswerKey prints the old `%s is not a key or value her answer can set` byte for byte. Otherwise `can` is exactly `ev.validate()`. validate is pure, and ev is not touched between the new call site and the old one, so the Join keeps the same operands in the same order.
- Splits: pure. saidWrite keeps the body of saidQuestion: the same `err` flows into the `waiting`/switch tail, `body` is not read after the split, and `q` is `qs[n-1]`. nameForm in fieldList prints the same text: `ReplaceAll(Join(...))`.
- Lines false for some state: F1 (the re-ask line). Also a seam note on an old work_root question, which is not reachable through a door.
- Siblings: runSet differs (a session writer: byPerson=false, keyRefusal checks work_root first, and the value's place matters). checkSet (keys.go) differs too (a session row, byPerson=false). personProblem differs: it reads a recorded row whose validate has already run in validateHistory, so permits(..., true) plus that pass equals answerSets on value and validate. It does not run the store's Check on the key, but that is not needed for a row already in the store. fieldList now shares nameForm.
- class completeness: the surface is the key name given at `ask --key`, as SetAnswer then judges it. I walked empty (keyedFields returns early on `""`), nesting (an extra dot fails permits/matchesField), control characters (matchesField refuses them in a wildcard; a literal field must match exactly), magnitude (bounded by writeQuestion's maxRecord), encoding (non-UTF-8: F1), secret-shaped (F1), the scope (ScopeForm is checked at ask, and knownScope is KeyInfo's Problem) and the options (optionsOf runs s.Check and CheckOptions at ask). Only the name's store check escapes the predicate.
- Tests (Q5): fit except F1's missing row. TestKeyInfoStates has one world and one table plus the unreadable-store junction row. Its rows that overlap ask_test.go::TestKeyOutcomeLines (`stand`, unknown key) are not duplicates: they sit at the package function's door, which go-crap counts per package. probe: none -- no mutation runner with `--root` exists in forge 2 (tool: none yet). From reading: dropping validate from answerSets makes the work_root rows of both tests red; dropping `== nil` in settable makes the no_such_key row red (work_root listed). SetAnswer's errNotAnswerKey case has no text row, and that is fine: its only production caller, answerKey, does not print SetAnswer's error.
- DUPLICATION AND CONSISTENCY: settable's second statement is gone, and so is the `*` form copy. F1 is the remaining second statement: valid's key half in SetAnswer. Otherwise none found: I grepped `permits(` (5 sites, each walked above), `answer can set` and `ReplaceAll(.*\*` over tools.
- CODE QUALITY: none found. answerSets has 6 lines, settable 15 and saidWrite 14; nesting is at most 3; no dead branch. The `else if err != nil` in KeyInfo is reached only by work_root, because the person set event's other validate refusals need a key `""`, which lookup turns into errNotAnswerKey first.
- VARIETY: fit. An unknown key or work_root is a refusal that names the key list, never a silent default.
- One road: fit. SetAnswer stays the one writer, and the predicate is one function (F1 asks to finish it).
- Factory node: fit. The round changes no form; the node's `project differs:`/`free agent:` answers stand in the spec's N2.
- Hygiene: CR=0 in all 6 files. Cyrillic is 0 in the diff and 0 in the commit message (control `тест` -> 1, LC_ALL=C.UTF-8). The commit names the RULES sections it walks.

## Findings

F1 (blocking) -- `knowledge/keys.go::answerSets` with `knowledge/knowledge.go::SetAnswer`, read by `free/ask.go::keyOutcome`. SetAnswer runs `valid(s, "--key", a.Key, "--value", v)`. Its key half (`s.Check(key)`: UTF-8 without NUL, and not caught by the secret filter) depends only on the name, and answerSets does not run it. KeyInfo therefore accepts a name her answer can never set. This is the same class as R1: a refusal of SetAnswer that KeyInfo's gate does not hold. Witness T1 (scratch copy, see Trail), with the store's Redact masking `sk-live`:

- `closed_points.sk-live`: KeyInfo gives `{Person:false ...} err=<nil>`; SetAnswer gives `err=secret detected: mask the value before recording it`.
- `closed_points.\xff`: KeyInfo gives `err=<nil>`; SetAnswer gives `err=save the bytes as a file and give its path: knowledge add --link <path>`.
- Control `closed_points.web`: KeyInfo `<nil>`, SetAnswer `KN-1`.

Through the doors: `ask --key closed_points.sk-live --options '["a","b"]'` is recorded, and the unmasked name goes into questions/<n>.json, because ask runs no store check on the key. She says `a`. answerKey prints "her answer could not set ...". KeyInfo then has no Source and no Problem, so keyOutcome prints "Her words did not set closed_points.sk-live (it stays as it was); to set it, ask again with the options [a | b] written out for her, or leave it." That is a re-ask door that cannot work, the line R1 was about (RULES: Refusals and doors).

Fix: put the key half of valid into the one predicate. answerSets takes the store, for example `answerSets(s local.Store, ev event)`, and runs row+permits -> errNotAnswerKey, then `valid(s, "--key", ev.Key)`, then `ev.validate()`. SetAnswer keeps `valid(s, "--value", v)` for the value. KeyInfo then refuses at ask with that reason followed by "; the keys are: ...", like work_root, and the unchecked name never reaches the question file. Keep SetAnswer's texts. Its Join order changes only when the key and the value both fail; answerKey never prints that text, but say so in the report. Row to add: in TestKeyInfoStates, a store with Redact set and a name that the redactor masks is refused, with the secret reason. Blocks the merge.

## Seam and class notes

- A question file with key `work_root` that was asked before this round now reads "Whether her answer set work_root is not known (work_root cannot be set: ...)". Strictly, "not known" is too weak, but the reason in parentheses says it can never be set. No door produces such a file: ask refuses it now, and origin/main has no `--key` (see Spot-checks). No finding.
- The work_root refusal at ask, "free: --key work_root cannot be set: the store lives in it; only .light-factory is supported; the keys are: ...", is true, and it names a move. The Lead's deviation stands.
- answerSet and answerSets differ by one letter; their comments tell them apart. Not a defect.

## Spot-checks

- permits ignores the value when byPerson=true: keys.go::permits, whose first `if` is `!byPerson && (...)`, is the only value read.
- validate's value read on a person set: knowledge.go::validate -> validateValue `e.Value == ""` only. The work_root and secret_patterns branches read only Key and By.
- SetAnswer's only production caller is ask.go::answerKey, which drops the error text. `grep -rn "SetAnswer(" --include=*.go tools` shows tests plus that caller.
- origin/main has no `ask --key`: `git grep -c 'a\["key"\]' origin/main -- factory/tools/free/` printed nothing. Positive control at 748e5f3d: `ask.go:1`.
- No test pins the errNotAnswerKey text: `grep -rn "answer can set" --include=*_test.go tools` printed nothing. Control over `*.go`: 3 hits, keys.go.

## Trail

- Read: the fix diff and the commit message of 748e5f3d. In ask.go: keyedFields, optionsOf, writeQuestion, saidQuestion, saidWrite, answerKey, keyOutcome. In keys.go: lookup, matchesField, permits, personProblem, answerSets, answerSet, nameForm, settable, KeyInfo. In knowledge.go: errWorkRoot, validate, validateValue, valid, keyRefusal, CheckOptions, SetAnswer. Also cli.go runSet and fieldList, local/store.go Check, data/knowledge-keys.yaml (stand, closed_points), the head of data/secret-patterns.yaml, factory/RULES.md and the prior verdict.
- T1: a scratch copy from `git archive 748e5f3d factory` at `/tmp/claude-0/s/381213511738/scratchpad/t-10471LOQ-1/factory`, test `tools/knowledge/zz_scratch_test.go` (TestZZNameGap). Its output is quoted in F1, and its tail reads:
  ```
  --- PASS: TestZZNameGap (0.00s)
  ok  	factory/tools/knowledge	0.005s
  ```
- Run, tree 748e5f3d: `cd /home/user/wt/t-10466LOQ/factory && go test -count=1 ./tools/free/ ./tools/knowledge/`:
  ```
  ok  	factory/tools/free	41.038s
  ok  	factory/tools/knowledge	0.227s
  ```
