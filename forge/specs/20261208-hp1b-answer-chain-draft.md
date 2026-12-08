# HP-1b: the answer chain of the hook registration question (C4-3 project scope, C3-6 deps, A10 place and option) -- draft by the Lead, 08.12.2026

Node HP-1b, cut from HP-1 (L-170JGZ) by the Architect's decision D-50HOU (L-177JGZ): the four passages below are moved verbatim from the HP-1 draft at commit 6b4566fad350, where critic t-9811JGZ found them fit (N1) and critic t-9817JGZ found them without an owner (T1). Added here: the owner clauses and test rows (T1), F-HP4's `about` with its place (T4), the key on the value (T5). Revision r1 by the Lead (review t-9819JGZ): F1 K2 and HP-1a step 4 pass `--value`; F2 the file refusals are `knowledge.py`'s rows; F3 readers; F4 AR-13, AR-14; F5 rows; F6 latest answer row, residual named. Revision r2 by the Lead (re-review t-9820JGZ): R1 HP-1a's interim ends when `ask.py` takes the question (HP-1a r7); R2 `--value` in section 1; R3 doors, other key as A10's input; R4 OB-2 under the writer; R5 blind spots; R6 project differs; R7 rows; R8 latest trusted. Not here: card C4-13 itself (HP-1a: forge/specs/20261208-unknown-harness-profile-draft.md), C0-4 (HP-1c). Owner's words: W-404JGZ, W-408JGZ. Light factory: no new tool, gate row or key; one clause in each of two tools.

- designer: skip -- passages moved verbatim from the HP-1 draft its critic found fit; the Lead adds owns and tests (`dispatch_skipped` journaled). manifest-skip: readers list -- section 4, by card and the critic's Grep.
- owns: this file. Apply: the Lead edits part3b (HP-P19, HP-P23), part3 (HP-P20), part4-2 (HP-P21, after OB-1's OB-P9b); factory files by the builders of C4-3 and C3-6 as their owners: one clause each in `factory/tools/ask.py` (`ask --scope project --form critical`, `answer` to the project-answers file) and `factory/tools/knowledge.py` (the A10 check of `answer:<qid>` named outside any launch, with the place and option rule); rows in `factory/tests/test_ask.py` and `factory/tests/test_knowledge.py` (as OB-1 owns the same A10 (3)).
- applies: after OB-1's OB-P9b (HP-P21 edits its New) and with or after HP-1a; until this lands `ask.py` refuses the project-scope question, so HP-1a's step 4 shows `register --print` and `register --write` refuses (D-50HOU); once it lands the same step asks, with no further edit (HP-1a r7).
- DoD (this draft): `python -B forge/tools/refs.py check`.

## 1. Scope, invariants, edges

- What it gives: the session's one registration question at the profile step (C4-13 step 4) is asked before any story, its answer stored where A10 can check it, and `knowledge.py set hook_registration.<place> --value <the chosen option> --source answer:<qid>` accepted only when that answer chose `write` or `leave` on a question about that very place.
- Invariants: A10 (a person-only key only from her answer about that key) -- kept and narrowed by the place and option rule; AR-13, AR-14 kept: the file is not a record (as `collect/words/`, C4-9 FK5 (a)), `record.py` stays the record's one reader and writer, and the file has one writer, `ask.py`, and one reader, `knowledge.py`; P13, P25: no harness file written without a person-sourced `write` (HP-1a's `register --write` reads only this key). Residual named: the file lies under `work_root`, which a launch may write (A1); a raw write shaped as `ask.py`'s carries the same exposure as a record's answer rows -- no new hole, no hook guards either (`estimate, not verified`).
- Edges: no question asked yet -> no answer file -> `answer:<qid>` refused by A10, door "ask the registration question (START.md profile step)"; an answer to a question about another place -> refused, door the same question for this place; a free-words answer with no option -> no value, refused, door "choose `write` or `leave`"; a `--value` other than the chosen option -> refused (the value is the option), door "`set --value <the chosen option>`"; a question whose `about` names another key (not `knowledge:hook_registration`) -> refused as A10's other-key input, door "the registration question for this place"; an unreadable answer file -> refused naming the file, door C3-6's "fix or remove it"; one `qid` answered twice -> the latest trusted answer counts (C4-3); `mode: comparison|night` -> no question (frame 2a), the key absent, floors.
- Variety walk: axis 8 touched -- the registration place is the harness's (C4-13); axis 9 touched -- one question, once per place; other axes: none -- nothing there is read.
- RULES headings: Refusals and doors -- every refusal above names a door; Contracts -- the answer file has the record's question and answer-row fields, one writer; Identity and evidence -- the value is the option she chose, never her free words; Universality -- the place is whatever the profile names; Text shown to a person -- the question is C4-13's, options with costs.
- project differs: the place of a harness's hook registration -> the profile's `registration_place`; the answer file's place and form -> n/a -- package-internal; free agent: no -- a free agent writes harness settings without asking; here the write waits for her chosen option on that place.

## 2. Passages (walk-draft form; moved verbatim)

**HP-P19** part 3b, C4-3 Delivers, project scope (N3). Old: «form `collect` only, no record row: the question and its answers are files under `<work_root>/collect/words/`, C4-9 FK5 (a))» New: «form `collect`, no record row: the question and its answers are files under `<work_root>/collect/words/`, C4-9 FK5 (a); or form `critical` with `--about knowledge:<key>` for a person-only key asked before any story (C4-13's registration question), offered options only: question and answer go to `<work_root>/project-answers/<qid>.json`, the same question and answer-row fields as a record's, `ask.py` the one writer, read by A10 for `answer:<qid>` named outside any launch (HP-P21))»

**HP-P20** part 3, C3-6 deps. Old: «C4-3 (answer rows for `answer:` checks, A10, S1)» New: «C4-3 (answer rows for `answer:` checks, a project-scope `critical` answer under `<work_root>/project-answers/` read by A10 for `answer:<qid>` outside any launch, S1)»

**HP-P21** part 4-2, A10 Delivers (3), applied after OB-1's OB-P9b. Old: «(the launch's story when the source names none; C4-12)» New: «(the launch's story when the source names none; C4-12; named none outside any launch, as at C4-13's profile step: the answer file `<work_root>/project-answers/<qid>.json`, C4-3, never a record; for `hook_registration.<place>` also the answer chose an option of a question whose `about` is `knowledge:hook_registration.<place>`, the value being that option (`write|leave`))»

**HP-P23** part 3b, C4-3 Delivers, `ask.py answer`. Old: «`-suggestions.txt`), no record row; a free-words answer» New: «`-suggestions.txt`), no record row; with `--scope project` and form `critical` to its `<work_root>/project-answers/<qid>.json` (C4-13); a free-words answer»

## 3. Keys and tests

- K1 the registration question asked with `--scope project --form critical --about knowledge:hook_registration.<place>` before any story -> `<work_root>/project-answers/<qid>.json` with the question and its options; `answer --option write` -> the answer row in that file, no record row; `ask --scope project --form critical` with no `--about knowledge:`, or about a key whose row is not `source_must_be: person` (`any`, or no row) -> refused (fewer than two options: C4-3's own row).
- K2 `knowledge.py set hook_registration.<place> --value write --source answer:<qid>` after K1 -> stored `write`, rank `person`.
- K3 the answer to a question about another place -> refused; a free-words answer -> refused, door "choose `write` or `leave`"; `--value leave` after the option `write` -> refused (T5).
- K4 `knowledge.py set` with no answer file, an unreadable one -> refused naming the file; in `mode: comparison|night` -> `ask --scope project --form critical` refused, nothing asked.
- test: `factory/tests/test_ask.py` rows K1 and K4's `comparison|night` half | C4-3, W-408JGZ; `factory/tests/test_knowledge.py` rows K2, K3 and K4's file half | A10, HP-P21.

## 4. Readers

- `<work_root>/project-answers/<qid>.json` (new): writer `ask.py` (HP-P19, HP-P23), which passes the words through OB-2's redaction before the write (as every answer row); reader A10 (`knowledge.py set`, HP-P21).
- the knowledge store (`knowledge.yaml`) row `hook_registration.<place>`: written by `knowledge.py set` here, read by HP-1a's `register --write`; its `knowledge-keys.yaml` row is HP-1a's.
- `factory/tools/ask.py`: changes here (HP-P19, HP-P23). `factory/tools/knowledge.py`: changes here (HP-P21); its `applicable` rank (`answer:` checked as A10 checks it -> `person`, C3-6) -- unchanged rule, the same resolution.
- Blind spots: Olds counted by the critic t-9819JGZ (each once at HEAD; HP-P21 only in OB-P9b's New). Built name: `grep -rli project-answers` (critic t-9820JGZ) -> 10 files: the two drafts, 4 reviews, worklist, owner-words (D-50HOU), the journal; none a reader (control `collect/words`: 16). Transitive: none -- no tool reads `knowledge.py`'s check result but `register --write` (HP-1a). Pinned value: none. Short stem: `answer` -- read by card, not grepped. Prose out of scope: the architecture report (a record). Stale base: spec parts at HEAD 39d1a469aae7.
- spec part3b, part3, part4-2: `forge/board/plan.json` and `forge/refs.json` rows unchanged (path-keyed).

## 5. Forks (ruled)

- F-HP4 (a), the Lead: the registration question by `ask.py ask --scope project --form critical --about knowledge:hook_registration.<place>` at the profile step, the answer a person-sourced key `hook_registration.<place>` (rejected: riding the next run's first message; a `permissions` row, which carries a `story`).

## 6. Trail

- Moved from the HP-1 draft at 6b4566fad350, Olds counted there (each once in its part; HP-P21 against OB-1's OB-P9b New); review t-9817JGZ T1, T4, T5; D-50HOU.
