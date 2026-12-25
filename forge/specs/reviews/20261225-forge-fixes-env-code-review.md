commit c2cd0799 (t-11091RIL, class K): blocker -- F1: a password and a host both survive on an ordinary line whose comment holds a link; F2: later lines of a secret survive
failure_class: spec (F1 is E1's word "Else", built as written)

F1 to F4 close it; F5 is integration. No new design.

## Verdict lines
Dispatch questions:
1. leak direction: blocker -- F1, F2. The three named limits: value on indented lines under an empty `password:` = fix now (F2); unlisted keys (`Data Source=`) = a line in the head (F4); the garbage line a second pass changes = nothing (4 of 60,000 random lines, no value left in any).
2. printing: fit -- refusals, prints and `prepare.json` hold file names, counts and the map's sha; exception text is dropped; test values are made up.
3. equality of arms: fit -- one call over every clone before the branch by arm; recorded, `"none"` included; an older folder has no `example_env` key.
4. refusals: fit -- absent, malformed, null, non-text, link, Latin-1, UTF-16, NUL, unreadable: all refused by name, folder removed, nothing half written.
5. the builder's five choices: all fit.
   - rest of the line to `placeholder` where a host rewrite would eat a key: fit, losing a line is the permitted error.
   - run-on checked for every secret key: fit.
   - rule 4 skips a local `name:port`: fit; `HOST:10.0.0.1` and `HOST:db.example` are still rewritten.
   - a quote counts as open only at line start or after space or `=:[{(,`: fit, an apostrophe in prose opens nothing.
   - links by index mode 120000: fit, it holds where a checkout writes a link as a plain file.
6. integration: `mechanisms.json` new row not needed, one clause instead; `TESTING.md` line needed (F5).
7. data file's head: fit_with_fixes -- F4. `# card: L-120` is right: the trap set's files carry it, and a card line cannot name D-124CWD.
8. size and quality: fit -- 262 lines against about 100 estimated; E1's five rules account for it. ruff C901 at limit 20: clean.

Standing questions:
- Q1 spec: blocker -- F1, F2.
- Q2 silent points: fit -- the five choices.
- Q3 seams: fit -- additive; 23 cards get one line each.
- Q4, class completeness: blocker -- axes walked: scheme or none, quoting, doubled quote, multi-line, YAML and JSON, comment, separator, host form, encoding, links, two sources, seed. Open ones are F1 to F3; the rest goes to F4.
- Q5 tests: fit_with_fixes -- three mutants killed; the table lacks the F1 to F3 rows. 127 test lines against 262 code lines. No row to cut.
- Q6 duplication and consistency: none found: grep `mask|redact` in `measure/`, `forge/`, `factory/`; `stages.py` masks mail addresses in prose, the Go redactor serves the package.
- Q7 code quality: fit -- none found: longest new function 20 lines, no dead branch.
- Q8 hygiene: fit -- no CR in the base file or the diff.
- Q9 ratchets: fit -- no ratchet row touched. The branch is not on origin, so no CI run exists to read.
- Q10 architecture, VARIETY: fit -- only an unreadable matched file refuses. The commit names no AR-n; I found none touched.
- Q11 role judgment: fit -- code judges data form only.
- Q12 one road: fit -- project names stand in one data file behind an optional card field.
- factory node: n/a -- `measure/` is forge's tool.
- otherwise: fit_with_fixes -- tried: no field, no match, unknown scheme, unreadable file (all have a door); a key no list names has none until F4.
- exclusions that stay: plain `http(s)` hosts (ruling F3 of the draft).

## Findings
**F1 (blocks). `arm.py:1359` and `mask_schemeless` (1273).** Any `://` in the line switches rule 2 off.
`DB=u:Pw@db.example/x # see https://docs.example/a` comes out unchanged, counts 0 and 0.
`D=bob:Pw@tcp(db.example:3306)/x # pg://b.example` keeps `Pw` and `db.example`.

Spec, E1 rule 2: replace "Else, the value" by "Before rule 1, in the part of the line before its first `://` (the whole line when it has none), the value".

In `mask_line`, replace the `(mask_urls if ...)` line by:

    line, secrets, hosts = mask_schemeless(line, words)
    line, s, h = mask_urls(line, words)
    secrets, hosts = secrets + s, hosts + h

`mask_schemeless`, whole:

    def mask_schemeless(line, words):
        """`user:password@host` with no scheme, in the value after the line's first `=` or `:`; from the first `://` on is mask_urls' part."""
        head, mark, rest = line.partition("://")
        value = re.search(r"[=:][\s\"'`]*", head)
        if not value or not re.search(r"[:/]\S*@", head[value.end():]):
            return line, 0, 0
        head, start, secrets = cut_userinfo(head, value.end(), head.rfind("@"), words)
        if start is None:
            return head, secrets, 0
        found = AFTER_USERINFO.match(head, start)
        if eats_key(head, start, found.end(1), words):
            return head[:start] + PLACEHOLDER, secrets + 1, 0
        new, hosts = host_list(found.group(1))
        return head[:found.start(1)] + new + head[found.end(1):] + mark + rest, secrets, hosts

**F2 (blocks). `run_on` (1337) and `masked` (1368).** The first line is replaced and later lines of the value stay: a triple quote (`PASSWORD="""Pw` / `Pw2` / `"""`), a doubled quote (`password: 'it''s` / `  Pw'`), a tagged YAML block (`password: !!str |`), an empty `password:` with its value on deeper lines.

In `run_on`, the `closed =` line and the YAML `if` with its `return` become:

    closed = re.compile(r"(?<![\\%s])(?:%s{3}|%s(?!%s))" % ((quote,) * 4))  # a doubled quote does not close; three do

    if re.fullmatch(r"(?:[!&]\S*\s+)*[|>][-+\d]*(\s+#.*)?", body) or (not body and sep.group().endswith(":")):
        deeper = next((j for j in range(i + 1, len(lines)) if lines[j].strip() and indent(lines[j]) <= indent(line)), len(lines)) - i - 1
        return deeper if body or "".join(lines[i + 1:i + 1 + deeper]).strip() else 0

In `masked`, after `new, s, h = mask_line(line, rows)`:

    if skip and not s and PLACEHOLDER not in new:  # an empty `password:` whose value stood on the deeper lines below
        new, s = new + " " + PLACEHOLDER, 1

**F3 (blocks, one token). `HOST_VALUE` (855).** `DB_HOST=" db.example"` keeps the host. Replace by:

    HOST_VALUE = re.compile(r"\s*\\?[\"'`]?\s*([^\s\"'`;&]*)")

Rows for the `test_masked` table, F1 to F3:

    ("D=u:Pw@db.example/x # https://docs.example/a", "D=user:placeholder@host.invalid/x # https://docs.example/a", 1, 1),
    ("D=u:Pw@a.example,pg://b.example", "D=user:placeholder@host.invalid,pg://host.invalid", 1, 2),
    ('PASSWORD="""Pw\nPw2\n"""\nA=1', "PASSWORD=placeholder\nA=1", 1, 0),
    ("password: 'it''s\n  Pw'\nA: 1", "password: placeholder\nA: 1", 1, 0),
    ("password: !!str |\n  Pw\nA: 1", "password: placeholder\nA: 1", 1, 0),
    ("password:\n  Pw\nA: 1", "password: placeholder\nA: 1", 1, 0),
    ("PASSWORD:\n\nA: 1", None, 0, 0),
    ('DB_HOST=" db.example"', 'DB_HOST=" host.invalid"', 0, 1),

**F4 (fix in the round). `measure/mybooks/example-env.yaml`, step 2.** Forms no rule claims stay real, and the operator is not told which. Replace step 2 by:

    # 2. A `prepare` under a throw-away run name: read each rewritten file, correct the key lists until nothing real is left;
    #    commit file-name patterns and key words only. The rules do not see: a key no list names (`Data Source=`: add SOURCE to
    #    `host_keys`; an address with no scheme in `DATABASE_URL=`: add URL); a value with no `=` or `:` between it and its key
    #    (`--password x`); an address on a line with no key; a host after a space or on the line below its key; an old host
    #    in a comment. What no key word can reach: tell the Lead, and make no measured run before the answer.

In step 3 replace "in a file outside the repository" by "in a file outside the repository, given by its absolute path": `git -C` resolves a relative one inside the source.

**F5 (integration, the Lead's files).**
- `forge/mechanisms.json`: no new row. `size_ratchet.py::MECH` counts no file under `measure/mybooks/`; such a row prints `ignored: ... names no item`, and `measure/rates.yaml` and `measure/seeded/arms.yaml` have none. The builder's proposed text was not in my dispatch, so its truth is not judged. In the row `measure/tools/arm.py`, `protects`, before " (cards C0-4, S11-1)" add: `, and takes passwords and remote hosts out of the example environment files of every clone by the lists the card's example_env names (D-124CWD)`.
- `forge/TESTING.md`, layer-3 list (item 2 refuses a table for an unlisted function), add: ``- `arm.masked` (D-124CWD): one line of an example environment file by address form, key form, quoting, run-on lines and host form; rows by those combinations.``

replacement texts: F1 to F5 re-read. F1 to F3 also run as code in a scratch copy: with the eight rows 153 tests pass (seven of the eight fail on c2cd0799, the eighth guards F2), and 120,000 random inputs leave no value. In F4, SOURCE and URL were tried and rewrite both examples. not re-read: none.

## Spot-checks
- End to end, my own two-source card with a seed that adds a password: four files rewritten in both clones, one commit each, 0 hits in the folder, `log --all -p` and every git object.
- Random lines on the commit: a value right after a listed key, 60,000, 0 left; a URL with userinfo, 60,000, 0 left.
- Speed: 100 KB of repeated `KEY=` takes 13 s, 5,000 `x://` on one line 77 s; no real example file has that form, no finding.

## Trail
Read: draft, plan review, whole diff, `prepare`, `clone_sources`, `seed_patch`, `size_ratchet.py` (MECH, items), TESTING.md, the mechanism rules of COORDINATOR.md, D-124CWD, L-120.
Run: `test_arm_prepare.py` 145 passed; with `test_thin_pass.py` and `test_trap_scan.py` 201 passed; `test_score.py -k "prepare or free_arm or free_factory or load_card"` 82 passed; `refs.py check` green.
Made-up inputs: 182 fixed, plus 20 aimed at F1 to F3; scripts in `/tmp/claude-0/s/850366463201/scratchpad/t-11091RIL-2/`.
Probes, `mutate_once.py --root /home/user/wt-f/t-11091RIL`, tree clean before and after, control green: `eats_key` branch off in `mask_urls`: killed; link refusal off: killed; `mask_examples` for `free` only: killed.
Not checked: the real file, the stand and `plant.ps1`; the builder's full report (its `similar:`, `friction:` and red-before lines were not given to me); CI, for the branch is not pushed.

## Re-review of the fix round (03115dfd)
fit_with_fixes -- no blocking finding; one fix, R1, comment text in the data file's head; no code change and no further critic pass needed.

1. F1 to F4: F1 fixed: `mask_schemeless`, `mask_line`; F2 fixed: `run_on`, `masked`; F3 fixed: `HOST_VALUE`; F4 fixed: steps 2 and 3. aff5badd's `arm.py` equals my scratch copy but for one docstring's wording, which is the text of this file; the eight rows are as given. Nothing else changed.
2. 03115dfd: fit -- implemented as ruled. On 60,000 random texts it never keeps more made-up values than c2cd0799 or aff5badd. My fixed table gives the same output as my scratch copy; the random runs after a listed key and in a URL leave 0 values. 60,000 valid YAML headers (tags, anchors, block mark, comment, CRLF) leave 0 values and never lose the next key. A non-secret key with a comment or a tag keeps its deeper lines. One permitted loss: a secret key named inside another key's comment (`db: # the secret: # wiki`) takes that key's deeper lines with it.
3. `KEY=` with an indented next line: fit as ruled; it needs a mention in step 2, in R1.
4. printing and refusals: fit -- the fix diff adds or changes no `raise` and no `print`; test values are made up.
5. tests: 156 passed in 11.22s. `run_on` has ruff C901 complexity 6.
6. left to fix: R1.

**R1 (does not block; fix in the round). `measure/mybooks/example-env.yaml`, step 2.** Some later lines of a secret still stay, and the head does not say so: `password: Pw` / `  Pw2`; `password: !!str "Pw` / `  Pw2"`; `PASSWORD=a"Pw` / `Pw2"`; `PASSWORD=$(cat <<E` / `Pw`; `# password: |` / `#   Pw`; `PASSWORD=` / `  Pw`. The wrapped value, the quote inside a value and the `$(` form already survived in my first run; I left them out of F4, my omission. The tagged quote and the commented block fall under E1 rule 5 as worded. I do not block on them: the files are of the dotenv kind by the Architect's ruling, and the operator reads every rewritten file. Replace the end of step 2, from "an old host" on, by:

    #    an old host in a comment; later lines of a secret when its first line does not show that it goes on (a wrapped plain value,
    #    a quote opened after a YAML tag or inside the value, a `$(` command, an indented line under `KEY=`), and a YAML value
    #    commented out line by line. What no key word can reach: tell the Lead, and make no measured run before the answer.

replacement texts: R1 re-read in its place; not re-read: none.

### Trail
Read: the fix diff, the draft's last section. Run: `test_arm_prepare.py` once; my fixed table and random runs again; `s.py` (20 fixed texts, comparison of the three versions) and `v.py` (valid YAML headers) in `/tmp/claude-0/s/850366463201/scratchpad/t-11091RIL-2/`. A first YAML generator reported 5,220 survivors; the ones I looked at were malformed headers (`|# c`, a comment with no space before it), so `v.py` builds valid headers only.
probe: none -- the three-mutant limit was used in the first pass; seven of the eight F rows were seen red on c2cd0799. The three new rows' inputs, run on aff5badd, each leave the made-up value, so the rows are red there.
Worktree clean at 03115dfd after the runs. Not checked: CI, the real file, the stand.
