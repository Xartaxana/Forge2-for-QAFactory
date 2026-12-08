# Re-review t-9598: spec walk p1a draft r2 (result forms: frame 2d, axis 6, C3-5, C3-7)

Reviewed: `forge/specs/20261208-spec-walk-p1a-result-forms-draft.md` at 8dd7168 (fix diff `git diff a9598ad 8dd7168`), against the first verdict t-9595, the seams file, siblings p1b, p1c read only at the seams. The spec files are unchanged since the first review (`git diff --stat 8dd7168 -- <frame> <part3>` empty). The Lead's answers taken as given: Q1, D1 has no `passes` door; Q2, `critic.py` writes a round row with `doc_sha256` even with no finding.

draft p1a: blocker -- 5 blocking findings (N1, N2, N3 in p1a's own text; N4, N5 at seams S4/S5, S3); failure_class: spec (N1 S1 as written, N2 and N5 decisions taken after the draft, N4 S4 vs S5) and capability (N3)
first-verdict findings: 11 of 11 fixed in p1a (lines below); finding 3 reopens in p1c's predicate (N4)
seams naming p1a (S1, S2, S3, S4, S5, S7, S8): S8 fit; S1, S2, S3, S4/S5, S7 written differently somewhere (N1, N6, N4/N5/N7, N8)
one road: fit -- one writer per artifact; `export_md.py` named as a reader nowhere (S8); no second road for cases and bugs
factory node (C3-5, C3-7 `project differs:` / `free agent:`): fit -- both present, every axis answered
VARIETY: blocker -- C3-7 K4 refuses a target row with no `outward` at load (N3); unknown target -> asked as outward (section 7) is the safe side
order invariant (frame 2c): blocker -- N2, N4, N5: D1's text is right, but its door, its predicate and its writer gate are written against it or not at all
DUPLICATION AND CONSISTENCY: fit_with_fixes -- G6.1 now cites D1 (first note fixed); the D1 comparison is written twice with two meanings (p1a 3.5 D1, p1c C15: N4)
CODE QUALITY: none found: spec text only, no factory code (`ls factory`: RULES.md, data)
tests (C3-5, C3-7 test lines): fit_with_fixes -- one table each, a row per key; C3-7 K4 tests a new refusal (N3)
old quotes: fit -- 21 of 21 found once in their files (spot-checks)
class completeness: walked the frame lines that state the `passes` door (2c `door` field, frame 3 header "Every door includes the person's word", C3-3 Delivers and table header "door (besides `passes`)", p1c's P13 line) for N2; the three writer-gated sections of frame 2a `record.py` for N5; every place the outward test is written (p1a 3.3, 3.4, 7; p1b C3-6 note, C4-1; p1c F15, C9, K6) for N1
probe: none -- spec-draft gate, no new behaviour in code, no runner with `--root`

## First-verdict findings

1. fixed -- 3.1, 3.3 "Who writes", 7: the form taken is the `delivery` row's `form` field; no line in the document; "the document may say in its own words".
2. fixed -- 3.3 table `doc | from (record) | default form items`, items byte-equal to the old table's sections (read side by side); `bug_or_not` body keeps "options with cost", no "40 lines, 5 bugs"; export items kept.
3. fixed in p1a -- 3.5 D1 hashes the file at the check against `doc_sha256`; C4-2 line names the field and its writer; G6.1 = "D1 for `test_report`". Reopened at the seam: N4, N5.
4. fixed -- section 5 last paragraph cites C3-3 (S5) and C3-2 (S7) to p1c; "or no phase -- fork Q4" gone (`grep -c -i 'fork Q'` over section 5 -> 0).
5. fixed -- 3.3 "Where:" key `docs_place`; p1b key table row `docs_place` present (but see N6).
6. fixed -- S3 field text carried by p1c (its C3-1 `delivery` passage); p1a cites it. `doc_sha256` part missing: N5.
7. fixed -- p1b rows `accept_target` (`docs_build.py, exit_check.py, context.py`) and `doc_language` (`context.py, ask.py`) equal S8 and p1a 3.4.
8. fixed -- the C3-5 test-line tail -> 1 hit in part 3.
9. fixed -- no fork id in section 3 (`grep -i fork` over section 3 -> 0; control `ruling` -> 5); rulings cited as `plan spec-walk ruling <letter>`; frame index row C3-5 in 3.5; row C4-8 named in section 5 with its executor (phase-2 writer of C4-8).
10. fixed -- DoD (4) carries `2048|2 KB|5 items|5 bugs|15 then` and more.
11. fixed -- 3.4 `deps: C3-1, C3-2, C3-5, C3-6.`; `forms` all file names (`test_report.md`).

## New findings

N1. BLOCKING (decision 1; brought by the fix). 3.3 Order: "G6.P is never passed in a story with a `delivery` row whose target has `outward: true`, C3-7"; 3.4: the performer "records a `delivery` row per result" when it writes it. Frame 3 G6.P: "before MR and any outward write"; X5 refuses an outward write with no permission row. So at G6.P no outward `delivery` row can exist yet. Input: `accept_target` = the project's tracker (found), `stops_waived: [G6.P]` by `answer:Q-3`; at G6.P only the `md` preview row exists -> G6.P skipped "by your word", then the tracker write asks X5 alone -- the stop before an outward write is gone, against decision 1. The same test sits in S1, p1c F15, C9, K6, p1b C3-6 note and C4-1. Also p1a widens it ("a target with no C3-7 row counts as outward", 3.4, 7) where S1 and p1c F15/C9 name only `outward: true`: right in substance (an unbundled tracker has no row), but a second text. Smallest fix: the outward test reads the destinations the story will write to: "a story whose key `accept_target` (per result kind) or any `delivery` row names a target with `outward: true` or no C3-7 row"; p1a 3.3 Order and 3.4 Readers say so; the Lead amends S1 and routes the one clause to p1b (C3-6 note, C4-1) and p1c (F15, C9, K6).

N2. BLOCKING (order invariant; the Lead's Q1 answer has no text). D1 has no `passes` door, but after apply the frame still says otherwise in five places: frame 2c `door` field "(tool, field or reason; always also a `passes` row)"; frame 3 header "Every door includes the person's word."; C3-3 Delivers "door always also a `passes` row, frame 2c" and table header "door (besides `passes`)"; p1c's new P13 line "a person's word passes any gate (`passes`)". Failure: `ask.py` writes a `passes` row over D1 and the person sees a version no critic read -- the input 1.3 lists as refused. p1a's section 6 still carries Q1 open with "one sentence in D1's door (C3-3, p1c)"; neither draft has it (`grep -i passes`: p1a 5 hits, all Q1/section 9/facts; p1c 3, none on D1; p1b 1). Smallest fix: p1a 3.5 rewrites the 2c `door` field tail "always also a `passes` row, except D1 (its door: the critic's read of the file as it is, frame 2c invariant)" and adds "D1 excepted" to the frame 3 header sentence; p1c C35 cell and its P13 line take "except D1"; Q1 leaves section 6.

N3. BLOCKING (new refusal; brought by the fix). 3.4 keys: "K4 a row without `outward` refused at load, naming the file (AR-28)". r1 and the old C3-7 had K1, K2 only; frame 2b refuses only an absent or unreadable file. It contradicts the draft's own section 7 rule (unknown target side errs toward asking). Smallest fix: "K4 a row without `outward` read as `outward: true` (asked, X5) and named by W1".

N4. BLOCKING (seam S4 vs S5; finding 3 (a) reopened). p1a 3.5 D1 and S4: "the sha256 of the file at the check equals the `doc_sha256` ..."; p1c C15 `doc_seen`: "the `delivery` row's `sha256` equals the `doc_sha256` of the critic's last round" -- following S5 "`doc_seen` (reads S3's two fields)". Input: the performer edits the file after the critic's last round and adds no row -> `doc_seen` met, D1 met by the predicate the builder builds. Smallest fix: S5 reads "the file at the `delivery` row's `path`, hashed at the check" and p1c C15 the same words as p1a's D1.

N5. BLOCKING (seam S3; the Lead's Q2 answer, record side). 1.3 lists "a performer's `add` of a critic round row (only via `critic.py`)" as refused, and section 5 cites "`doc_sha256` only via `critic.py` (S3, p1c)". p1c's C3-1 passage carries only the `delivery` fields (`grep -c -i critic_findings`: p1c 0, p1b 0; control p1a 2) and its line 270 points `doc_sha256` back to p1a. The frame 2a `record.py` line gates `passes`, `probes`, `reason_verdicts` only; a performer's `add` of a `critic_findings` row with the edited file's hash passes D1. Smallest fix: one clause in the frame 2a writer line, "`critic_findings` (round rows with `doc_sha256`, one per document read, a finding or none) only from a `critic.py` launch", written by p1a 3.5 (2a is in its owns) or p1c C3-1 -- the Lead routes; the C4-2 line already holds the critic side.

N6. Seam S2, fix in p1b. p1a 3.3 "Where:" (as S2 refined): a found folder inside the granted roots "followed without a question"; p1b row `docs_place`: `asked_when` "a project folder for documents found -> one question", `source_must_be` "person (S2)", and its note "never set from `found:`". Also S2 names `exit_check.py` (D1, G6.1) a `docs_place` reader while D1 reads the `delivery` row's `path`: W1 finds a named reader that reads nothing. Smallest fix: the Lead applies p1b's Q1 (b) to the row and note; drop `exit_check.py` from the `docs_place` readers or name why it reads it.

N7. Seam S3, `receipt`. p1a 3.4: a `delivery` row per result with "`path` or receipt"; S3 and p1c C3-1: `path`, `sha256` from the file, "no file -> refused as a dangling reference". A tracker delivery has a receipt and no file: `record.py add` refuses its row and the report loses "what went where". Smallest fix: S3 adds `receipt` for a target outside the roots (no `sha256`), or p1a drops "or receipt"; the Lead decides.

N8. Seam S7, fix in S7/p1c. p1a 3.3 Delivers "A default form is printed to the performer by `context.py`" and deps "C3-2 (`context.py` prints the default form, ...)"; S7 and p1c C38 print the form taken, facts path, destination only (`grep -c -i 'default form'`: p1c 2, both bug form; control p1a 18). Smallest fix: S7 and p1c C38 add "the default form's path (`person-docs.yaml` `default_form`)", or p1a says the performer reads it from `default_form`.

## Seam and class notes

- S8 fit across all three texts. S1 also differs in p1b: "any `delivery` row whose target is not `person`; fork Q2" against S1 as refined -- the Lead applies p1b's Q2 (b) with N1's clause.
- Frame 2c: p1a replaces the ORDER bullet up to "-> stop."; p1c F27 inserts after the kept "Invariant:" sentence; disjoint. 2a `at_stop`: p1a the When cell, p1c the Move cell; disjoint.
- Size 39,431 bytes under 40,000 (facts line).

## Spot-checks

- Old quotes, `str.count` on their files (scratch `t-9598-1/count.py`): all 21 of 3.1-3.5 -> 1; controls "- Delivers:" in part 3 -> 8, "| D1 |" in the frame -> 1.
- r1 vs r2: `git show a9598ad:<draft> | grep -n -i 'G6\.P|outward|K4|refus|passes'`: no G6.P clause, no K4 in r1 (N1, N3 brought by the fix).
- Old C3-5 table read whole against the new 3.3 table: the section lists are byte-equal.

## Trail

- Read whole: the draft r2, the first verdict, the seams file. Read in ranges: frame 2a writer line, 2b, 2c, section 3 rows G6.1, G6.C, G6.P, D1, X5; part 3 C3-3 Delivers and table, C3-5, C3-7; part 3b C4-2, C4-8 lines; p1b and p1c at seam hits; plan "Развилки первой фазы".
- Commands: `git diff --stat a9598ad 8dd7168`; `grep -c -i` over the three drafts for `doc_sha256 delivery doc_seen 'form taken' docs_place evidence_place accept_target doc_language stops_waived outward passes receipt within_budget built_after_last_fix` (p1a 13/28/1/7/14/4/7/7/3/13/5/2/3/2, p1b 1/7/0/0/11/12/6/6/16/12/1/0/0/0, p1c 2/14/5/1/4/4/1/0/12/15/3/0/2/2).
- Not read: parts 4-10 bodies; `forge/PRINCIPLES.md`.
