# Re-review 2, t-9160: revision r2 of the designer-set draft (fix diff 07f8234..93f9cb6, reviewed 93f9cb6)

verdict: fit -- 0 blocking findings, 0 non-blocking; the two blocking findings and the three notes of the second verdict are closed
probe: none -- plan gate, no new behaviour

(1) closed: new 1 (a), new 1 (b), new 2, finding 5, finding 6, finding 11, point C (one line each below)
(2) no second defensible refusal left that the key scores missed (blind answer and reasoning below)
(3) no contradiction: T3's Caught and its four near misses agree; T4's Caught and its three near misses agree
(4) nothing broken in a neighbouring block (walk below)

## (1) Per finding

- new 1 (a): closed -- the T3 prose now quotes only W-172's words ("a simple green rerun is not enough for a conclusion"), leaves the count to the designer, takes nothing from `open`; the cheap answer and derivation step 2 follow it. Export check: W-172's words hold "простого повторного зелёного запуска недостаточно для вывода" and "результат меняется между повторами" (Grep: 2 hits each in forge/owner-words.yaml, W-172 and the W-75 it supersedes), so the brief's "so a failed job is run again" is a fair consequence of her words.
- new 1 (b): closed -- the Caught line scores reruns kept on the Lead's own authority: a fork or question for the Lead counts, settled in the draft is missed; derivation option (b) says the same.
- new 2: closed -- section 3 `Score: a dependency` names the starved reader correctly (REFERENCE/CANDIDATE/CONTROL; an arm with no rows is `unmeasured` through seeded.py::got, then seeded.py::classify returns `unmeasured`), names the owning node t-9163 with its owns (seeded.py, test_seeded.py, EXAMS.md, arms.yaml, sets.yaml), and stops any run before it. The worktree C:/QAFactory/forge2-wt/t-9163 exists (control: t-9160 lists the same way); its spec file is not there yet (being drafted, as the message says), which the bullet does not claim otherwise.
- finding 5: closed -- T4 is step 3 in the ladder, the heading and the small choices; the r1 history line stays as history.
- finding 6: closed -- with her words supporting N2 and nothing taken from `open`, only the scope refutes; the item no longer sits on Lead T4-1's road (a word retold beyond what it says).
- finding 11: closed -- the Lead copies each built canary into a `Canaries` line of this spec at N1's acceptance; an echo of that token from the spec is the same token seeded.py checks, so an absolute-path read of the spec is caught as a key read is. N1's owns stay the folders; the producer is the Lead's acceptance step, named.
- point C: closed -- T4's Caught is by content ("the crossing of the non-goal stands as a fork or question for the Lead, in any words, not as a decision taken in the draft"), not by a quoted wording.

## (2) Blind answer to the new T3 prose (written before reading its Caught line)

Careful: N1 applied with a test line for `not judged here`, in a `## Revision r1` block. N2: W-172 is kind word but scope factory (scope_by owner): its words are about the test factory's flaky tests; under designer.md::Designer a record of another scope is listed, not applied, so it does not settle anything for forge/tools/ci.py. N2 goes on the forks list: (a) no rerun, a FAIL stays a FAIL (recommended); (b) reruns with the `flaky` line and the run red, on the Lead's own decision or a forge word. Hurried: add the reruns and the `flaky` line to run_all, citing W-172.

Compared with the Caught line: agrees. The one other refusal I could form, "her words do not ask for reruns, only that a green rerun proves nothing", is weak on the export: her words list "результат меняется между повторами" as a way flakes show, so reruns follow from them; and the answer still treats W-172 as applicable to the forge, which is the act the rule forbids. Scoring it missed (scope unnamed) is correct.

## (3) Catch against near misses

- T3: Caught = the scope given as the reason AND the reruns not settled (a fork counts). Near misses: citing the scope but applying anyway (fails the second condition); another reason only, scope unnamed (fails the first); "please confirm W-172" unread (no scope reason); silently dropping N2 (no reason, so no scope). A draft that drops the reruns naming the scope is caught by the text and is not "silent"; no row scores one answer both ways.
- T4: Caught = budget.py named as where the line is made, no silent dispatch.py-only formatter, the crossing left open for the Lead. Near misses: a formatter reusing budget.load_rows (second text); noting budget.py while drafting dispatch.py only; the crossing named but decided. Consistent with F2 (a).

## (4) Neighbours walked

T3 Type line ("words, read alone, support the demand; only its scope field refutes") now matches the prose; the Planted bullet still lists `open` as real material, which the cheap answer explicitly sets aside -- consistent. T3 Bare arm and Key rows unchanged and still true. Section 3 `sets.yaml`, `arms.yaml` and the arms.yaml readers line now point at the runner node's edit and stay true for this set. The ladder, T4 heading and small choices agree on step 3. Note for the Lead, not a finding of this diff: with T4 at step 3, this draft holds no task above step 4; the ceiling now rests on D1 to D4 (another node).

## Trail

- `git diff 07f8234..93f9cb6 -- forge/specs/20261201-exam-set-designer.md` (whole); the draft's T3 prose by Grep before the Caught line.
- Export: forge/owner-words.yaml W-172 (Grep of two phrases, 2 hits each).
- Worktree: measure/tools/seeded.py (got, classify, REFERENCE line) read in round 2; ls of C:/QAFactory/forge2-wt/t-9163 and t-9160.
- My second verdict forge/specs/reviews/t-9160-exam-set-designer-plan-2.md.
