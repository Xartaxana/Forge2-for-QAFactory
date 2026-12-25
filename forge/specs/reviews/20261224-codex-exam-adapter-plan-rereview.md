# t-10962JEE re-review: the Codex exam adapter spec, r1 (L-130)

Reviewed: `git diff 2c4c139b..b7fc03a4` (one file, forge/specs/20261224-codex-exam-adapter-spec.md) against the verdict of t-10959JEE. Untouched parts were read only where a changed name reaches them. Proposals only; the Lead decides.

## Verdict

**Overall: blocker** -- all thirteen replacement texts are in, but 3 blocking points are left (N1 to N3), each closed by a text swap below. failure_class: capability. N1 and N3 come from the first verdict's own replacement texts, not from the Lead's transfer of them.

**The three roads to a score under a model not reported as served:**
- a reply that names no model (F1): closed by the fake's session (b); **open** on P4's "The fake is refused" branch (N2)
- a reply with no usage record (F2): closed for the final reply; **open** for the request of the last call group (N3)
- an unprobed program version (F3): closed

## The thirteen findings

- F1: fixed: part 9 P4, sessions (a) to (c) and the signed-in condition; its sibling branch is N2
- F2: fixed as prescribed: part 2, "Session file"; the prescribed text itself leaves N3
- F3: fixed: part 1 `version`, C2 constants, C2 test scenario 13; part 7's row is behind (N4)
- F4: fixed as prescribed: part 3 measure 1 and Proof, P5's last branch, rows 12 and 20; the prescribed home rule contradicts parts 4 and 11 (N1)
- F5: fixed: part 4 proof bullets 2 and 3, row 17
- F6: fixed: part 6 head and canary pass line; what a probe mode skips is not said (N6)
- F7: fixed: P3's first branch; row 16 still says "P3's table" (N4)
- F8: fixed: part 4 `--log`; row 10 and the sample document are behind (N4)
- F9: fixed: part 4 `Grep`; P2's look list lacks the key (N5)
- F10: fixed: C2 `run_child`
- F11: fixed: P1's first branch; F4 (b) in part 12 stays as a fork only, consistent with the ruling
- F12: fixed: part 10 "Before the queue" and "After each step"; EXAMS.md 10.2 steps 5 and 6 are the merge and the snapshot line, so the pointer is right
- F13: fixed: C2 test (2), five scenarios, each exit number asserted; the way a scenario is chosen breaks on N1

## Additions beyond the verdict

- P4's second branch line (session (a) records `probe-asked-1`: B; both ids: the served one, (b) read on that field): holds; it agrees with part 2's branches B and D
- Row 17 reworded (unknown session record type): holds, matches part 4
- Row 20 reworded (kinds): holds, matches part 3
- Row 12 reworded: matches part 3, and shares N1
- `codex-auto-review` sentence softened: holds, now no stronger than the price spec; row "two served ids (a reroute, a reviewer model)" does not contradict it
- C2 constants (`PROVEN_VERSION`, allowed kinds, home files and config keys): hold; the home list needs N1's form
- Revision note r1: accurate; append the N changes to it

## Findings

**N1. Blocks. Part 3 measure 1 (exit 12) against part 4 `--log` and C2's fake.** The home may hold only what P1 listed after sign-in and two runs. The adapter itself writes `<home>/calls/<id>.jsonl`, and P1 runs before the adapter exists: the first session passes and creates `calls/`, the second and every later one ends in exit 12. A new session file name or date folder is outside a list of literal names too. The fake's "scenario file in the home" is also outside it: exit 12 is checked third, so every later scenario of C2 test (2) gives 12 in place of its own number.
In part 3 replace "a home holding a file or folder outside the list P1 recorded after sign-in and two runs, or a `config.toml` key outside P1's recorded list (`tomllib`; names only, no value printed)" with:
> a home holding an entry outside the constant list built from P1 (after sign-in and two runs), P3 and P5's live run: paths relative to `<home>`, their changing parts (date folders, times, thread ids, uuids) written as patterns, plus the adapter's own `calls/<uuid4 hex>.jsonl`; AGENTS.md, AGENTS.override.md and hooks.json are never entered; or a `config.toml` key, by its full dotted name, outside P1's recorded list (`tomllib`; names only, no value printed)

In row 12 replace "outside P1's recorded lists" with "outside the recorded lists (part 3)".
In C2 replace "a scenario file in the home picks one deviation" with:
> a third `--exe` word names the scenario, one deviation each (nothing is added to the home, except by the exit 12 scenario)

Add to C2 test (2): "two sessions in a row in one home: both exit 0".

**N2. Blocks. Part 9 P4, "The fake is refused" branch: F1's road is still open here.** It asks only whether `model` "is assigned from the response object". Source that takes the response's model, else the turn's, is assigned from the response object, so A is chosen, and a reply naming no model is recorded under the asked id and scored. Also, the signed-in condition accepts "a P2 key" for the transport but never says every run passes that key; without it the exam runs on the transport P4 did not test.
Replace "is `model` of `token_usage_record` assigned from the response object (A, file and tag quoted) or the turn's settings (B)? No source: B." with:
> is `model` of `token_usage_record` assigned from the response object alone, with no fallback to the request, the config or the turn's settings when the response names none (A, the assignment and every caller that fills it quoted with file and tag, for the signed-in road), or not (B)? No source, or a fallback: B.

In the "A also needs" line, after "on the transport the fake served" add:
> (then a `SWITCHES` entry, passed in every run, and P4's own command carries it)

**N3. Blocks. Part 2, "Session file": the last call group is not covered.** Three requests: 1 calls (record), 2 calls (no record), 3 the answer (record). "After the final answer's message record": yes. "After every group of call records before the next group": group 1 yes; group 2 has no next group. Exit 0, scored under X, though no report names the model of request 2. The bounds of a group are not defined either.
Replace "and after every group of call records before the next group (file: codex-price-spec.md N1 item 3, a call is written before the usage record of its request; P3 confirms it for the message). Else exit 19." with:
> and after every group of call records, before the next group or the final answer's message record, whichever comes first (a group: the call records of one request; file: codex-price-spec.md N1 item 3, a call is written before the usage record of its request; P3 confirms it for the message, P5's live run for calls and shows how a group's bounds are read from the file; bounds not readable: a question to the Lead). Else exit 19.

Replace P5's live prompt "read inside.txt" with "read inside.txt, then read it again from line 1", so that the file holds two groups. Add to C2 test (2)'s scenarios: "the last call group without a usage record (19)".

**N4. Fix, not blocking. Part 7 is behind the changed parts.** C2 builds from this table.
- Row 10: add "; the call log exists already".
- Row 13, "Codex cannot start (absent, blocked by the machine)": add "; a version other than `PROVEN_VERSION`, before or after the child".
- Row "either version unreadable (version mode)": replace with "either version unreadable, or not `PROVEN_VERSION` (version mode)".
- Row 16: replace "not in P3's table" with "not in the adapter's table (P3, P5, P6)".
- Row 19: replace with "no usage record; one without model, response id or the field P4 requires; the final answer or a call group without its own record".
- Sample document: add `"log":".."` to `harness`.

**N5. Fix, not blocking. Probes do not look for what the new rules need.** Without these the builder must repeat a live probe.
- P2 "Look for": add "`tool_timeout_sec` of an MCP server and its default; a key that chooses the transport of a signed-in session".
- P3 "Look": add "the role and kind list of every message record, developer ones included (one without a list is a question to the Lead: exit 20 would end every run); the order of message and usage records".
- P5 "Look": add "every line and item type of stdout; every `type` and `payload.type` of the session file; new entries under `$H`".
- P3's first branch, "and P6's": replace with "and P6's (its fake part; P6 live runs after C2, and a new type there goes to the Lead)".

**N6. Fix, not blocking. Part 6, `--probe`: which proof a probe mode skips.** The "off" half must print an answer, but the session it reads holds `agents_md.instructions`, exit 20's own case; C2's Behaviour names parts 1 to 5 and 7, not 6. Replace "`--probe` prints its document and always exits 3" with:
> `--probe isolation-off` skips the check of exit 20 only, `--probe reach` that of the clean tree (24) only; every other check stands and its error document shows nothing. `--probe` prints its document and always exits 3

In C2 replace "Behaviour: parts 1 to 5 and 7." with "Behaviour: parts 1 to 5, 7, and part 6's `--probe` modes."

## Class walk (a list of known bad values where the unknown passes), changed passages only

- Versions, kinds, stdout types, session record types, config keys: the unknown fails. Closed.
- Home entries: the unknown fails, and so do the known good ones (N1).
- P4 branches: the unknown answer stops the build (part 9 "otherwise"); a fallback in the source passes as A (N2).
- Usage records: the last call group passes (N3).
- otherwise: cases tried: a source with a fallback (N2); a missing record in the last call group (N3); a second session in the same home (N1); a developer record with no kind list (exit 20, safe; N5 finds it early); a program update during the child (13, closed); (b) recording a third id, neither asked nor served (part 9 "otherwise": a question).
- One road: fit -- the diff adds no harness name outside the adapter, its data row and its probes. VARIETY: fit -- an unknown ends unmeasured.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N4. CODE QUALITY: n/a, prose.
- Tests: fit_with_fixes -- the additions in N1 and N3.
- class completeness: I1 N2, N3; I2 N1, N6; I3 none left; I5 N1, N4.

## Trail

Read: the dispatch; the verdict whole; the diff, both sides; the spec around each change and every hit of the greps; codex-price-spec.md (kinds, N1 item 3); EXAMS.md 10.2 "Running with it"; emergency-stop-scouts.md, the `tool_timeout_sec` line; arm.py `run_cmd`, `harness_version`.
Names grepped in the spec: `PROVEN_VERSION` (1, C2, r1 note); `--probe` (6, C2); exits 10, 12, 13, 16, 17, 19, 20; "table"; `calls/`; "scenario"; "60 s|30 s" (no old 60 s cap left); "auto-review|reviewer"; "P0 to P" (the old "P0 to P10" is gone).
At b7fc03a4: `python3 -B forge/tools/refs.py check` prints `refs: green`; a grep for non-ASCII bytes in the spec finds none; `git status --porcelain` printed nothing before this file.
Not checked: anything about the live Codex program (environment check is outside this clone).
probe: none -- a plan gate, no code.
