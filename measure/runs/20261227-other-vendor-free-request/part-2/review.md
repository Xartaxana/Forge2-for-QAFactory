**Verdict:** `blocker` — 5 blocking findings in the free-request gates at `dcb4e5b526bb`. `failure_class: capability`.

Q1 — Fit to spec: T1 can reject a valid checker group, and T4 can pass a test row that omits its not-run results.  
Q2 — Direction of error: an unreadable evidence file can pass, and a malformed output entry can be treated as a declared path.  
Q3 — Seams: the CLI opens the project store and delegates to `free.Run`. The shared exit path dispatches by predicate. Preserve that seam in the fixes.  
Q4 — Class completeness: walked the sibling file checks, checker-group membership, test-result categories, list readers, and gate replay. The affected siblings are named below.  
Q5 — Tests: the direct table cites the plan and testing-page contracts. The cited assertions cover missing files, duplicate pages across groups, empty not-run lists, and replay with fixed inputs. They would miss the specific cases below. Killing power, branch test budget, and duplicate rows remain unverified.  
Q6 — Duplication and consistency: predicate dispatch and the checker-file reader are shared. Gate recovery derives a problem’s category again from mutable input instead of reading the category established by the gate.  
Q7 — Code quality: the global `seen` list in `checkerProblems` loses the group identity its diagnostic claims. The default in `wordProblems` treats every other result as a not-run result.  
Q8 — Hygiene: CRLF preservation is unverified in the text export.  
Q9 — Ratchets: row changes are unverified without a baseline.  
Q10 — Architecture: the gate producer and replay reader disagree on what the gate row establishes. The row preserves rendered text and replay needs typed outcomes.  
Q11 — Role judgment: the fixes concern readable files, group membership, record shape, and replay. The tester still judges what evidence proves and what a project’s own result word means.  
Q12 — One road: keep launched and agent-led requests on the shared exit checks. Apply the evidence and replay fixes there.  
Factory node — The gate dispatch and page ties consume capability data. The review did not run a fixture for an unlisted harness or a free-agent comparison.  
VARIETY — An unfamiliar test result can remain visible under its own name. It cannot establish that the row accounts for a not-run test.  
otherwise: an unfamiliar route gets a T1 form problem, an unfamiliar nonempty target weight is accepted alongside a `main` target, an unfamiliar result can satisfy the wrong count, and an unavailable knowledge index can change a recorded gate outcome.  
class completeness: file readability across T2 and T4, duplicates within and across T1 groups, test-result count reconciliation, malformed output elements, and replay of form problems, debts, and dropped IDs.

### Findings

1. **Blocking — `factory/tools/free/run.go::overGate` reclassifies a recorded knowledge leftover as a plan failure.** Take a valid plan that still names `KN-999` after the one return, with a nonempty live knowledge index that lacks the ID. Interrupt after the `gate` row is written and before `knowledge_dropped`. If the index is empty or unreadable at takeover, the same recorded sentence now becomes a form problem and the request enters `dead_end`. An uninterrupted exit writes the dropped-ID row and proceeds. The free-stages amendment, NG and N4a, requires the latter outcome, and `forge/FACTORY.md` reserves this dead end for plan form. Persist the ordered problem categories and payloads in the gate row and replay that snapshot, with an explicit compatibility path for older rows. **Traced** through `gate → overGate → problems → exitProblems → droppedKnowledge → split → left → planLeft`.

2. **Blocking — `factory/tools/free/gates.go::isFile` accepts evidence the stage cannot open.** Use an in-project `out/proof.txt` whose metadata the stage can stat but whose contents it has no permission to read. A T2 `done` row citing it passes `evidenceFault`. T4 uses the same helper for both an answer file and a defect file. `factory/RULES.md`, “The gate boundary,” requires code to establish that evidence opens. The smallest shared fix is to require a regular file that can be opened through the project-confined reader and keep the existing repair instructions for evidence and defect paths. **Traced** through `gateWork → evidenceProblems → evidenceFault → isFile` and `gateSave → isFile / defectProblems`. The permission state is a proposed fixture.

3. **Blocking — `factory/tools/free/gates.go::wordProblems` lets an unrelated result satisfy `not_run`.** Give T4 a test row with `"not_run":1` and `"list":[{"result":"unknown"}]`, with the rest of the save record valid. The row has one list item and zero passed or failed items, so the equality used to detect missing not-run entries is false and the gate reports no problem. The testing-page follow-up, item 20, calls for a return when the count is positive and the list has no `not run` entry. Recognize the trimmed, case-insensitive form explicitly. Preserve unfamiliar result words for display. One recognized entry can still cover a group skipped for the same reason. **Traced** through `runner.exitProblems → gateSave → shownProblems / countProblems → wordProblems`.

4. **Blocking — `factory/tools/free/gates.go::checkerProblems` reports one checker as two.** For an otherwise valid grouped plan, give its only checker `["forms","forms"]`, with `forms` in the craft index. The second occurrence produces “page 'forms' is given to two checkers” and can end planning after the return. The free-stages plan A2 check 14 is about assignment to two groups. Track the first checker number for each page and report a conflict only when another checker owns it. **Traced** through `readPlan → checkPlan → checkerProblems`. The existing cross-group test should still fail for its intended reason.

5. **Blocking — `factory/tools/free/gates.go::readPlan` converts an invalid `outputs` item into a usable pathname.** With `"outputs":[5]`, `strs` emits `5 (not a string)` and `readPlan` discards the type error. A changed regular file with that literal project-relative name can therefore enter `made` and skip the keep-or-undo question. The free-fixes spec N2 §§3.1–3.3 gives an undeclared or malformed output the question path. Retain the actual string entries and exclude non-string entries from matching. Keep diagnostic placeholders out of path data. **Traced** through `readPlan → strs → exitChanges → madeHere`. The filename collision is inferred from the literal conversion and match call.

### Seam and class notes

Readable but torn stage records reach `readObject` and get a form problem. A missing stage-owned file on the led road can trigger `handCut` before the gate spends its return. After a recorded T2–T4 gate, replay uses the recorded problem text and skips debts already written. The T1 case in finding 1 differs because replay rebuilds the categories from the current store. The existing replay tests vary which rows were written before the cut and also exercise unreadable problem fields. They keep the knowledge inputs fixed.

### Spot-checks

The attached `go vet` output records `exit 0`. The attached Windows `go test` run timed out at Go’s ten-minute limit. `input/go-test.txt` reports green Go jobs, including staticcheck, for CI run `52023414203` at the reviewed commit. Those results are from the attachment. No command was rerun in this read-only session.

`probe: none -- Read, Glob, and Grep were available. The mutation runner and control execution require a command tool.`  
`replacement texts: none`

### Trail

- Read whole: `factory/tools/free/gates.go`, `factory/tools/free/gates_test.go`, `input/go-vet.txt`, and `input/go-test.txt`.
- Read in part: `factory/tools/free/{run,next,changes,save,state}.go`, the replay cases in `run_test.go` and `next_test.go`, and the output classification case in `changes_test.go`. Read the command registration and dispatch in `factory/cmd/factory/main.go` and the store wrapper in `project.go`.
- Consulted the gate, continuity, and variety passages in `factory/RULES.md` and `forge/FACTORY.md`, the free-stages plan A2, nodes NG and N4a, the amendment, both named December 19 drafts, and the free-fixes spec N2. Read the testing-page follow-up items 15, 19, and 20 beyond the manifest because `TestWordProblems` cites that contract.
