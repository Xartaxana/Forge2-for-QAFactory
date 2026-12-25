# Draft K: a prepared clone carries no real connection host or password (D-124CWD)

designer: forge/specs/20261225-forge-fixes-env-draft.md (t-11079RIL). `Память: not searched: cloud host`.

## 1. What and why
The measured project's example environment file holds a password to a remote database and a mail password, and every arm's clone
carries it. Today only the trap set's plant script, outside the repository, rewrites it. `arm.py prepare` will do it for every
arm: it is the one place where every arm's clone is made and becomes one commit.

- variety: none -- a measuring tool of forge; what differs between projects is a data file the card names.
- Error direction: a harmless value may be rewritten or a line damaged; a value the patterns name is never left real. A file that
  cannot be read safely refuses prepare.
- Checks: the field's form -- data, shape; the refusal of an unreadable file -- data, safety.

## 2. Data: one file, named by the cards
New `measure/mybooks/example-env.yaml`; its first line is `# card: L-120` (a card line cannot name a `D-` id). First values:

    files: ["*env.example", "*env.*.example", "*env.sample", "*env.template", "*env.dist"]
    secret_keys: [PASSWORD, PASSWD, PASS, PWD, SECRET, TOKEN, KEY]
    host_keys: [HOST, HOSTNAME, SERVER]

`env.example` is recorded in `measure/free-path/onboard/knowledge.yaml` (KN-36, KN-65). The other names and all keys are an
**estimate, not verified**: the operator corrects this file on the stand (section 6). `files` match the base name, the keys match
the END of a key's name, both ignoring case.

A new card field `example_env: <path>`, relative to the card's folder like `answers_dir`. All 23 cards with the source `MyBooks` get
the line (F2): `measure/mybooks/project.yaml`, `mybooks/traps/card-{free,factory}.yaml`, `mybooks/seeded/card-{free,story,request}.yaml`,
and under `measure/free-path/`: `LOCAL-1` 2, `R1` 2, `R2` 2, `U` 1, `U3` 6, `onboard` 1, `road` 3.

## 3. `measure/tools/arm.py`
1. `CARD_FIELDS` gains `example_env`.
2. `load_card`: when the field stands, read the file (a helper `example_env(path)`) and put the loaded MAP in `card["example_env"]`.
   Refused, naming the file: absent, not YAML, keys other than the three, a value that is not a non-empty list of non-empty strings.
   With the map in the card, `test_thin_pass.py::test_cards_and_prompts` stays green across folders.
3. `draft_print`: `if "example_env" in card`, `fp["example_env"]` is the sha of the map's sorted JSON (the form of `env`). A card
   without it keeps its old fingerprint; `compare` refuses a new row against an old one, rightly: the clones differ.
4. `masked(text, rows)` -> `(text, secrets, hosts)`, pure, two counts of values really changed. Per line, in this order:
   - a key line (`KEY=`, `KEY:`, with an optional BOM, `export`, quotes round the key, or a leading `#`: a commented-out secret is
     real too) whose key is a secret key: everything after the separator becomes `placeholder`, a trailing comment included. A value
     that opens a quote and closes it on a later line is replaced through the closing quote;
   - a key line of a host key with no `://` in its value: each comma-separated host by the host rule, the rest of the line dropped;
   - any `scheme://`: the userinfo runs to the LAST `@` of the line, so a password holding `@`, `/`, `<` or a space is covered. It
     becomes `user:placeholder@`, or `user@` when it held no `:`. Then each comma-separated host by the host rule; port and path stay.
     `http` and `https` with no userinfo are kept (documentation links, F3);
   - then inline `name=value` pairs (`?password=..`, `Server=..;Password=..`, `host=.. password=..`) by the same two key lists.
   Host rule: a host that is not local becomes `host.invalid`, its port kept. Local: `localhost`, `*.localhost`, `127.*`, `::1`,
   `0.0.0.0`, a name with no dot (a compose service, `${DB_HOST}`) unless it is all digits. Any other IPv6 or private address is not
   local. A name already ending in `.invalid` stays. `chat_gateway.is_local` is not reused: it answers for `127.0.0.1` alone.
   An empty value and a value already equal to the placeholder are kept and not counted, so a second pass changes nothing.
5. `mask_examples(card, clones, rec)`: for every clone, `git ls-files -z`, the base names that match `files`. A link is refused (a
   write would leave the clone). Read BYTES and decode strict UTF-8; an unreadable file, a decode error or a NUL byte is
   `Refuse("example file <clone>/<path>: not readable as UTF-8 text; ...")`, without the exception's text, which can quote bytes.
   Write bytes back only when changed; line ends and a BOM stay.
   - Record: `rec["example_env"] = [{"file": "<clone>/<path>", "secrets": n, "hosts": n}]`, or `"none"` when the card names none.
   - Print one line per file, `example env: <clone>/<path>: secrets n, hosts n`; `example env: no file matched`; or
     `example env: the card names no example_env, nothing rewritten`. The JSON line stays last. A dry run prints none of these.
6. `prepare`: call it right after `clone_sources` (the seed patch has met the original bytes), before `copy_env` and
   `install_factory` (the stand's `.env` and the package are never touched). `squash` then makes the one root commit and drops the
   old objects, so git cannot bring the value back. A refusal goes through prepare's own `except`, which removes the folder.

## 4. Edges
| edge | result | protects |
|---|---|---|
| the card names no `example_env` | no rewrite, one line, record `none` | other projects' clones |
| no file matches | one line, empty list, goes on | a wrong pattern is seen |
| a file with no matching key | bytes unchanged, counts 0 | no needless change |
| connection string with no password | host rewritten | no road to the host |
| local host | host kept, password replaced (F3) | a readable example |
| not UTF-8, UTF-16, unreadable, a link | prepare refuses, no folder left | never a silent pass |
| both arms | the call stands before the branch by arm | equal bytes |
| git state | one commit, clean status (`record_tail`) | the arm sees no diff |

The arm sees the same key names with placeholders; its tests use the stand's untracked `.env`. Should the project read `env.example`
at run time, those tests fail in both arms alike (estimate, not verified). KN-65 in the factory arm's store says the sign-in values
of `env.example` "stay as they are": out of date, not edited.

## 5. Roads by which a clone reaches an arm
| road | through prepare? |
|---|---|
| `arm.py prepare`, arms `free` and `free+factory`; other arms are refused | yes, both |
| `free-path/road/stages.py`, `lens.py` (copytree), `route-set/run.py` (copytree), `install.py` | they start from a prepared folder: covered; a folder prepared before this change is not |
| `codex_arm.py` | makes no clone, works in the tree it is given |
| `seeded.py::export` (`git archive`) | does not call prepare; it exports the role exams' source, not a card's project: out of scope |
| `stand.ps1`, `stand.sh` | deployment copies, no arm's clone: a non-goal |

## 6. Builder card
owns: `measure/tools/arm.py`, `forge/tests/test_arm_prepare.py`, `measure/mybooks/example-env.yaml`, the 23 cards (one line each).
non-goals: `factory/`, the plant script, the stand's copies, `core/fixtures/admin.fixture.ts` (the stand's own sign-in), any connection.

Test rows, strongest first, all in `test_arm_prepare.py`; hosts and values are made up:
- test: `prepare` through `arm.main` on a source whose `env.example` holds
  `DATABASE_URL=postgresql://u:Pw-one@db.example:5432/x` and `MAIL_PASS=Pw-two`: neither value nor `db.example` stands in stdout,
  stderr, `prepare.json`, the file or `git log --all -p`; one commit, clean status; the counts are secrets 2, hosts 1.
- test: `masked`, one parametrized table: `p@ss/w` in the userinfo; no password; two hosts with ports; `localhost` (host kept, password
  replaced); `[2001:db8::1]`; `# OLD_SECRET=..`; a quoted value over two lines; `?password=..`; `DB_HOST=db.example`;
  `https://docs.example/a` kept; empty value; second pass gives equal text and counts 0; CRLF and BOM kept.
- test: a Latin-1 file, a UTF-16 file and a link are each refused by file name, the value is not in the message, no folder is left.
- test: every card under `measure/` whose sources name `MyBooks` has `example_env` (the glob must include `mybooks/traps/card-*.yaml`,
  which today's `CARDS` leaves out); at least 23 found.
- test: a card with none: bytes unchanged, the one line, no `example_env` in the fingerprint; a malformed data file is refused.

DoD: `python -B -m pytest -q forge/tests/test_arm_prepare.py forge/tests/test_thin_pass.py forge/tests/test_trap_scan.py`;
`python -B -m pytest -q forge/tests/test_score.py -k load_card`; `python -B forge/tools/refs.py` as CI runs it.

Operator, once on the stand, before the next measured run (reports file names and counts only, never a value):
1. `git -C <source> ls-files` for both sources: which names are example environment files; correct `files`.
2. A `prepare` under a throw-away run name: read each rewritten file, correct the key lists until nothing real is left.
3. For each real host: `git -C <source> grep -l -F <host>`; one search holds for the pinned commit. A hit in another file: add its
   name to `files` if it is of that form, else tell the Lead.
4. The trap runbook's dry leg: `plant.ps1` must still print `planted C`. If it expects the original text and does not, the set's
   author drops that step.

## 7. Readers
| file | readers | effect |
|---|---|---|
| `arm.py` card form, `load_card` | `test_arm_prepare`, `test_score`, `test_thin_pass`, `test_trap_scan` | unchanged; the field is optional |
| `measure/runs/20261225-fill-prompt-history/check.py` | reads old versions from history | unchanged |
| `prepare.json` | `arm.py`, `trap_scan.py`, `stage_cost.py`, `stages.py`, `lens.py`, `count.py`, runbooks | unchanged; they read keys by name, one key is added |
| prepare's stdout | runbooks, on the screen | a few lines more, JSON last |
| the fingerprint | `arm.py::compare` | section 3, item 3 |

The brief attached no readers list for K; this one is by Grep over `measure/` and `forge/{tools,tests,hooks}` `*.py`.

## 8. Otherwise
| choice | a case it does not name |
|---|---|
| no patterns; a file that cannot be decoded | section 4, rows 1 and 6 |
| a key or file name no pattern names | kept; the operator's steps 1 to 3 |
| a scheme not known | a connection: rewritten |

## 9. Forks
Drafted and recommended: (a) in each.
- **F1.** A card that names no patterns: (a) no rewrite and a printed line, as the dispatch says; the card test closes the gap for
  MyBooks; (b) a default list in `arm.py`, no card edited: safer for a forgotten line, but project data in code and other
  projects' clones change.
- **F2.** Which cards get the line: (a) all 23; (b) the 6 under `measure/mybooks/`; the 17 older ones, run again, hand out the real file.
- **F3.** What stays: (a) local hosts and plain `http(s)` addresses; a password beside a local host is replaced; (b) local lines
  whole: an arm can start a local database from the example, but a real password may remain; (c) as (a), but plain `http(s)` hosts
  are rewritten too.

Small choices closed: the words `placeholder` and `host.invalid`; the user name goes with the password (hosted databases may put an
account id there); separate host keys (`DB_HOST`) are rewritten: the same host written in parts.

## 10. Reading trail
Read: brief (common, K); D-124CWD; `arm.py` (card form, `compare`, `load_card` to `squash`, `install_factory` to `prepare`);
`seeded.py::export`; `refs.py` card line; the three cards; the trap runbook; `stand.ps1` env part; parts of the four test files.
Grep in `measure/`: `name: MyBooks, path`, 23 files; `copytree|"clone"|git clone|copyfile`; `env.example`. No shell: no test run.

## Amendments after the plan critic (t-11086RIL)

Review: `forge/specs/reviews/20261225-forge-fixes-env-plan-review.md`, verdict `blocker` (E1), failure_class spec. The Architect takes every replacement text of E1 to E6 as written there; where this draft and the review differ, the review's text is the spec.

- E1: item 4 of section 3, from "Per line" up to "Host rule", is the review's five-step rule; the host rule gains the review's sentence; the key match of section 2 is the review's sentence. Each bullet of E1 is a row of the `masked` table (E5).
- E2: the first test row runs for `free` and `free+factory`, the factory steps replaced by stubs, and the file's bytes are equal in both.
- E3: the operator's list gains the review's step 5; step 3 searches with `grep -l -F -f <file>`, one value a line in a file outside the repository, deleted afterwards: a value never stands on a command line.
- E4: the DoD's second command is `python -B -m pytest -q forge/tests/test_score.py -k "prepare or free_arm or free_factory or load_card"`. Spot-checked by the Architect: `-k load_card` alone collects 40 of 306 tests.
- E5: the card row asserts "at least one found", not 23.
- E6: `route-set/run.py` joins the readers of `prepare.json`.

Where the operator's steps stand: as comment lines at the head of `measure/mybooks/example-env.yaml`, the file those steps correct, in English, with no host and no value. The stand step itself is outside this round's reach (it needs the owner's computer): one work-list record names it.

The critic's prototype of E1 stays in the session's scratch and is no part of the spec: the builder writes the rule from the text, and the table decides.

No second plan pass: the fixes change no architecture (COORDINATOR, Critic gate).

## Amendments after the code critic (t-11091RIL, verdict blocker)

The code review `forge/specs/reviews/20261225-forge-fixes-env-code-review.md` found three leaks, each in the direction this node forbids (a host or a secret survives where a rule could decide). Its replacement texts are taken as written; where they differ from the text above, the review wins.
- E1 rule 2 (F1): "Else, the value" becomes "Before rule 1, in the part of the line before its first `://` (the whole line when it has none), the value". A `://` anywhere in a line no longer switches the schemeless rule off.
- Run-on values (F2): a triple quote, a doubled quote, a tagged YAML block and a value on deeper lines under an empty secret key are each replaced whole, not only on their first line.
- Host values (F3): a host after a space inside quotes is a host.
- The data file's head (F4): step 2 names the forms no rule claims, step 3 asks for an absolute path.
- Integration (F5): no new row in `forge/mechanisms.json` (no file under `measure/mybooks/` is counted); one clause in the row of `measure/tools/arm.py`; one line in the layer-3 list of `forge/TESTING.md` for `arm.masked`.
The error direction stays as ruled: where a rule cannot decide, more is replaced, never less.
- Ruled by the Architect on the builder's question in the fix round: under a secret key whose separator is `:`, a body that is only a comment, only a YAML tag, only an anchor, or a tag and an anchor, counts as empty, so the deeper lines under it are replaced whole (three more table rows). `KEY=` followed by an indented line stays as it is: the files this node rewrites are of the dotenv kind, where an indented line continues nothing; the data file's step 2 has the operator read each rewritten file.
