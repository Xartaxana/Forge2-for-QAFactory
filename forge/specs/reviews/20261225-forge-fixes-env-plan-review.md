# Plan review: draft K, example environment files in prepared clones (t-11086RIL)

Verdict: **blocker**, failure_class `spec`: one blocking finding (E1). Pasting E1 to E6 closes it; no new design is needed.

## Verdict lines
- 1 what and why: fit -- `prepare` is the one place every card's clone is made.
- 2 data and cards: fit_with_fixes -- E1 (last sentence); all 23 cards counted, none clones only the second source.
- 3.1-3.3 card form, fingerprint: fit -- optional field, old rows keep their print.
- 3.4 `masked`: blocker -- E1: 17 of 46 made-up inputs keep a password or a host.
- 3.5 `mask_examples`, output and record: fit -- names and counts only; dropping the exception's text is right (Python's decode error quotes a byte).
- 3.6 place: fit -- after the seed, before both arm branches and `squash`; probed: 1 commit, clean status, old value not in `log --all -p`, nothing unreachable.
- 4 edges: fit_with_fixes -- E2: nothing proves "both arms get equal bytes".
- 5 roads: fit_with_fixes -- E3: folders prepared earlier have no owner.
- 6 builder card, tests, operator: fit_with_fixes -- E2, E4, E5.
- 7 readers: fit_with_fixes -- E6: `route-set/run.py` missing; no reader breaks.
- 8 otherwise: fit_with_fixes -- tried no patterns, no match, unknown scheme (fit); schemeless address, unknown value form (E1).
- 9 forks: fit -- rulings F1, F2, F3 stand. F1's gap (a new card without the line) is held by the card test for `MyBooks` only.
- one road (Q12): fit -- names and keys are project data in one file, read through an optional card field with a stated default. 23 one-line pointers are right: every card already repeats its sources and pins; a lookup by project name in `arm.py` would be a case in code.
- factory node: n/a, `measure/` is forge's. VARIETY (Q10): fit -- only an unreadable matched file refuses, as the brief orders.
- duplication (Q6): fit -- none found: grep `placeholder|\.invalid|urlsplit|is_local` in `measure/tools`; `chat_gateway.is_local` is rightly not reused.
- tests (Q5): fit_with_fixes -- E2, E5.
- class completeness: axes walked: value form, quoting, multi-line, separator, comment, key suffix, host form, encoding, line ends, clone roads, readers of `prepare.json`. Outside, by ruling: plain `http(s)` hosts. `DB_USER` stays real while the userinfo name goes: allowed by the brief.

## Findings
**E1 (blocks; section 3 item 4, and section 2).** Read literally, the rule leaves a value whose key the pattern names. Concrete inputs, all made up:
- `DB_SERVER=tcp:db.real.example,1433`: `tcp` is taken as a dotless host and the real host as its "port";
- `C="Server=db;Password='Pw-1;Pw-2'"`, `Password=Pw-1&Pw-2`: no end of an inline value is stated;
- `Host = x; Password = y`, `{"password": "x"}`, `- MAIL_PASS: x`, `# default password: x`: inline pairs take only `name=value`;
- a backtick value, an unquoted PEM block, a YAML `|` block, a trailing `\`, an escaped `\"`: later lines stay;
- `DB_PASSWORD_DEV`, `MAIL_PASSWORD2`: the END rule misses them;
- `bob:Pw-1@tcp(db.real.example:3306)/x`, `jdbc:oracle:thin:bob/Pw-1@//..`: no `scheme://userinfo`.

Replacement for item 4, from "Per line" up to "Host rule":

> A line ends at LF alone; its CR, its LF and a BOM are kept. Per line, in this order:
> 1. The line holds `://`: for each `scheme://` the userinfo runs to the LAST `@` of the line and becomes `user:placeholder@`, or `user@` when it held no `:`. The hosts that follow end at `/ ? # ; &`, a quote or a space; each comma-separated one goes by the host rule. `http` and `https` with no userinfo are kept.
> 2. Else, the value after the line's first `=` or `:` holds an `@` with a `:` or `/` before it in one unspaced run: all up to the last `@` becomes `user:placeholder@`, and the host after it, past an optional `//` or `word(`, goes by the host rule.
> 3. The first secret key ANYWHERE in the line, followed by an optional quote, optional spaces and `=` or `:`: everything after that to the line's end becomes `placeholder`, comment and later pairs included. One closing quote is kept when its opening quote stands before the key.
> 4. Every host key before that place, with the same separators: its value up to a space, quote, `;` or `&` goes by the host rule, unless it holds `://`.
> 5. A secret value that runs on is dropped with its later lines: an opened `"`, `'` or backtick with no unescaped closing one (through the line that closes it, or the file's end), `-----BEGIN` with no `-----END` (through `-----END`), a YAML `|` or `>` (all deeper-indented lines), a trailing `\`.
>
> This also covers `export`, `set`, `- `, a leading `#`, JSON and prose. Losing the rest of a line is the permitted error.

Add to the host rule:

> An item is `host` or `host:port`, the port digits or a `$NAME`/`${NAME}`; any other form (`tcp:a.example`) becomes `host.invalid` whole. `127.*` means four numbers.

In section 2 replace "the keys match the END of a key's name, both ignoring case" by:

> a secret key ends with a listed word, or has it before `_`, `-`, `.` or a digit (`DB_PASSWORD_DEV`); a host key ends with a listed word or that word and digits, so `SERVER_PORT` stays; all ignoring case.

**E2 (fix in the round; section 6, first row).** Add:

> The row runs for `free` and `free+factory` (`check_factory` and `install_factory` replaced by stubs), and the file's bytes are equal in both.

**E3 (fix in the round; section 6, operator).** Add:

> 5. A folder prepared before this change is never the base of a new `stages.py`, `lens.py` or `route-set/run.py` run: when its `prepare.json` has no `example_env`, prepare it anew.

In step 3, a password can also stand in a second file, and a value on a command line reaches the process list and the shell history. Replace "For each real host: `git -C <source> grep -l -F <host>`" by:

> For each real host and password: `git -C <source> grep -l -F -f <file>`, one value a line in a file outside the repository, deleted afterwards

**E4 (fix in the round; section 6, DoD).** `-k load_card` selects 40 tests, and none of them runs `prepare` through `main`. Replace by:

> `python -B -m pytest -q forge/tests/test_score.py -k "prepare or free_arm or free_factory or load_card"` (82 passed in 16 s on b5327136)

**E5 (fix in the round; section 6, rows 2 and 4).** Add to the `masked` table one row per E1 bullet. In the card row replace "at least 23 found" by "at least one found": a measured constant is not pinned.

**E6 (not blocking; section 7).** Add `route-set/run.py` to the readers of `prepare.json`.

Volume (estimate): code about 100 lines with E1, plus 28 card and data lines; tests about 95; the branch adds 0 of each now. It fits. If over, cut first the malformed-data-file half of row 5, then the link case of row 3.

replacement texts: E1 to E6 re-read; E1 was also run as code on the 46 inputs, one or more of each kind its lines reach: 0 values left, a second pass changes nothing, CRLF and BOM kept, eight harmless lines (`SERVER_PORT=3000`, local addresses, a `MAIL_FROM` address) byte-equal.

## Seam and class notes
- `install_factory` now meets a work clone with a changed tracked file. Its tool reads no git status: grep `porcelain|"status"|.Dirty` in `factory/tools/install`: 0 hits; control `func`: 51.
- `plant.ps1` stands outside this repository: whether it accepts the rewritten text is not checked here; operator step 4 asks it.

## Spot-checks
- Clone and commit: `arm.py::clone_sources` clones and folds the seed; `prepare` calls `squash` on each clone. Reproduced.
- 23 cards name `MyBooks`, the same 23 the second source. Reproduced.
- Roads without `prepare`: grep `copytree|clone|archive|copyfile` in `measure/`: section 5's list is complete; `codex_arm.py` makes no clone.
- The stand's `.env` is written by `stand.ps1` from its own values and the admin fixture (the draft's non-goal), never from an example file.
- prepare's stdout: no test parses it whole except the dry run, which prints none of the new lines.
- `# card: L-120` is what the cards already carry; `refs.py check`: green.

## Trail
Read: the draft; brief K and the common part; rulings line K; D-124CWD; `arm.py` (card form, `load_card`, `git` to `arm_env`, `install_factory` to `prepare`, `compare_cli`); `test_arm_prepare.py`, `test_thin_pass.py`, `test_score.py` in parts; the trap runbook in parts; `lens.py`, `route-set/run.py`; `knowledge.yaml` KN-36, KN-64, KN-65; `forge/TESTING.md` item 5.
Run: `proto.py` (the draft's rule), `proto2.py` (E1), and a clone plus `squash` probe, all in `/tmp/claude-0/s/850366463201/scratchpad/t-11086RIL-1/`; the pytest line of E4.
The literal reading is mine where the draft is silent (where an inline value ends, quotes round a host).
probe: none -- a plan gate, no code yet.
