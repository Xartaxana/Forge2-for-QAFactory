# Spec: the free-path spec's card edits, node N2b (t-10177PKP, split of t-10163PKP r1)

Parent: forge/specs/20261212-free-path-blocks-spec.md (its r2; goal, invariants, edges, readers, forks and rulings stand there). This file holds that spec's part3, part3b and part4-2 pairs and their E keys, moved verbatim (t-10177PKP; the parent keeps a one-line pointer here), with the r2 fixes. English ASCII, LF.

designer: this file (split of the parent r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer fix round on a spec draft, no card carry).

## Revision r3 (review forge/specs/reviews/20261212-free-path-blocks-r2-review.md, t-10179PKP)

- N1 -> p2 NEW drops "or a story whose flow already runs"; N2 -> e7 "above"; N3 -> e3 "about 0.5 KB", its E key; N5 -> b7 OLD and NEW; N6 -> gone key dropped, p3 "no context printed", its E key; N7 -> k4 new, its E key -> B, E.

## Revision r2 (review forge/specs/reviews/20261212-free-path-blocks-review.md, t-10177PKP)

- Findings 1-5, 7, 9 and the definition review's F-3 sibling (b5) are applied here; the parent's Revision r2 lists each -> B, E.

## 1. Scope

Node N2b card edits (B). owns, in forge/specs/: 20261125-forge2-light-factory-spec-part3.md, 20261125-forge2-light-factory-spec-part3b.md, 20261125-forge2-light-factory-spec-part4-2.md. Lands with the parent's N1 and N2, AFTER the pointer spec's N1, N2 and N2b (p1, p3, p4 quote its NEW). Witness: the parent's N3 witness, `python3 -I <witness.py> <root> forge/specs/20261212-free-path-card-edits-spec.md`. Every rule, invariant, edge, fork and reader of these edits is the parent's; nothing here changes their meaning.

DoD: N2b -- each OLD hits once (`grep -cF`) before, each NEW once after (p1, p3, p4 quote the pointer's NEW: grepped after its N2 and N2b landed; a miss returns the node, never a guess); witness PASS on this file's E; the `refs` job command green; no factory/ byte changed; `git diff --stat` shows only the three files.

test: (strongest first) td-1/witness.py over this E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13. Built behaviour: C3-2 K17, C3-3 K21, C3-6 K13, C4-9 K14, C4-13 K12 in their cards' tests when built.

## B. Spec edits (N2b)

OLD verbatim inside one line; NEW replaces it; the rest byte-identical. Ids p, k, x: part3; b, e, g: part3b; a: part4-2.

p1 part3 C3-2 POINTER (p3-6 NEW of the pointer split, N2b). OLD ``each as the resolver prints it (C4-15); the same bytes in every context and the agent-led brief (C4-1), one printer in `context.py`.`` NEW ``each as the resolver prints it (C4-15), then the index's `path_line` (C2-1; W-522PKP); the same bytes in every context, the agent-led brief (C4-1) and `context.py --free` (FREE PATH), one printer in `context.py`.``

p2 part3 C3-2 new bullet. OLD ``- Keep sources and other permitted record sections reachable by reference.`` NEW: this bullet, then that line unchanged on the next line: ``- FREE PATH (P32, W-521PKP, W-523PKP; L-421PKP; forge/specs/20261212-free-path-blocks-spec.md): a free request (no route, the main mode) needs no `run_stage.py` call. `context.py --free`, run by the agent (no story, stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes nothing: with a launch env (`FACTORY_KIND` set), refused, door "your assignment is the context the factory gave you (`context.py` reprints it)"; the `free` row of `assignments.yaml`; the POINTER above (the same printer and bytes, `path_line` last); the knowledge block by the one function, `applicable()` with no stage and no story (C3-6: every live project entry with its `applies` and rank), under the same fence, then the common knowledge line and `knowledge_given: <ids>` (a measurement: no launch, no `launches` row, no X7); the tool lines needing no story (`knowledge.py get`, `list`, `applicable`, `set`, `add`; `collect.py path`, C4-9; `run_stage.py start` for a flow, C4-1). The agent-led brief (C4-1) uses the same function, the story's entries added. No `knowledge.yaml` -> `knowledge_given: []` and the common line (K8). No root -> refused naming the walk (C4-15), door "run it from inside the project folder, or install the factory there (`factory install --project <folder>`, C4-14)". The agent meets this command by the entry line (C4-13 ENTRY) or START.md (A19).``

p3 part3 C3-2 keys (p3-7 NEW of the split). OLD ``the bug page's path is on the `write-bug` and `verify-fix` lines of the `product` and `tests` contexts (A28 K9).`` NEW: OLD + `` K17 FREE PATH: `context.py --free` with no launch env prints the `free` row, the pointer byte-equal to K16's with `path_line` last, every live project entry with its `applies` and rank, the common line, `knowledge_given:` and the tool lines, writing no file; no `knowledge.yaml` -> `knowledge_given: []` and the common line; from a subfolder -> the same bytes; outside any project -> refused with its door; the agent-led brief's block byte-equal for the same project entries, a story entry added; a launch env -> refused with its door, no context printed.``

p4 part3 C3-2 test (p3-8 NEW of the split). OLD ``a `launches.yaml` row with no assignment -> W1 miss} (K16) | W-514PKP, W-515PKP;`` NEW: OLD + `` free path {`--free` bytes and no write, no `knowledge.yaml`, every `applies` printed, a subfolder, no root, the brief's block equal} (K17) | W-521PKP, L-421PKP;``

p5 part3 C3-2 tool lines (r2 finding 2). OLD ``as C3-6 gives them; AR-8)`` NEW ``as C3-6 gives them; `collect.py path` for the path line, C4-9 (W-522PKP); AR-8)``

k1 part3 C3-6 commands. OLD ```applicable --stage <s> --story <id>` -> live entries of that stage (`applies` holds it or `all`) and scope (`project` or this story),`` NEW ```applicable [--stage <s>] [--story <id>]` -> live entries of that stage (`applies` holds it or `all`; no `--stage`: every live entry with its `applies`, C3-2 FREE PATH) and scope (`project` or this story; no `--story`: `project` only),``

k2 part3 C3-6 CALLERS. OLD ``every other writer is as C4-3 and A10 state.`` NEW ``an agent on a free request or on the agent-led path (C3-2 FREE PATH, C4-1) reads and writes the same way, told by the same common line, its sources `found:<how>` or her words verbatim (with no story an `answer:` source is refused by `set`'s own door); every other writer is as C4-3 and A10 state.``

k3 part3 C3-6 keys (r2 finding 5). OLD ``K12 `add --text ok --source` holding byte 0xE9 -> refused with the door.`` NEW: OLD + `` K13 NO STAGE (C3-2 FREE PATH): `applicable` with no `--stage` -> every live project entry with its `applies` and rank; with `--story` and no `--stage` -> the story's added.``

k4 part3 C3-6 test (r3 N7). OLD ``rank | frame 2g four properties;`` NEW ``rank, no `--stage` (K13, C3-2 FREE PATH) | frame 2g four properties;``

x1 part3 C3-3 CLI head (F8). OLD ``--when exit|after_critic | --doc-presence` (`--doc-presence` in place of `--when`:`` NEW ``--when exit|after_critic | --doc-presence | --outward` (`--doc-presence` in place of `--when`:``

x2 the same line. OLD ``caller `run_stage.py` `open`, C4-1; K12);`` NEW ``caller `run_stage.py` `open`, C4-1; K12; `--outward` in place of `--stage`, `--group` and `--when` (W-523PKP; forge/specs/20261212-free-path-blocks-spec.md): X5 alone over the story's `delivery` and `outward_writes` rows, no other rule and no debt owed by a stage, the one output with `when: outward`; caller the agent after its last outward write on the agent-led path, C4-1; K21);``

x3 C3-3 keys. OLD ``K20 a check whose requirement has a higher `seq` -> G4.1 met (A23).`` NEW: OLD + `` K21 OUTWARD (W-523PKP): a `--route none` record, no stage list, OWR-1 under live PRM-1 -> met, `when: outward`, no stage debt; no permission live at OWR-1's `at` -> the X5 debt, exit 1; a `--follows story` record before `report` -> X5 alone, no stage's debt; its X5 debts byte-equal to those of `--stage report --when exit` over the same rows; no `outward_writes` or `delivery` row -> met.``

x4 C3-3 test. OLD ``written -> met; no G4.5} (K12) | frame 3 D1, L-181JGZ;`` NEW: OLD + `` `--outward` {no stage list met, no permission debt, a stage story before `report` X5 alone, X5 debts equal to the `report` exit's} (K21) | W-523PKP;``

b1 part3b C4-1 brief: the knowledge block (L-421PKP). OLD ``the tool command lines (AR-8; `knowledge.py` among them as C3-2 gives it) and C3-2's common knowledge line from its one `context.py` constant (P31),`` NEW ``the tool command lines (AR-8; `knowledge.py` and `collect.py path` among them as C3-2 gives them) and C3-2's knowledge block by its one `context.py` function with no stage (C3-2 FREE PATH: the project's and this story's live entries with their `applies`, under the fence, then the common line; L-421PKP, P31),``

b2 C4-1 test. OLD ``the brief holding C3-2's common knowledge line and the `knowledge.py` tool lines byte-equal to the `context.py` constant`` NEW ``the brief holding C3-2's knowledge block (the project's and the story's live entries with their `applies`), the common line and the `knowledge.py` and `collect.py path` tool lines byte-equal to `context.py`'s (C3-2 K17)``

b3 C4-1 Delivers. OLD ``the agent-led path, taken when no route row fits the request or the host profile is missing`` NEW ``the agent-led path: with `--follows`, the fallback launch of a flow the harness cannot launch, the agent walking its stages and checks itself (W-403JGZ, W-523PKP); with none, an optional record a free request's agent may open (rows, a permission or stop through `ask.py`, a report; the request itself needs no `run_stage.py` call, C3-2 FREE PATH, W-521PKP); taken when no route row fits the request (no `--follows`) or the host profile is missing``

b4 C4-1 notice. OLD ``at the story's first start;`` NEW ``at the story's first start when `--follows` names a route (a flow walked without its launcher, W-403JGZ); a record with no `--follows` (a free request's) tells her nothing of the kind;``

b5 C4-1 edges. OLD ``a request no route fits -> `--route none` (the agent-led path), never a refusal;`` NEW ``a request in chat stays a free request unless its goal and scope match a whole flow: the agent works from `context.py --free` (C3-2 FREE PATH), opening a record by `--route none` with no `--follows` only if it wants one; never a refusal;``

b6 C4-1 K6. OLD ``one `notice` telling it to the person,`` NEW ``one `notice` telling it to the person when `--follows` names a route (none with no `--follows`),``

b7 C4-1 project differs. OLD ``no route fits, or no host profile whose `launch` point is PROVED (a harness with none gets one assembled and probed at the profile step, C4-13) -> `--route none`, never a refusal;`` NEW ``a request whose goal and scope match no whole flow -> a free request (C3-2 FREE PATH; a record by `--route none` only when its agent wants one); a chosen flow with no route row, or no host profile whose `launch` point is PROVED (a harness with none gets one assembled and probed at the profile step, C4-13) -> its agent-led path (`--route none --follows <route>`, A19), never a refusal;``

b8 C4-1 plain line (F8). OLD ``after your last outward write run `exit_check.py --story <id> --stage report --when exit` again (with no `--follows` and no stage list all the same), so X5 reads the new rows,`` NEW ``after your last outward write run `exit_check.py --story <id> --outward` (X5 alone, no stage rule, with or without `--follows`: C3-3), so X5 reads the new rows,``

b9 C4-1 K6. OLD ``then X5 by `exit_check.py --stage report`, no stage list too, and one message of the states)`` NEW ``then X5 by `exit_check.py --outward` (C3-3 K21), with or without a stage list, and one message of the states)``

a1 part4-2 A19 the starts. OLD ```start --route none` when no route, host profile or capability fits.`` NEW ```start --route none --follows <route>` when a route fits but no host profile, proven launch or capability does (the flow's fallback launch, W-523PKP); with no `--follows` when a free request's agent wants a record; a free request itself needs no start: `factory context --free` (C3-2 FREE PATH).``

a2 A19 K1. OLD ``every start C4-1 names and the Live decisions duties`` NEW ``every start C4-1 names, the free request's `factory context --free` (C3-2 FREE PATH) and the Live decisions duties``

a3 A11 frame line (r2 finding 3). OLD ``except one file kind: the hook registration fragment, which `host_adapter.py register --write` writes into the profile's `registration_place` after the person's one yes,`` NEW ``except two file kinds, both written by `host_adapter.py register --write`, each after the person's one yes for its place: the hook registration fragment into the profile's `registration_place`, and the factory's one entry line into its `entry_place` (C4-13 ENTRY; W-521PKP),``

e1 part3b C4-5 profile, after `command_root`. OLD ``absent: the event's working folder, none).`` NEW ``absent: the event's working folder, none); `entry_place` (the file the harness's agent reads at every session start, where `register` puts the entry line, C4-13 ENTRY; claude-code `CLAUDE.md`; absent or `unknown: <tried>`: the line printed for her to place).``

e2 C4-13 ASSEMBLE. OLD ``registration_form` (`own_file` | `json_merge`),`` NEW ``registration_form` (`own_file` | `json_merge`), `entry_place` (C4-5; W-521PKP),``

e3 C4-13 REGISTER. OLD ``the next step's probe rewrites it without the mark. `leave` -> floors.`` NEW: OLD + `` ENTRY (W-521PKP; forge/specs/20261212-free-path-blocks-spec.md): the profile's `entry_place` is asked the same way, once per place, whatever the hook points' state: `hook_registration.<entry_place>` absent -> ONE question as above, "write the factory's entry line into <place>, the file your harness's agent reads at every session start here?", `write` (cost: one line, about 0.5 KB, in every session's start load here; a place under a product root named as above) or `leave` (cost: an agent meets the craft pages and project knowledge only when told to follow START.md or run `factory context --free`; not asked again); `write` -> `register --write` puts it; `entry_place` absent or `unknown` -> line and place shown once, as `register --print` does.``

e4 C4-13 register. OLD ``hooks plan section 14), and the place.`` NEW ``hooks plan section 14), and the place; and the entry line (`craft-pages.yaml` `common.entry_line`, `<package>` as the stored package path, C4-15) at `entry_place`, written in form `line`: each of the two written only when its own place's `hook_registration.<place>` holds her `write`, the other skipped and named in the output; the one line ending `(light-factory entry)` replaced in place, else appended, the rest byte-kept, an absent file created.``

e5 C4-13 project differs. OLD ``registration place and form -> the harness's`` NEW ``registration place and form, and the entry line's place `entry_place` (ENTRY) -> the harness's``

e6 C4-13 keys. OLD ``an assembled profile with no `turn_unit` -> loads, its `launch` events carry `unknown: not in profile`, nothing refused.`` NEW: OLD + `` K12 ENTRY: shipped claude-code, `hook_registration.CLAUDE.md` absent -> one question naming `CLAUDE.md`; `write` -> one line ending `(light-factory entry)` appended, the rest byte-kept, `<package>` the stored package path; a second `--write` after an upgrade -> that line replaced, no second line; no `CLAUDE.md` -> created holding the line; `leave` -> no write, not asked again; `entry_place: unknown: <tried>` -> the line and place printed, nothing written; the line's command run from the project root prints `context.py --free` (C3-2 K17); hooks `write`, entry `leave` -> the fragment written, no entry line.``

e7 C4-13 register (r2 finding 3). OLD ``the one factory write to a harness config (A11).`` NEW ``one of the two factory writes to harness-read files (A11; the other the entry line above).``

e8 C4-13 test (r2 finding 5). OLD ``loads} (K11) | hooks plan section 3, owner 24.11, W-408JGZ,`` NEW ``loads} (K11), entry {one question, appended, replaced after an upgrade, file created, `leave`, `unknown` printed, per-place write} (K12) | hooks plan section 3, owner 24.11, W-408JGZ, W-521PKP,``

g1 C4-9 Delivers, two places. OLD ``(sets A, B, D, E, G, H: path globs`` NEW ``(sets A, B, D, E, G, H and P, the path lines `collect/paths/*` mode `copy` (W-522PKP): path globs``; OLD ``exit 0, 1, 2. `collect.py`: loads`` NEW ``exit 0, 1, 2; (6) PATH LINE (W-522PKP; forge/specs/20261212-free-path-blocks-spec.md): `python factory/tools/collect.py path [--story <id>]`, called by the agent at the end of any path (asked by the pointer's `path_line`, C3-2), reads on stdin one JSON object whose `steps` list holds, in the order taken, `action` (an `actions` id of `craft-pages.yaml`, its text as the pointer prints it, or `other: <a short action name>`), `read` (ids or paths of the pages read, maybe empty) and `gap` (absent, or one of `no_page`, `partial`, `not_found`, `file_missing`, `fact_missing`, `permission_missing`, `tool`: the pointer's `path_line` says each); no task text, address, account or product detail belongs in it (`pack`'s summary shows it to her before she sends it); it writes one file `<work_root>/collect/paths/<UTC stamp>-<n>.json` (created exclusively, `n` from 1 on a clash; its one writer) holding the steps by id, `factory_version` (the executable's version line, C1-8), `at`, `story`, `stage`, `group`, `kind` from the launch env, else `--story`, else null; an action or page it cannot resolve -> refused naming it, door "an `actions` id or its text, or `other: <words>`; a page id or path of `craft-pages.yaml`", nothing written; no steps -> refused, door "name at least one step"; exit 0, 1, 2. `collect.py`: loads``

g2 C4-9 keys. OLD ``K13 a `<stamp>-template_missing.txt` under `collect/words/` -> packed with her words, no set row (the never-content list keeps `collect/words/*` taken).`` NEW: OLD + `` K14 PATH LINE: `collect.py path` with three steps (`write-test` read `test-code`; `other: check screen reader labels` gap `no_page`; the text "write a bug report" read `factory/craft/bug.md` gap `partial`) -> one file under `collect/paths/`, steps in order by id, `factory_version`, the launch env's story or null; two calls in one second -> two files; an unknown action or page -> refused naming it, nothing written; a `gap` off its list -> refused naming the list; no steps -> refused; `pack` -> each path file copied and redacted (a URL in `other:` words (C4-9's host class) -> its token); no `collect/paths/` (an older release) -> packed without, summary `paths: none`.``

g3 C4-9 edges. OLD ``- edges: no story yet -> passport and words only, summary says so;`` NEW ``- edges: no story yet -> passport, words and path lines only, summary says so; an older release, no `collect/paths/` -> summary `paths: none`;``

g4 C4-9 test. OLD ``a `<stamp>-template_missing.txt` packed with her words, no set row | K13;`` NEW: OLD + `` path line {three steps by id, two in one second, unknown action or page, no steps, packed and redacted, no folder} | K14, W-522PKP;``

g5 C4-9 forge side, a new line before owns. OLD ``- owns: C:/QAFactory/forge2-repo/factory/skills/collect/SKILL.md,`` NEW: this line, then that line unchanged on the next line: ``- forge side (W-522PKP; not factory code: its own node on L-422PKP): one reading of several projects' packs ranks, per release, the paths (ordered `action` lists) and each action's gaps by kind, `other:` names verbatim, repeats and distinct projects (passport `project_id`) counted apart, distinct projects first; an id unknown to that release's index counted under its own id, never merged or dropped; no path files -> `no path lines`; a project that sent no pack is never read as a project without problems; it decides nothing: frequency alone never fixes a flow; a new page, a pointer fix (`not_found`) or a new flow is the Lead's and the owner's decision after testers read the cases (P32).``

g6 C4-9 readers. OLD ```<work_root>/collect/words/` -- `collect.py pack`, written by `ask.py answer`,`` NEW: ```<work_root>/collect/paths/` (new) -- `collect.py pack` and the forge-side reading, written by `collect.py path` alone; `` then OLD.

## E. Acceptance keys (witness, N3)

td-1/witness.py: `present` case-insensitive, `gone` exact, `absent_re` regex. The part3, part3b and part4-2 keys moved verbatim from the parent's E, then the r2 keys.

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
"present": ["then the index's `path_line` (c2-1; w-522pkp)", "- free path (p32, w-521pkp, w-523pkp; l-421pkp", "`applicable()` with no stage and no story", "k17 free path: `context.py --free`", "} (k17) | w-521pkp, l-421pkp;", "`applicable [--stage <s>] [--story <id>]`", "an agent on a free request or on the agent-led path", "| --doc-presence | --outward` (", "k12; `--outward` in place of `--stage`", "k21 outward (w-523pkp)", "} (k21) | w-523pkp;", "with a launch env (`factory_kind` set)", "a launch env -> refused with its door, no context printed", "`collect.py path` for the path line", "k13 no stage (c3-2 free path)", "no `--stage` (k13, c3-2 free path)"],
"gone": ["the agent-led brief (C4-1), one printer", "`applicable --stage <s> --story <id>` -> live entries", "`open`, C4-1; K12);"]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
"present": ["knowledge block by its one `context.py` function", "`context.py`'s (c3-2 k17)", "the fallback launch of a flow the harness cannot", "a route (a flow walked without its launcher", "a request in chat stays a free request unless its goal and scope match a whole flow", "(none with no `--follows`)", "a free request (c3-2 free path;", "`entry_place` (the file the harness's agent reads", "`entry_place` (c4-5; w-521pkp)", "the profile's `entry_place` is asked", "written in form `line`", "the entry line's place `entry_place` (entry)", "k12 entry: shipped claude-code", "(6) path line (w-522pkp;", "sets a, b, d, e, g, h and p", "k14 path line:", "`file_missing`, `fact_missing`, `permission_missing`, `tool`", "passport, words and path lines only", "} | k14, w-522pkp;", "- forge side (w-522pkp;", "never read as a project without problems", "frequency alone never fixes a flow", "`<work_root>/collect/paths/` (new)", "`exit_check.py --story <id> --outward` (x5 alone", "`exit_check.py --outward` (c3-3 k21)", "about 0.5 kb, in every session's start load here", "each of the two written only when its own place's", "hooks `write`, entry `leave` -> the fragment written, no entry line", "one of the two factory writes to harness-read files", "entry {one question, appended", "} (k12) | hooks plan section 3, owner 24.11, w-408jgz, w-521pkp,", "a url in `other:` words (c4-9's host class)"],
"gone": ["--stage report --when exit` again", "X5 by `exit_check.py --stage report`", "common knowledge line from its one `context.py` constant", "brief holding C3-2's common knowledge line", "the agent-led path, taken when", "a request no route fits -> `--route none`", "no route fits, or no host profile", "passport and words only", "the one factory write to a harness config (A11)."]
},
"forge/specs/20261125-forge2-light-factory-spec-part4-2.md": {
"present": ["`start --route none --follows <route>` when a route fits", "the free request's `factory context --free` (c3-2 free path) and the live decisions duties", "except two file kinds, both written by `host_adapter.py register --write`"],
"gone": ["`start --route none` when no route, host profile or capability fits.", "except one file kind: the hook registration fragment"]
}
}
```

## Reading trail

The parent r1 pairs and E read whole (t-10177PKP), moved verbatim, then the r2 fixes by Edit. New OLDs grepped once at HEAD: p5 (part3 1), k3 (part3 1), a3 (part4-2 1), e7, e8 (part3b 1 each). Not run (no shell): wc -c, git, witness.
