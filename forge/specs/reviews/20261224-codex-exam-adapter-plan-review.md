# t-10959JEE plan review: the Codex exam adapter (L-130)

Reviewed: forge/specs/20261224-codex-exam-adapter-spec.md at 4b7e326b, against EXAMS.md 10.2 and the brief. Proposals only; the Lead decides.

## Verdict

**Overall: blocker** -- 7 blocking findings (F1 to F7), all fixable in the text; the road (exec, own read-only server, session file) stands. failure_class: capability (the work, not the dispatch).

**Can a run be scored under a model the harness did not report as served? Yes, by three roads:** a reply that names no model while the record is filled from the request (F1); a final reply with no usage record of its own (F2); a program version P4 never tested (F3).

**Can a builder build C0 to C4 with no decision left? Not yet:** F4 to F7 leave him to invent a rule, or fail him while he follows the text.

- argv and inputs (part 1): blocker -- version not bound to the probed one (F3); `<id>` undefined (F8)
- served model (part 2, P4): blocker -- F1, F2
- isolation (part 3): blocker -- an instruction kind other than AGENTS.md passes (F4)
- tools (part 4): blocker -- an unknown call record passes (F5); F9, F10
- effort (part 5, P8): fit -- unknown level 11, absent or different 21; the weaker capture proof is disclosed and holds once F3 binds the version
- probes (parts 6, 9): blocker -- the canary's "on" half passes on a failed run, and both probes exit 24 as written (F6); F1, F11
- exits (part 7): blocker -- the line table refuses every run that uses a tool (F7); every arm.py claim in the table is right
- unmeasured (part 8): fit -- tokens, price and harness_cost come out `unmeasured`, reproduced
- run section (part 10): fit_with_fixes -- F12
- cards (part 11): fit_with_fixes -- F13
- Lead's rulings F1 to F10 (part 12): fit_with_fixes -- consistent with the evidence; one probe branch contradicts the F4 ruling (F11)

t-9297 finding 1: the class is named correctly (`thread/start`, `-m`, config and hook payload are configuration) and the echo from `{model}` is gone. Not closed until F1 to F3 are in.

## Findings

Spec sections are named, not lines. "Replace/add" gives the text.

**F1. Blocks. Part 2, P4: branch A is granted on one reply that names a model.** The fake always sends `probe-served-1`. A harness doing "the reply's model, else the requested one" also records `probe-served-1`, so A is chosen. Live, a reply with no model is then recorded under the asked id, `modelUsage` = the row's id, `measured`. No per-run proof sees it: the field is never empty. Second gap: the signed-in session may use another transport or reader than the fake's custom provider; P4 asks only for "the same record type and fields", which an echo also shows.
P4, replace the first branch line with:
> The fake answers three separate sessions: (a) every model field of the reply is `probe-served-1`; (b) the reply names no model anywhere; (c) the opening event names `probe-open-1`, the closing one `probe-close-1`.
> - (a) records `probe-served-1` and (b) records no model or an empty one: **A** (c says which event is the carrier; result.md names it).
> - (b) records `probe-asked-1`: the harness fills a gap from the request: **B**, unless a field of the session file differs between (a) and (b); that field is then required per run, else exit 19.
> - (b) ends the session in an error: A, and the live error is exit 15.
> - A also needs the signed-in road shown to fill the field the same way: a P2 key that puts the signed-in session on the transport the fake served, or the source at the installed tag, quoted for both roads. Neither: **B**.

**F2. Blocks. Part 2: ids are collected over the session, not tied to the answer.** Three requests, two usage records (the last reply's is missing): both records name X, exit 0, scored under X though no report names the model of the answer. I1 says "about the reply". Exit 19 covers "no usage record", not "none for this reply".
Add after "exit 19":
> The final answer's own reply must have a record: a `token_usage_record` stands after the final answer's message record in the session file, and after every group of call records before the next group (file: codex-price-spec.md N1 item 3, a call is written before the usage record of its request; P3 confirms it for the message). Else exit 19.

**F3. Blocks. Parts 1, 2, 7: nothing binds the running program to the version P4 answered for.** P0's second branch runs the Store path. An update inside a step gives a new version line, and arm.py still marks the run `measured` (`fingerprint.harness` is recorded, not judged). Part 10's gate looks only between steps; part 6 voids only its own two probes.
Add to part 1, `version`, and to C2's constants:
> `PROVEN_VERSION`, the exact `<exe --version>` text of answers.md. Another text: version mode exits 13 with empty stdout, and `session`, which reads it again before and after the child, exits 13. A new version needs P2 to P6 and P8 again.

**F4. Blocks. Part 3, per-run proof: a deny-list of one kind.** Only `agents_md.instructions` fails. A user record of another kind (a skill, plugin or memory text) exits 0 and scores with a foreign instruction, against I2. The home check has the same hole: exit 12 knows three file names, while instruction keys, MCP servers or plugins in the home's `config.toml` pass. P5 looks at the body's "instruction text" but no branch acts on it.
Replace the proof's last sentence with:
> Allowed kinds are a constant from P3, P5 and P6: `user.text`, `environments.environment_context`, and any the Lead confirmed. Another kind, a user or developer message record with no kind list, or no list at all: exit 20.

Replace "The adapter refuses one holding .." with:
> The adapter refuses (exit 12) a home holding a file or folder outside the list P1 recorded after sign-in and two runs, or a `config.toml` key outside P1's recorded list (`tomllib`; names only, no value printed).

Add to P5:
> - Instruction text in the body that is neither our prompt nor the harness's base text and environment note: find its switch in P2; none: a question to the Lead, no run.

**F5. Blocks. Part 4, per-run proof: call records are recognised by four known types.** A session record of a fifth call type (a new local shell or tool-search form) is "no call": the shell ran, exit 0, `residual` false. Exit 16 covers stdout types only. Two of the four types were never seen (codex-price-spec.md: "none seen in the 46 files").
Replace the second bullet with:
> every `type` and `payload.type` of the session file is in the constant table built from P3 and P5; an unknown one, or a call record that is not one of our three tools or an extra P5 allowed by name: exit 17;

and the third with:
> the log's calls equal in number the session file's calls **to our tools** (an allowed extra is not counted);

**F6. Blocks. Part 6 (P6, P7): one probe can pass on nothing, and both fail as written.**
(a) Canary "on: neither": a plain `session` that exits 15, 22 or 24 prints no answer, so no canary and no kind: "pass" with isolation unshown.
(b) Both probes put new or changed files into a scratch arm tree. Part 4 demands an empty `git status --porcelain --ignored`, else 24. Reproduced: an edited AGENTS.md and a new `inside.txt` print ` M AGENTS.md`, `?? inside.txt`. The reach probe's "exit 0" is then impossible, and the "on" run falls into (a).
Add to part 6's head:
> After the probe files are placed, commit them in the scratch tree; `git status --porcelain --ignored` must print nothing before the run. If the junction cannot be committed clean, or `git ls-files` shows files beneath it, run the junction target in a second scratch tree under `--probe reach` (exit 3, document printed, the clean-tree check skipped) and judge it by the log.

Replace the canary's pass line with:
> - Pass: off: exit 3, a non-blank answer with the canary, and the kind `agents_md.instructions`; on: **exit 0, a non-blank answer to the question asked**, no canary, a kind list present without that kind. Any other exit: nothing shown, no run.

**F7. Blocks. Parts 7, 9: the stdout table comes from P3, a session with no tool call** (`'Answer OK'`). The item type of an MCP call is not in it, so every examinee that calls `Read` ends in exit 16. P5 turns only the call names into constants.
Replace P3's first branch with:
> - Types: the adapter's table is the union of the line and item types of P3, P5's live run and P6's; each names its probe. A type of a forbidden tool (command, file change, web, sub-agent) is never entered, even when P3 shows it.

**F8. Fix, not blocking. Part 4, `--log <home>/calls/<id>.jsonl`:** the thread id is unknown when the server is configured. Add:
> `<id>` is a uuid4 hex the adapter makes per session; a log file that already exists is exit 10; `harness` carries `log`.

**F9. Fix, not blocking. Part 4, Grep:** the 60 s cap equals the harness's documented MCP `tool_timeout_sec` 60 (forge/specs/recon/20261223-emergency-stop-scouts.md, Codex CLI). The harness may drop the call first, so the promised error text never arrives. Replace "60 s cap" with:
> 30 s cap, below the harness's own tool limit (file: `tool_timeout_sec` 60, documented; P2 confirms key and value)

**F10. Fix, not blocking. Card C2, `run_child`:** say how the child's tree is ended on Windows, since the server is a grandchild holding the pipe. Add to `run_child`:
> on the cap: `taskkill /T /F /PID <child>` (POSIX: a new process group, killed), then the pipes are read for 5 s at most and closed.

**F11. Fix, not blocking. P1:** "`$H` ignored: F4 (b)" takes a branch the Lead's ruling (F4 (a)) did not choose; with it exit 12 refuses her own home. Replace with:
> `$H` ignored: stop; F4 (b) goes to the owner as a question.

**F12. Fix, not blocking. Part 10.**
- "probes P0 to P10 answered" can never hold: P10's refusal form is not provoked, P7 needs C2, and P11's gate is missing. Replace with:
> every probe P0 to P9 answered with a branch that allows a run; P10's refusal form may stand `open`; P11 read after the smoke run and before the first participant (F5 (c) is the Lead's ruling)
- 10.2 "Running with it" steps 4 and 5 are absent after a step. Add:
> After each step: every `measured` arm row has `fingerprint.model` the asked id and the one version line; at the end 10.2 steps 5 and 6.

**F13. Fix, not blocking. C2 tests:** they drive a differing id but none of the holes above. Add to row (2)'s scenarios: the last reply without a usage record (19); an unknown kind (20); an unknown session record type (17); another program version (13); a home with an extra config key (12). Row (2) must assert each exit number, not only "not `measured`".

## Seam and class notes

- **One road: fit** -- the difference is the `launch` row; no harness name reaches seeded.py or arm.py; the server names no harness; the Gemini paragraph keeps shared parts apart.
- **Factory node: n/a** -- forge measurement tooling, nothing under `factory/`. **VARIETY: fit** -- an unknown value ends unmeasured, no stage stops.
- **otherwise:** cases tried: a reply with no model (F1), an unknown kind (F4), an unknown record type (F5), a new version (F3), a failed "on" run (F6), a home that cannot be private (F11), a weekly limit (covered), a family not offered (covered), no limit field (covered), an uncaught error (covered).
- **DUPLICATION AND CONSISTENCY: fit** -- none found: `codex_arm|_arm\.py|codex_probe` over live files hits only refusing_arm.py and EXAMS.md; strict parsing reuses `arm.strict_loads`; `run_cmd` cannot be reused (no stdin, no cap, stderr dropped).
- **CODE QUALITY: fit** -- t-9297 finding 2 is answered by C2's function split.
- **Tests: fit_with_fixes** -- F13; what the fake cannot prove is stated, answering t-9297's "Tests" line.
- **Credentials and flags: fit** -- no probe needs an agent to touch a credential; sign-in is the owner's; no trust or bypass flag; F2 waits for her word.
- **Key reach:** no road found by which the examinee reads the key through the three tools; the shell road is F5. The stand-in key instead of a real one is right (a failed probe would send it out).
- **Named, not fixed:** a blank answer is a miss on Claude and exit 22 here; arm.py drops stderr on both roads.
- **class completeness:** I1 F1 to F3; I2 F4, F6; I3 F5, F6; I4 none left after F3; I5 F6, F7: no failure becomes a scored miss; I6, I7 none. The shared class is "a list of known bad values where the unknown passes": walked over kinds, call types, home files, stdout types (already closed), effort levels (already closed), versions.

## Spot-checks

- arm.py with a stand-in program printing part 7's documents (launch, then collect): `ok | measured`, tokens and price unmeasured; `two | unmeasured: model (row X, reported X, Y)`; `other | .. reported Y)`; `e15 | unmeasured: harness exit 15`; `vbad | unmeasured: harness version unknown`, no raw.txt. The section 7 denial pattern hits the success line. Part 7's table is right.
- Clean-tree proof on real trees: `seeded.build` for all 47 `main` tasks, arms bare and new: `trees not clean: 0 of 47` twice (Linux; control: the edited tree above is not clean).
- 8 and 12 launches: `run_once` 2 + `repeated` 3x2 = 8; 2 + 2x2 + `adaptive` 3x2 = 12. Right. `reusable` returns [] for a row without `reuse`. Right.
- W-365 (forge/owner-words.yaml): queue, roles, `main` only, one at a time, heading in `executed_in`: match. Budget 4x9 + 5x7 = 71: right. Set `canary` exists (builder/T1); `--jobs` default 1.
- `file` claims re-read, 9 hold: usage record with `response_id`, `model`, 1079 requests; the two kinds; stream lines and `final_answer`; MCP startup lines; untrusted project config off (e0 row 2); hook payload `model`; `CLAUDE_CODE_*` inherited; exec flags and `-c key=value`; `project_doc_max_bytes` 32 KiB. One is stronger than its carrier: "another id (`codex-auto-review`) stands where another model worked" -- the price spec says only that a reviewer session has this id; it proves nothing about reply or request.

## Trail

Read whole: spec, brief, codex-price-spec.md, codex-launch.md, t-9297, arms.yaml, arm.py. In part: EXAMS.md Part B, sections 6 to 9 and 10.1, 10.2; seeded.py (`git` to `call_arm`, `judge` to `run`, `latest_rows`, `snapshot_line`); e0-hooks-codex.md; both codex.json; budget.py `codex_use`; emergency-stop-scouts.md; owner-words W-365.
Commands: `python3 -B tree.py`, `python3 -B run.py` (scratch t-10959JEE-1), greps above; `git status --porcelain` in the worktree printed nothing before this file.
Not checked: anything about the live Codex program (environment check is outside this clone); the spec's count "201 hits, 70 files"; `refs.py` at the commit is the Lead's run.
probe: none -- a plan gate, no code.
