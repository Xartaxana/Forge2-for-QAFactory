# PN-2 draft r3 -- tier re-review of the Lead's fix (critic t-9808JGZ, 08.12.2026)

reviewed: `git diff 87719fcb84bc 0307987ced58 -- forge/specs/20261208-agent-path-publish-draft.md` (byte-equal to scratchpad/pn2-r3.diff); prior review t-9802JGZ (forge/specs/reviews/20261208-agent-path-publish-rereview2.md)

## Verdict lines (findings of t-9802JGZ)
- R1 (header `follows` had no writer or schema): fixed -- PN2nn adds `follows` to frame 2a Header (route `none` only, else absent). C3-1's `record-schema.yaml` header is "field -> type/enum, frame 2a", so the schema follows it. PN2oo makes `record.py init [--follows <route id>]` the one writer, and PN2q points at both. Two of the four fix items asked for are not done: the C3-1 K row (N1) and the section 5 readers (N2). Both are non-blocking.
- R2 (snapshot "retaken only when missing" undid accepted work after a reopen): fixed -- PN2s now reads "kept for that delivery launch's relaunches, retaken only when missing; a new delivery launch (after a reopen) takes its own". PN2w K6 gains "a second delivery launch after a reopen -> a new snapshot". PN2mm still agrees ("a delivery launch's relaunch keeps its first snapshot"). N4 of t-9798JGZ stays closed: K6 "also after a `tests` row the delivery launch wrote".
- R3 (PN2mm in the append list): fixed -- PN2mm, PN2nn and PN2oo are now under "every other Old ... inserted inside". Measured after the apply: each `new 1 old 0 oldinnew False`. The nine listed appends each give `old 1 oldinnew True`.
- R4 (CRLF insert at line 1): fixed -- PN2u now reads "nothing else but the file's own line ending (a trailing carriage return in a CRLF file)", so an insert at the first line has a referent. A non-blocking neighbour is left: N4.
- R5 (unknown `--follows`): fixed at `init` -- PN2oo refuses `--follows` unless the route is `none` and the value is a `routes.yaml` id. Its door: "name a route from `routes.yaml`, or omit `--follows`". A second `start` gets around the refusal: N3, non-blocking.

## Verdict lines (this round)
- overall: fit_with_fixes -- 0 blocking findings, 5 non-blocking (N1-N5)
- size: fit -- 39,982 bytes (`wc -c` at 0307987), 18 bytes of headroom. Fixing N1-N5 needs a trim, for example the Revision r2 block or section 9.
- every Old once: fit -- 41 passages at 0307987. 40 Olds occur once (PN2nn frame `old 1`, PN2oo part3 `old 1`, as the Lead counted). PN2l occurs 0 times now and applies after SF15 (`PN2l new 1 old 1`).
- no overlap with the other 20261208 drafts: fit -- 178 sibling spans, 0 overlaps, both at 0307987 and over the live tree. Positive control: r0 at 93d5e30 gives `OVERLAP ... PN2l part3b 'comparison -> never raised.'`. Fixed-string `Header: ` and `init --story <id> --route <id>` occur in no other draft (the PN-2 draft hits each once).
- edge W-405JGZ (no road per possible answer): fit -- `--follows` takes any `routes.yaml` id. `story` and `onboarding` appear only as examples and K6 rows.
- edge every refusal names a usable door: fit -- PN2oo's door is usable. The R2 door no longer undoes accepted work, because a reopen takes a new snapshot.
- one road (Q12): fit -- one header field, one writer (`init`), one table (`routes.yaml`), with no branch per route id. OB-P17 reads `route:` or `follows: onboarding` through C3-1's reader.
- factory node: fit -- 1.4's `project differs:` and `free agent:` are untouched and still answer.
- architecture (frame 2a Header, one writer P31, frame 2b readers): fit_with_fixes -- the writer and schema are now one road (R1). `record.py` becomes a new reader of `routes.yaml` that frame 2b does not list (N2).
- VARIETY: fit_with_fixes -- an unknown value at the first `init` is refused with a door. It is unchecked on a second `start` (N3). A mixed line-ending file leaves "the file's own line ending" undefined (N4).
- tests: fit_with_fixes -- the R2 row is added (PN2w). There is no row for `init --follows` (written, `check` exit 0) or for its refusal (N1).
- DUPLICATION AND CONSISTENCY: none found: grepped `follows|snapshot|line ending|routes.yaml` over the PN2 News, part3 C3-1 and C3-2, frame 2a and 2b, and part3b C4-1 and C4-8. No second writer of the header and no second snapshot rule. The `follows` name clash with question follow-ups (`follows: <qid>`) is scoped to the header, so it stays a note.
- CODE QUALITY: none found -- plan gate, no code
- class completeness: see Seam and class notes. Walked R1's carrier over its writer, schema, checker, readers, the `routes.yaml` readers list and the first and second `start`. Walked R2's rule over a cut relaunch, a `delivery_blocked` retry, an A28 `tool_error` relaunch and a new launch after a reopen. Walked R4's rule over an insert at the first, middle and last line, a mixed-ending file, a file with no final line ending and an empty file. Walked the append list over all 41 passages.
- probe: none -- plan gate, no code to mutate

## Findings

N1 (non-blocking; tests, Q5; part3 C3-1 keys and test, draft PN2oo). PN2oo adds a CLI flag and a refusal to `record.py init`, but C3-1's keys K1-K14 and its `test_record.py` table gain no row. t-9802JGZ's tests line asked for this row (`init --follows` -> `check` exit 0). C4-1 K6 (PN2r) checks only "header `follows` written" through `start`. It does not check `check` exit 0, the unknown id or `--follows` beside `--route story`. The R5 refusal is not checked anywhere, so a builder can ship `init` accepting `--follows nosuch` and stay green. Fix: a C3-1 K row: `init --route none --follows onboarding` -> header `follows: onboarding`, `check` exit 0; `--follows nosuch` or `--route story --follows onboarding` -> refused with its door.

N2 (non-blocking; architecture readers; frame 2b, draft section 5). Frame 2b lists the readers of `routes.yaml`: "Readers: `rows.py`, `run_stage.py`, `context.py`, `exit_check.py`, W1." PN2oo makes `record.py init` validate against `routes.yaml`, so `record.py` becomes a new reader the list does not name. Scenario: C3-2 renames or drops a route row and walks the frame 2b readers; `record.py` is not on the list, so the change goes untested there. Section 5 was not updated either, which was R1's fix item 4: it names no reader of frame 2a Header or of `init`'s signature. Fix, the designer's choice:
- add `record.py` (`init --follows`) to frame 2b Readers, read through `rows.py`; or
- move the id check into `run_stage.py start`, which already reads `routes.yaml`, and have `init` write the value only.
Either way, add one section 5 line for the Header field and `init`.

N3 (non-blocking; VARIETY unknown value; PN2q, PN2oo, PN2r K6). `--follows` is checked and written only by `init`, which runs once per story (C3-1: "record exists -> refused"). K6 expects a second `start` of the same story to go on ("a second `start` ... writing no second `notice`"). Input: `start --story S-1 --route none --follows story`, then `start --story S-1 --route none --follows onboarding`, or `--follows nosuch`. The second `start` skips `init`, so nothing is refused. The brief then prints the `onboard` stage, or whatever the builder picks for `nosuch`, while the header still says `follows: story`. OB-P17 then counts the story as not onboarded, which contradicts the brief the agent follows. Fix, one clause in PN2q: "a later `start` reads `follows` from the header; a different or unknown `--follows` -> refused, door: the header's id or omit it".

N4 (non-blocking; VARIETY encoding; PN2u). The new text reads "nothing else but the file's own line ending". That has no single value in a mixed-ending file. Input: snapshot bytes `a\n// x\r\nb\n` (one CRLF line), with `// case 4711\r\n` inserted after `// x`. "The file's own" ending could be read from the first line (LF -> exit 1), the majority (LF -> exit 1) or the neighbour (CRLF -> exit 0). The builder picks, and on the exit-1 reading the door "restore, then the id edits alone" can fail again at the same place. Fix: "a line ending the file already uses (a trailing carriage return when any line has one)", or the neighbour wording of t-9802JGZ R4.

N5 (non-blocking; seam; part3b C4-1 Delivers, the route-`none` start line). C4-1's own command line still reads `start --story <id> --route none --mode <m>: ... record.py init with route none`. It names neither `--follows` nor passing it on to `init`. Only PN2q, later in the same bullet, names `start --route none --follows <route id>` and "`follows` written by `record.py init`". A builder reading the bullet whole gets it right, so this is non-blocking. Fix: a passage on that span (`[--follows <route id>]`, "`record.py init` with route `none` and its `--follows`"). OB-P11's Old is a different span (`--route story ... [--stage <entry>]`), so it does not overlap.

## Seam and class notes
- `check` "header complete": PN2nn says "else absent", and the schema header follows frame 2a, so a route `story` record without `follows` is complete. A builder who writes required-by-default header entries would flag every such record. A one-word `optional` in PN2nn would remove the reading, at the designer's discretion.
- `routes.yaml` has a `none` row (frame 2b: "`story`, and `none`"), so `--follows none` passes PN2oo and writes `follows: none`. That means the same as no `--follows`. Harmless; noted only.
- PN2u "`unknown` -> exit 2 ... whose `relaunch` snapshots first" does not contradict PN2s's "retaken only when missing". With `--copies`, `world.py touched` returns `unknown` only for "no snapshot" (C3-4: a root with no VCS is compared when its copies exist).
- `delivery_blocked` retry and the `report` relaunch after `outward_unpermitted`: both run under the same G6.P approval, so they are relaunches and keep the snapshot. Only a re-approval after a reopen starts a new delivery launch. This holds.
- Revision r1 compressed to a pointer: `git show 189bfc4:` the draft still holds the F1-F13 lines.

## Spot-checks (the dispatch's traces)
- `start --route none --follows onboarding`: C4-1 runs `init` with route `none` (PN2q: written by `record.py init`). PN2oo accepts it (`none` route, `onboarding` a `routes.yaml` row from C4-12). The header gets `follows: onboarding`. `check` passes: the field is in frame 2a, so it is known. Holds.
- `--follows nosuch`, first start: PN2oo refuses with the door "name a route from `routes.yaml`, or omit `--follows`". Holds. On a second start it is not refused (N3).
- A reopen after delivery: G6.P is re-asked and approved, so a new delivery launch takes its own snapshot (PN2s; PN2w K6 row). The accepted `tests` edit is in the baseline and is not judged. Holds.
- A CRLF file with `// case 4711\r\n` inserted at line 1: split at `\n`, the line is `// case 4711\r`. That is the file's own ending, so exit 0. Holds.

## Trail
- Read: the fix diff whole; review t-9802JGZ whole; draft sections 0, 3-9 and PN2q-PN2x, PN2nn, PN2oo; applied part3 C3-1 (record-schema header, `init`, `check`, keys) and C3-2 Delivers and owns; frame 2a Header and 2b (route rows, Readers); applied part3b C4-1 (route-`none` start line, `at_stop` delivery, relaunch ladder) and C4-8 (PN2u, PN2w); C3-4 `snapshot` and `touched`; OB-1 OB-P11, OB-P17, F-OB3 and its readers line.
- `cmp` of the fix diff against scratchpad/pn2-r3.diff: same.
- scratchpad/t-9808JGZ-1: `git archive` clones of 0307987, 87719fc and 93d5e30 (`forge/` only). Tools copied from t-9802JGZ-1.
- `olds.py clone`: `passages 41`; every passage `old 1 new 0` except `PN2l old 0 new 0`.
- `apply.py applied` (SF15, then 41): every `new 1`. `old 1 oldinnew True` for PN2d, h, l, o, u, w, aa, ee, hh only; the rest `old 0`. Line counts: frame 388->388, part3 260->261, part3b 182->182, part4-2 176->176.
- `overlap.py`: clone `sibling spans located 178 overlaps 0`; live tree `178 overlaps 0`; r0 `127 overlaps 1` (control).
- `refs.py --root` on the applied clone vs the unapplied clone: `diff` of the outputs is empty, so the apply adds no refs finding. Both are red with 27 findings from files outside `forge/` that the clone lacks.
- Cyrillic in added lines: 0. Control: part3b has 29 Cyrillic lines with the same regex.
- `wc -c` draft at 0307987: 39982.
