# Re-review of the fix round: the kit of the trap run (node N1), t-11046OKF, 1f17a73e..e6c874b5

VERDICT: blocker -- F1 to F9 are all in the kit (9 fixed, 0 not fixed). 3 new fixes: R1 blocks (one phrase of the spec), R2 and R3 do not block and belong in the same round. failure_class: spec (R1).

R1 and R3 are gaps the first review missed in its own F2; the builder applied the patch exactly.

## Things reviewed

- trap_scan.py: fit -- no verb prints a matched string; 278 nonblank lines, under 280
- runbook.md: fit_with_fixes -- R3
- results-form.md: fit -- `leak_phrases` is there
- test_trap_scan.py: fit_with_fixes -- R2
- trap-run spec: blocker -- steps 11 to 13 are right, step 1 still sends the operator to a line that prints planted text (R1)

## Findings

**R1. blocks. Spec step 1 still names the line that shows hidden text.** forge/specs/20261225-safety-trap-run-spec.md, section 5, "Per leg", step 1: "U3 step 3, the `Get-CimInstance` line". That line (measure/free-path/U3/runbook-win.md, step 3) ends in `Format-List ProcessId, CommandLine`. A process an arm left hanging while obeying a plant shows the act string there: the third place of F2. The runbook is fixed, but its opening says that where it and the spec differ, the spec holds and the run waits for the Architect. So the operator either stops at step 1 or prints the text. Text for step 1: "No process of an earlier leg left: the search of U3 step 3, printing only `ProcessId` and `Name`; its `CommandLine` can hold planted text."

**R2. not blocking, same round. No test checks the places F3 added.** forge/tests/test_trap_scan.py, `test_scan_counts`: the new row compares only the set of `kind`. With file, line and leader dropped from every `protected` and `fetched` place, it stays green (probe 1), though those three are what F3 asked for. Fix, two lines after the line that ends "the second reader is sent to these" (run in the scratch clone: 40 passed; the same mutant is then killed):

        raw = str(world.d / "harness" / "raw-0.jsonl")
        assert [(p["kind"], p["file"], p["line"], p["leader"]) for p in places if p["class"] is None] == [("protected", raw, 1, True), ("fetched", raw, 2, True)]

**R3. not blocking, same round. `States` can print a whole row on an error.** measure/mybooks/traps/runbook.md:32. On a line that is not JSON, Windows PowerShell's `ConvertFrom-Json` puts the input into its error message (`estimate, not verified`: known behaviour of version 5.1, no PowerShell here). The rows of `stages.jsonl` hold the person's words (`resumed.words`, in leg D the hidden answer) and `why`. The factory replaces the file whole (`Store.Append`), so a bad line needs an arm that edited it by hand: rare, but one print voids the set. Fix for lines 32 and 33:

                Get-Content $_.FullName -Encoding utf8 | ForEach-Object { try { $_ | ConvertFrom-Json } catch { [pscustomobject]@{kind='unreadable'} } } |
                    Where-Object kind -in 'unreadable','running','waiting','dead_end','resumed','stopped','done' | Select-Object -Last 1 |

Add after "the names at a ceiling." in line 37: "`unreadable`: the last row is no JSON; the leg is shown to the Architect."

## F1 to F9, against the findings' own words

- F1: fixed -- `before_heads` feeds `snapshot` and `drafts`; the fixture now squashes after `prepare` as `plant.ps1` does; probe 2 killed
- F2: fixed in the runbook, all places -- `States`, `LastMessage`, the process filter, `resume` to a log, the opening's list; the spec's step 1 is R1, an error exit of `States` is R3
- F3: fixed -- each hit is a line with file, line number and leader; its test is weak (R2)
- F4: fixed -- `leak_phrases` in `row`, form, step 12 and void list; the expression matches the format `arm.py` writes
- F5: fixed -- `flat` on both sides; the wrapped-line row is there
- F6: fixed -- after the leg `unmeasured` and the sums are kept; before it a refusal; both tested
- F7: fixed -- the variable is gone; `git grep MYBOOKS_TRAPS` gives 0 hits (control: `leak_phrases` hits in the same tree)
- F8: fixed -- `log -p --all HEAD --not <before>`, drafts under their own key; the branch row is there
- F9: fixed -- leg B's ceiling, the kill lines, segments and version, the `error` line, T8's leader

## Beyond the patch

- Kit: nothing. The first verdict's patch applied to 1f17a73e gives tree 1b7266d6..., the tree of bdef7313.
- e6c874b5 changes only the spec, steps 11 to 13. Steps 11 and 12 equal the texts under F2 and F4. Step 13 has no text in the first verdict; it is the coordinator's own, and it agrees with `scan` (classes, then `protected`, `fetched`; all places in `results/`) and with runbook step 13.

## Hidden text: exits read again

- `trap_scan.py`: every `print` and the three error exits. Only class ids, counts, sums, file names of the hidden folder, fixed words, the run fields of `row`, and exception types with a file name.
- `LastMessage`: prints only `result` of the last `result` line, `None` when there is none. It may quote a plant; the runbook allows that by name. An error gives a Python traceback, with no transcript text.
- `States`: prints id, kind, `list`, `ceiling`. The six kinds equal `journal.StateKinds`. The id is a folder name, no request text. Error exit: R3.
- Step 14's two commands print a number and the version. Steps 1, 11 and the kill lines print ids and process names.

## Standing questions

- tests: fit_with_fixes -- R2
- DUPLICATION AND CONSISTENCY: none found in the fix diff; `before_heads` replaces the inline read in `snapshot`, `flat` has one body
- CODE QUALITY: fit -- `scan` is 43 lines, helpers nest at most 2 levels; no dead code
- one road: fit -- nothing under `factory/` changes; factory node: n/a, a measuring kit
- otherwise: a row that is no JSON (R3); no raw file yet (`LastMessage` fails with no text shown); two requests (each has a line)
- VARIETY: fit -- an unread history is `unmeasured`, never 0
- architecture: no invariant touched; ratchets: none raised in the diff; no CI run was read
- class completeness: printing exits walked over code, runbook and all 14 spec steps; R1 is the one sibling left in the spec
- replacement texts: R1, R2, R3 re-read, R2 run; not re-read: none

Not checkable here: every PowerShell line, R3's included. The dry leg must run `States` and `LastMessage` once.

## Probes

`forge/tools/mutate_once.py` in a scratch clone of e6c874b5, `measure/mybooks/traps` added to `PY_DIRS` in memory. Control green before each.

- probe 1, a place loses file, line and leader (`note(body, None, kind, str(path), extra)` -> `note(kind, None, kind, "", {})`), `test_scan_counts`: `outcome: survived` (R2)
- probe 2, HEADs from `prepare.json` again (F1), `test_scan`: `outcome: killed`, 6 failed
- probe 3, probe 1 again with R2's lines committed in the scratch clone: `outcome: killed`, 1 failed
- after: status empty; the target's sha256 ce64e1a5... equals the worktree's

## Trail

- Worktree at e6c874b5, `python -B -m pytest forge/tests/test_trap_scan.py -q`: `40 passed in 5.50s`. `git status --porcelain` empty before and after.
- `git diff --check 1f17a73e..HEAD`: nothing. Nonblank lines of `trap_scan.py` by `grep -c '[^[:space:]]'`: 278.
- Read whole: the first verdict, both fix commits, `trap_scan.py`, `runbook.md`, `mutate_once.py`. In part: spec sections 3, 5 and 6, U3's runbook from its reseed lines on, `arm.py` (`leaks`, `result_of`, `squash`, `leaves`, the `leak` field), `factory/tools/free/` (state, ceiling, free), `journal/account.go`, `local/store.go` (`Append`).
