# Story flow, part P: the later nodes P4 and P5

After the nodes stand three texts that no thin node needs, moved from the part file as they were: the ruled forks, the cards' new texts, the block of revision r2.

The later nodes of forge/specs/20261224-story-flow-part-P.md, moved here word for word from its revision r2 (t-11004CWD); each node is redrafted before it is built, against the merged code, the seams file and what the thin pass showed. Changed after the move, in P4 alone, by finding F12 of the part's review: P.2 at `reds` judges the whole record, and the column "at the exit of" is the cell `stages` (seams Q6). The redraft also reads seams Q21: a `passed` may stand on a launch that did not finish, by its `quote`.

designer: this file, for the acceptance of the Lead

The three answers of factory/RULES.md (`project differs:`, `free agent:`, harness) and the `otherwise:` table stand in section 5 of the part file and hold for both nodes; a redraft states them again for its node.

### P4 (later): gate predicates. Rows and their ids by S2; code by P, about 85 nonblank lines in `factory/tools/exit_check/proof.go` with its test

Each is `func(in Input) (debts []Gap, unknown string, provisional []Provisional)`, with S2's `Input`, and stands in S2's one map by its name. It judges live rows and owes nothing where there are none to judge. None stands at `report`, whose gate T4 reads no record; so `reds` is the last check and looks at the whole record.

| predicate, name | `stages` | rows it judges | rows it also reads |
|---|---|---|---|
| P.1 `proof_files_hold` | `product`; `tests`, per group; `reds` | `runs` and `evidence` of the stage and group; at `reds`, all of the record | none |
| P.2 `second_timeout_asked` | `product`; `tests`, per group; `reds` | `runs` of the stage and group; at `reds`, all of the record | `questions`; `results` on the same checks |
| P.3 `pass_on_current_build` | `tests`, per group; `reds` | `results` of the group; at `reds`, all of the record | every `runs` and `evidence` row of the record, for the stand's latest build |
| P.4 `reset_after_broken` | `tests`, per group; `reds` | as P.3 | every `runs` row of the record, in its order |

`sources` and `plan` leave neither `runs` nor `evidence`, so no P row stands there. P.3 and P.4 read past the group, since another group or the product look may have changed the stand.

- `P.1` kept files still hold: each `runs` and `evidence` file opens and has its stored sha256. Door: restore the file, or withdraw the row and run again. Protects: the proof a person opens is the proof that was judged.
- `P.2` a second timeout is asked: two runs with `ended` `timed out` that share an id in `checks` (with no `checks` on both: the same `command`), no later `finished` run on those checks, and no question whose `holds` names them (the tool writes `holds`, S2's N10). Door: ask, or a finished narrower run. In comparison and night it is no debt when the results are `not run` with `why`. Protects: no silent third try and no silent gap (A14).
- `P.3` a pass counts on the current build of the stand it names. The current build of a stand is the `build` of the latest run or evidence row there that is not `unknown`. A `passed` on another build, or on an unknown build of a stand whose build another row knows, is a debt; on a stand whose build nobody ever read it stands and is named, as a `provisional` entry (PF-2). A check that names a `variant` needs a run whose `stand` is that name, or whose field `in_place_of` (added by this node: the planned stand, what kept it out and when seen, who allowed the other) begins with it. Door: run again on the current build, or `unknown` with `why`. Protects: a pass on an old build or on another stand is not proof of this one.
- `P.4` a broken launch is followed by a reset: a `passed` whose run is on a stand where the latest earlier run not `finished` has no later `finished` run with `purpose` `reset` before it. A stand beginning `none: ` is skipped. Door: reset and run again, or `unknown`. Protects: no pass from a stand left half-way (A29).

What a predicate cannot read is a debt with a door, never a pass; at the limit of returns it follows spine 4. `unknown` is returned only for a state no executor can change (the seams file, A2), here none known: a kept file that cannot be opened is the executor's to restore.

Also this node's, in the schema and in `attachDigest`: the later fields of `runs` that C8 reads, `failed` (`refs:tests`, the executor's word) and `test_files` (`list` of `<path> <sha256>`, measured by code at the write, refused from a caller), and `in_place_of`.

test: per predicate the debt, its clean twin, and an unreadable input; `P.3` with builds `42`, `43`, `unknown`; `P.2` in all three modes; `P.3` at `reds` with a new build read there after the group's pass: a debt.

### P5 (later): critic lines and craft lines. Data

To the critic after `tests` (a row S1 enters when S2's N8 lands): open the kept output of every run a `passed` rests on; where it contradicts `exit_said` or the result, or shows no test ran, return it as a finding that quotes the line; run one test of your own choice again for a command the agent composed itself. This is the check for an exit the output contradicts: code never compares them.

Craft page `stand`, one line, good for a free request too: "After a launch that was cut or timed out, the stand's state is unknown: bring it back the project's way, or ask, before you trust the next result there." Craft page `test-code`, one line: "After a launch hits a time limit, make one narrower launch; at the second time limit on the same tests stop and ask."

## From section 7: the four forks, ruled in the seams file, section 5

- PF-1. The frame says `runs` and `evidence` take rows only from a tool. Is `factory record add`, extended as in P2, that tool, or should a separate verb exist? (a) extend it, the flag `writer: tool` leaves both sections; (b) a verb of its own, about 60 lines more and a second way to add a row. Recommendation: (a); the draft runs on it.
- PF-2. A pass on a stand whose build nobody could ever read: (a) it stands and the report names it; (b) it never counts. (b) leaves a project with no version route with no proven requirement at all. Recommendation: (a), the old A9's rule. FACTORY.md section 10 says a green counts only on the current build, and (a) reads an unreadable build as "cannot be told", so the owner may want to see it.
- PF-3. A kept output may hold a secret. (a) keep it as it is, as the free request does today, and rely on the page `test-data` (mask what you write) and on the work folder staying out of git; (b) refuse a file in which the secret patterns match, which also refuses honest API logs and changes raw proof; (c) keep it and mark the row, about 10 lines. Recommendation: (a) for the thin pass, and (c) for both roads at once, a free request included, as one later node.
- PF-4. Launch counts: (a) a story also writes `runs.jsonl`, as here, so the dashboard's cards work unchanged; (b) the counts become fields of the `runs` row and the tool writes the line. (b) saves one append per launch and needs number fields in the schema, about 40 lines. Recommendation: (a), then (b) if the thin pass shows the lines are forgotten.

## From section 9: the cards' new texts (C4-4 with seams Q21)

- C4-4, run and evidence rows. The executor runs the project's tests itself and keeps each launch's output as a file. `factory record add` takes the run, the evidence and the results, measures the file and refuses a pass that no finished launch, no capture and no quoted line of a cut launch's output shows. A second time limit on the same checks asks. Nodes P1, P2, P3; later `P.1`, `P.2`, P5. Gone: `run_tests.py`, `evidence.py`, `runner-forms.yaml`, rebind, attempt ids, the run's re-run list.
- A9, the stand and the build. Each run and each capture names its stand and build as read from the product, or says what was tried. The product stage makes the stand check, with secrets as names only. A pass counts on the current build of the stand it names; another stand in its place is said with its reason and who allowed it. Nodes P1, P3; later `P.3`. Gone: `stand.py`, launch builds, `tests_commit` (C's baseline by git covers a changed test).
- A29, one stand, one run. Groups on one stand go one after another; after a broken launch the stand is reset before a result there counts. Node P3 and S1's order of groups; later `P.4`. Gone: claims, leases, locks, the stand's state file, waiting for a stand of another story (two requests on one stand are told to the person by the free request's start text, `part_open_list`).

## Revision r2 (t-10993CWD, by the seams file forge/specs/20261224-story-flow-seams.md v3, section 6, P)

- item 1 (R6, R9, R10) -> four side fields; `attempts`, `question`, `where`; no `writer: tool`; the path's bound, its conversion and the folder rule -> P1, P2, P6
- item 2 -> requests replaced by a pointer; the empty rows in P3's `product` line; `resultGap` is S1's -> P2 point 7, P3, sections 6 and 10
- item 3 (R8) -> stages, names and signature of each predicate -> P4
- item 4 -> build steps per node, forks closed -> section 3, section 7
- two questions on the build order -> section 7, PQ-1 and PQ-2
