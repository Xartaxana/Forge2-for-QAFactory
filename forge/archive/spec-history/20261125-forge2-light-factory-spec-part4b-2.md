# History taken out of 20261125-forge2-light-factory-spec-part4b-2.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## 7. Trail
- r0 read: plan v1.8 lines 911-955, 1032-1222, 1374-1672, 1940-2047; frame whole (370 lines); part 2 whole; part 2b 60-84; part 3 150-184; part 3b 60-79; audit 1-186; `docs/TESTING.md` 36-95, 217-256; `docs/tasks/handoffs/20261125-forge2-recon-owner-words.md` 1-18, 140-162; `ai-packages/qa-factory/design/architecture.md` 160-249.
- r1 read (t-1931): this file whole; verdict `docs/tasks/specs/reviews/t-1928-forge2-part4b-critic.md` whole; plan at 48fc63155 lines 1060-1067, 1600-1849, 2186-2268 and its heading list; part 2 lines 17-26, 60-69, 80-140; part 2b 68-73; part 3 8-17; frame 244-253, 298-303; part 4 18-23 (A1: `cap_warning`, `cut`, context size, the seam with t-1930); `docs/OWNER_PRINCIPLES.md:48-59` (P18 whole); `tools/agent_budget.py:1-70`; `.claude/skills/session-retro/SKILL.md:1-80`; `.claude/skills/session-handoff/SKILL.md:1-50`; audit 176-205.
- Measured by me (Grep/Read): SessionStart `source` with `compact` handled at `C:/QAFactory/forge-repo/tools/session_context.py:1081-1106` and the hook registered at `.claude/settings.json:5-14` (r0); worker caps 250000/400000, main 300000, main step 50000, STOP moves incl. plain git at `tools/agent_budget.py:37-49`, worker key `agent_id` only at `:6-15`, context = input + cache creation + cache read at `:16-17` (r1); the plan's numbered items sit under `###` headings (`### 3.` at plan:1042, item `5.` at plan:1063; Grep `^#+ .*3\.9|^3\.9`: 0 hits, control `^#+ ` on the same file: 40+ hits) -- B1 class 2 is defined on that form; part 2 C2-7 compares "in every fingerprint field but the prompt" (part2b:70) -- B1 uses the same with `source commits`; no `--event` member list anywhere in the spec files (Grep `--event|journal\.py|event \``: only C1-4's "closed list" and part4b hits) -- F12 holds.
- `facts:` used (Lead's, t-1931): HEAD 48fc63155; v1.10 block plan:1628-1702; part 4b 8 cards, 36545 B at r0; frame P18 at spec:63; P18 two sources at `docs/OWNER_PRINCIPLES.md:52-54`; part3:13 unreplaced; C1-4 journal fields part2:109; pre-push runs `ci.py`, secret scan pre-commit (part2:117); `not built` edge part2:130; three old repositories PRIVATE (measured 25.11 21:23); skills `session-handoff`, `session-retro`; audit 4.1 at line 180.
- Estimates (Lead commands): whether a PreCompact hook's output reaches the model (harness docs; nothing rests on it); headless warning channel for F84 (a) (`claude --help`); whether the harness reports a cost figure on the subscription contour (F100: a headless run's JSON output); whether GitHub push protection refuses literal fixture tokens (no fixture holds one either way); B9 tool size and the Lead's minutes; this file's size (r1 exceeds 40000 bytes, allowed by the dispatch: the Lead splits by cards): `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261125-forge2-light-factory-spec-part4b.md`.
- Noticed, not in scope: the owner's 21:13 word "выключи их" (the old forge's nightly CI jobs) has no node in this file (old forge, not forge 2); her 21:13 "Да пуш в новый репозиторий" -- which repository is "new" is open in the plan (plan:2256-2257), B8's first push waits on that and on question 10.


## Fix round r1
- F1: fixed at B1, B3 -- BOOT lines are owner words `(W-<n>)` or plan lines `(plan <id>)`, the state and pointer lines exempt by name, enforced by `words.py check`, a decision never signed as her word.
- F2: fixed at B1 -- read-only tools in both arms, answer cost per arm beside hits, a spread margin in K5 with `no difference`/`worse`, the `without` arm a named commit and `compare`'s one differing field `source commits`.
- F3: fixed at B1, B2 -- answers neutralised and labelled X/Y by lot, the `without` arm's hook prints nothing of BOOT (`FORGE_EVAL_ARM`), `unsure` resolved by a second blind critic, else miss.
- F4: fixed at B4 -- P18 kept whole: the harness figure stays as `harness_cost`, agreement within the rate rounding or a range with a finding; the one-source case returned as fork F100.
- F5: fixed at B4 -- part3:13 replaced and listed in section 5.
- F6: fixed at B4 -- per-agent price in C4-7, per-model tokens or `unmeasured: mixed models`, `--journal` replaced by `--run` over the copied factory journal, C4-7 K3 key-level, `add-rate` the one writer with the append-only job `rates`, `rates_sha` replaced by `rate_rows`.
- F7: fixed at B3 -- record kinds `word` (`W-<n>`, verbatim) and `decision` (`D-<n>`, `decided_by`, `rests_on`), a decision citable but never as her word.
- F8: fixed at B3 -- a mismatch against a `scope_by: lead` record is listed for the owner, red only when she named the scope.
- F9: fixed at B3 -- separate `asked` and `carrier` fields; words accepted at 8192 bytes, refused at 8193.
- F10: fixed at B5, B2 -- call-boundary residual named, stop duty in `CLAUDE.md`, `role:`/`caps:` dispatch lines, role and handoff path read from the dispatch, plain git at cut, main warn step carried, `hook_failed` event, K3 next move, events `cap_warning`/`cut` and the context-size measure shared with A1.
- F11: fixed at B8 -- pre-push and CI row `secrets` scan the whole pushed range, fixtures built at run time, `not_built` a shrink-only named state with `all-green` printing it, exit 3 red on Actions, F88 a pre-push key, old repositories measured private, Order texts written in full.
- F12: fixed at B2 -- the whole closed event list of C1-4 stated once with producers.
- F13: fixed at B6, B7 -- residuals named: the Lead skipping the return before review; a false "unseen: nothing".
- Lead edits after r1 (25.11 ~21:45): B9 accepted by the owner's word and extended by the old retro prompt's questions, the chat list and the raw-material rule; B10 added on the owner's word; F100 (a) decided.

## Forks and small choices, moved after their choices were stated in the cards (pass 3, L-203HOU)

## 3. Forks

Decided by the Lead 25.11 (technical; the owner may cancel; plan v1.9 "Reshila sama"): the recommended option of each, F80-F89; F100 (a) decided by the Lead 25.11 ~21:45 (the label `unchecked -- one source` keeps P18's "one wrong figure is never shown as exact"; the owner may cancel). F88 (a) is itself a question to the owner, asked at phase 0 with the file list; its key is B8 K5.

**F80** (B4; plan 3.12 "в `measure/` и в данных дашборда" vs the same item "the factory writes no money into its documents"): who writes price. (a) One forge tool `measure/tools/price.py`, called by `arm.py collect`; the factory's `dashboard.py` stays display-only -- one price source, factory code never writes money; cost: one small forge tool. (b) `dashboard.py --out --rates` writes price -- factory code then writes money wherever a user points it, breaking the factory rule. Rec (a).

**F81** (B4; CLAUDE.md hygiene 2: the contour is a subscription): what "price" means. (a) The list-price equivalent per model from a dated rate row (`basis: list_price`), recomputable from tokens. (b) A share of the subscription quota -- no carrier measures it. Rec (a).

**F82** (B1, B2; plan 3.9 "внутри бюджета правил"): how BOOT loads and which ceiling holds it. (a) Printed by B2 into the main session (`startup|clear|compact`), counted inside the coordinator's 20480 B with `COORDINATOR.md`; workers get dispatches. (b) Imported by `CLAUDE.md`: every worker launch pays 4 KB; counted in the 12288 B worker budget, so `CLAUDE.md` loses 4 KB of rules. Rec (a); reprinting after compaction is chosen over a bare pointer (audit section 4 row 7: reminders get skipped).

**F83** (B3; `docs/tasks/handoffs/20261125-forge2-recon-owner-words.md:152`: P-lines bind both sides, unlabelled): registry seed. (a) The plan's owner records now; older words (P1-P31, the 24.11 answers) enter when a rule first cites them, scope by the Lead marked `scope_by: lead`, unknown sides `unknown`. (b) All P1-P31 now, mixed scopes asked of the owner -- one long question list. Rec (a).

**F84** (B5; plan 1g item 9 carries the old hook-based cap vs plan 3.5 "blocking hooks only on irreversible and outward"): the mechanism. (a) A launcher process `forge/tools/worker.py` (headless harness, own clock, turn cap by a harness flag; a warning channel into a headless worker is `estimate`) -- workers leave the in-session subagent road, owns change to `forge/tools/worker.py`. (b) A PreToolUse hook as the old forge, spend past a cap counted as irreversible -- cost: per-call overhead (B5 K3 measures it) and the call-boundary residual (B5 edges). (c) Warnings only, the Lead stops -- no hard fence, against the owner's "жёсткие заборы" (said of the factory, plan:1981-1983). Rec (b).

**F85** (B5; plan 1g item 9 names no number): the wall cap at start. (a) 60 minutes per worker launch (warn at 48), replaced by 2x the role's measured p90 after 10 launches of that role (role from the dispatch's `role:` line, B5). (b) None until measured -- no time fence meanwhile. Rec (a).

**F86** (B8; "local step before a merge" vs required checks): merge road. (a) Every branch is pushed; `main` fast-forwards only to a head with `all-green`; local `ci.py` is the early net -- a red `main` is unreachable; cost: a CI wait per merge. (b) Local merge after `ci.py`, push `main`, Actions after -- a red `main` is reachable, and a job not judged on this machine merges unjudged. Rec (a).

**F87** (B8; "checks from day one" vs C1-4, C1-5, C1-6 in phase 1): order. (a) Push `cb9d29e` at creation; C1-6, C1-4, C1-5 move before C0-2 (phase 0: C0-1 -> C1-6 -> C1-4 -> C1-5 placed -> C0-2 ...); no other push before the secret scan and `ci.py` are placed; the first push after placement is range-scanned whole (B8 K3). (b) Order kept; nothing pushed until phase 1 lands -- public but empty for days. (c) Phase 0 pushed unchecked -- a secret could reach a public remote. Rec (a).

**F88** (B8; owner "Всё пожно паблик делать" vs carried third-party material): (a) Before the first push of `measure/` the Lead lists the carried files not written by the owner or the forge (the tracker export `XPANBFLFA-44.xml`, story texts, stand configs with machine paths) and asks once; the answer goes into `remote.json` `measure_cleared`, the pre-push key (B8 K5). (b) Her word covers them; push. Rec (a): a publication is irreversible (P13 class).

**F89** (B1; v1.7's eval vs her word asking for the boot): the eval says `no difference` or `worse`. (a) The page stays (her word), rewritten once and re-measured; the numbers go to the owner. (b) Cut to the pointer line. Rec (a).

**F100** (B4, new in r1; P18 "Равенство из двух независимых источников -- проверка наших расчётов ... одну неверную цифру как точную не показывают" vs a harness that reports no cost figure, which on a subscription contour may happen, `estimate`): the price when only source 1 exists. (a) Printed with `agree: one source` and the label `unchecked -- one source`; a finding only when a whole measuring run has no second source -- the figure is not known wrong, the label keeps it from passing as checked; cost: a run can carry an unchecked price. (b) `price: unmeasured: one source` -- no unchecked figure ever shown; cost: on a harness without a cost figure every price is unmeasured and the forge metric the owner asked for (19:20) disappears. (c) A second forge-side source (e.g. tokens from the harness's own usage report vs the transcript's usage lines) -- two token counts, still one rate: it checks tokens, not the price. Rec (a); the card is written per (a), marked F100; P18 is her word, so the Lead may take it to the owner.

## 4. Small choices closed
- One SessionStart hook for start and post-compaction (`source`); one required check `all-green`; price only from tokens x rate row, the harness figure only as the check source.
- Boot eval: 8 questions, 3 runs per arm, one fresh critic per run, a second blind critic for `unsure`; tools on, read-only (Read, Grep, Glob) in both arms -- the real session can read and the owner's word is about cost, so the without arm's reading is measured as answer cost instead of forbidden; arms as two commits, the env variable `FORGE_EVAL_ARM` hides the absence line (no shell tool in the eval, so the session cannot read its environment).
- Registry ids: `W-<n>` words, `D-<n>` decisions -- the kind is visible in every citation; words limit 8192 bytes (the longest record in plan «Ответы владельца» is under 2 KB, `estimate` from reading 2188-2268).
- Tolerance of the two price sources = the rate rows' written rounding, computed from data, no constant; `rates_sha` dropped (it changes on every legal append), replaced by `rate_rows`.
- Worker caps: context size and wall, no turn cap (80 turns is a factory stage number, t-1925); main warn step 50000 carried; plain git at cut carried (owner's decision v1.10:1692-1693).
- Git-hook journal lines (B9) go to `logs/journal/git-hooks.jsonl` and are matched to a session by time window: git hooks carry no session id.
- Retro file in `logs/retro/` (a record, beside the journal; not under `forge/`, which holds rules).
- Repository name: the Lead's step, in `remote.json`. Registry in YAML, words in their original language.
- Test rows in existing tables (C1-5, C1-4, C0-4 files); one new file `test_words.py` (a new tool with its own door).
