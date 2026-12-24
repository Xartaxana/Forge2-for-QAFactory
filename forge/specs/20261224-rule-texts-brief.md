# Brief: texts of five rule changes (L-626EVD, L-627EVD, L-629EVD, L-630EVD, first line for L-631EVD)

By the Lead, session 1bb43bad, 24.12.2026. The draft goes to `forge/specs/20261224-rule-texts-draft.md`.

## Intent
Five wording changes in the rule files, drafted as exact replacements so that the Lead applies them by script after a
critic. No rule is dropped (W-188): each is reworded, extended or marked. Every byte is paid at every start, so the
shortest text that keeps the meaning wins.

## Form of the draft
One block per replacement: file, item number, `OLD:` a verbatim piece that stands exactly once in the file, `NEW:` the
text, one line why. Then the `rule-reworded: "<old gist>" -- "<new gist>"` commit lines that `forge/tools/rule_cuts.py`
needs for each reworded sentence (its docstring and `need`, `gist` give the form; `tool:` and `(case: ...)` spans are no
cut), the byte change per file, the forks list, the small choices closed, the trail.
Another builder at the same time moves `carry:`/`rows:` lines and pointer-only `(case: ...)` notes out of these files
(L-628EVD): no OLD piece holds such a line or note; a case note that tells what happened may stand in an OLD piece.

## Items
1. L-630EVD, decision D-90EVD (forge/owner-words.yaml, read whole): forge/COORDINATOR.md, Acceptance, the bullet "A diff
   over about 100 lines ...". The line count stops being a criterion; what replaces it is the decision's text; the written
   skip by an acceptor above the executor's tier stays. Edges: the bullet "The Lead's own acceptance is judged from outside"
   leans on "the roughly 100-line critic threshold" (the decision keeps the sum of small commits as a reading: say of what
   size, now that no threshold exists); forge/calibration.md rows 2 and K9; .claude/skills/session-handoff/SKILL.md, the
   line on commits over 100 lines; the first Acceptance bullet ("A builder accept with no critic input under its task was
   self-certification") contradicts the decision where a dispatcher-named check covers every edge: settle the wording.
   .claude/agents/critic.md, "a small diff is not grounds to send such a review back": say whether it changes.
2. L-629EVD: one rule in forge/COORDINATOR.md, Cost of a mechanism: where a lesson is written, cheapest form first: the
   tool's own refusal or hint text; a test; a section a tool prints at the moment of the move; a line in a start file only
   when every session needs it. One bullet. Edges: a lesson that is an owner's word (goes to forge/owner-words.yaml anyway);
   a rule that no tool stands on the path of; the No-tails rule and "the rule against recurrence goes on the highest level
   that ties the siblings" (Fix the class) must not contradict it.
3. L-627EVD: every mark `tool: none yet` (list below, 44 places, the skills included as siblings of the class). Each gets
   one of: (a) `discipline; detector: <which>`, the detector an existing thing you verified (a forge/calibration.md row, a
   printed line, a journal count, a critic question); (b) `discipline; no detector` where none exists -- honest, counted,
   and listed for the Lead; (c) the tool now exists: name it (check: `retro.py`, `journal.py`, `dispatch.py`,
   `foreign_write.py`, `carry.py`, `refs.py`, `size_ratchet.py` may already do it); (d) a leak is visible in the journals or
   retros: stays a tool debt, `tool: L-<new>`, listed for the Lead with the evidence. Where the mark's surrounding sentence
   promises code that does not run ("a gate refuses otherwise"), the sentence is made true, meaning kept. The legend in
   CLAUDE.md's head paragraph follows.
4. L-626EVD: .claude/agents/builder.md. The first bullet already asks four answers before any edit (W-256): (a) extend (2)
   or add the least text so that an edge the dispatch is SILENT on (limit, empty or absent input, a conflicting pair) is
   named before code and returned as a question when it needs a decision; the guard "inventing a problem in a correct
   dispatch is as bad" stays; (b) one bullet that names what the critic judges by, so the builder checks it before
   hand-back: the critic's standing questions stand in .claude/agents/critic.md; name them by content in a line or two, no
   copy of the critic's page. The rules_worker ceiling is 50,000 bytes, now 45,861.
5. L-631EVD: forge/COORDINATOR.md, the first paragraph ("Read at every session start by ..."): one phrase saying that at the
   start the file is read up to its last section, Dispatch form, which `dispatch.py new` prints at the move; plan
   forge/specs/20261224-rules-at-the-moment-plan.md, section "Решила сама". The section's own text is not changed by item 5;
   item 3 may touch the marks inside it.

## Facts (the Lead's measurement, 24.12.2026)
- `size_ratchet.py`: rules_worker 45861 of 50000, rules_coordinator 63179 of 63187 (L-628EVD frees about 5,000 more before yours lands).
- Mentions of the 100-line threshold: forge/COORDINATOR.md (2 bullets), forge/calibration.md rows 2 and K9, session-handoff SKILL.md; `grep -rn -i "100 lines\|100-line\|critic threshold"` over forge/*.md, forge/tools, forge/hooks, .claude, CLAUDE.md, .codex.
- forge/tools/dispatch.py SPEC_RULES quotes four pieces of forge/COORDINATOR.md, guarded by the test `test_spec_quotes_stand_in_coordinator`: those pieces stay verbatim.
- Readers of the touched files: forge/specs/20261224-rule-texts-readers.md (`dispatch.py context --all --owns ...`).

## The marks
- forge/COORDINATOR.md | rule "- No tails (W-370): work closes with no more open records than it took..." | mark "...vs closed by a session's rounds, read at calibration; tool: none yet) (case: 08.12.2026, nine bugs taken and three new records opened by t"
- forge/COORDINATOR.md | rule "- A scout digest is accepted by its trail: the acceptor checks that th..." | mark "...al message verbatim to a file under the specs folder (tool: none yet). (case: dev1.jsonl:252 and :274, a false negative and a stale status"
- forge/COORDINATOR.md | rule "- The Lead's own acceptance is judged from outside: the weekly calibra..." | mark "...ness (it reads B18's stored witness; the read itself: tool: none yet) or critic input, that same reading sums the window's small commits ("
- forge/COORDINATOR.md | rule "- A fix round runs in a FRESH worker carrying only the diff and the ve..." | mark "...w: logic or nobase or blocker or unmatched or tier`. (tool: none yet) (case: old rules 1096, 1101, 1102)"
- forge/COORDINATOR.md | rule "- Ranks are read from a delegation config by code. (tool: none yet)..." | mark "...- Ranks are read from a delegation config by code. (tool: none yet)"
- forge/COORDINATOR.md | rule "- A role runs on the active host's bound model and the journal records..." | mark "...ation) before the result counts as that tier's word. (tool: none yet)"
- forge/COORDINATOR.md | rule "- The weekly calibration compares the actual model of Lead sessions (t..." | mark "...scripts) with window coverage by matched line pairs. (tool: none yet)"
- forge/COORDINATOR.md | rule "- Questions go up, work goes on. To the Architect, as a work-list reco..." | mark "...urnaled as an `escalated` line `architect: <reason>` (tool: none yet), a conflict between two rules or between a card and a plan decision,"
- forge/COORDINATOR.md | rule "- Large specs -- a writing dispatch with 3 or more numbered items, or..." | mark "... designer in an independent context (counted by code, tool: none yet; the Lead drafting it anyway is legal ONLY with a `dispatch_skipped` "
- forge/COORDINATOR.md | rule "- An Architect session is the dearest one. At its start, or as soon as..." | mark "...nes under the Architect's model, read at calibration; tool: none yet) (case: owner 02.12.2026, W-301)"
- forge/COORDINATOR.md | rule "- A session that writes in the main checkout not on the Lead's behalf..." | mark "...he main checkout's ahead/behind. (tool: ahead/behind print, none yet) (case: plan S10, B14: six local commits against six pushed in 26 min"
- forge/COORDINATOR.md | rule "- No extra documents: a role rule has one home; a new main document ne..." | mark "...ve one owner and a calibration check covers the rest (tool: none yet). Not an extra document: anything with one task or one moment, and a "
- forge/COORDINATOR.md | rule "- Typed facts: the load-bearing facts of an event are machine-readable..." | mark "...8 `--cause` stores the class as the reject's `cause` field; none yet for attempt, basis and node; `journal.py` checks the agent prefix) (c"
- forge/COORDINATOR.md | rule "- A repeat `dispatch` on an open task is legal only as a critic entry,..." | mark "...naming its handle; on a closed task it is forbidden. (tool: none yet)"
- forge/COORDINATOR.md | rule "- An `accept` line names its acceptor by `--by`, read as a rank agains..." | mark "...journal.py` refuses a missing `--by`; the rank check: tool: none yet)"
- forge/COORDINATOR.md | rule "- New journal lines are validated at one point, the write, by the one..." | mark "...id novelty (the legal repeats of a `dispatch` line). (tool: none yet for these checks in `journal.py`) (case: old rule 1129)"
- forge/COORDINATOR.md | rule "- `ts` is ISO 8601 UTC with a trailing `Z` (`YYYY-MM-DDTHH:MM:SSZ`), t..." | mark "...rge's local time with no zone included) is a defect. (tool: none yet for a line not written by journal.py) (case: old rule 1118, the old f"
- forge/COORDINATOR.md | rule "- Recognition: a mechanism is any change that adds or alters a duty fo..." | mark "... net is found by a recognition audit at calibration. (tool: none yet)"
- forge/COORDINATOR.md | rule "- A commit to a mechanism path (the paths of `forge/tools/dispatch.py:..." | mark "...ation reconciles the tier lines against transcripts. (tool: none yet: a commit-msg gate, B16) (case: old rule 1081)"
- forge/COORDINATOR.md | rule "- A dispatch writing `factory/` code names the card's estimate of nonb..." | mark "...OQ); `factory_code` is measured, no ceiling (W-389). (tool: none yet) (case: W-418JGZ)"
- forge/COORDINATOR.md | rule "- A factory CHANGELOG, once the factory keeps one, is kept as fragment..." | mark "...per change, so parallel writers never edit one file. (tool: none yet) (case: old rule 2055)"
- forge/COORDINATOR.md | rule "- A writing dispatch's `given` manifest is a MARKED declaration: an in..." | mark "...h without the header lines and names what is missing (tool: none yet: `dispatch.py` is a called tool, no hook runs it on a dispatch); unti"
- forge/COORDINATOR.md | rule "- A writing dispatch's `given` manifest is a MARKED declaration: an in..." | mark "...t-skip: <item>[, <item>] -- <reason>` (manifest-skip: tool: none yet). (case: old rules 41, 45)"
- forge/COORDINATOR.md | rule "- Over the designer threshold a dispatch carries `designer:` (the acce..." | mark "... in the role's folder, and a gate refuses otherwise. (tool: none yet) (case: old rules 46, 48, 50)"
- CLAUDE.md | rule "- One verification run after your last edit; its output goes into your..." | mark "...or: the share of one-call turns, read at calibration; tool: none yet). Trim output before it enters your context (a 30-line tail, `Read` w"
- CLAUDE.md | rule "- Write only your dispatch's owns, in your own linked worktree on `w/<..." | mark "... a warning, never a refusal: owner's word 24.11.2026; tool: none yet); you never write accept or reject (forge/COORDINATOR.md Parallel wri"
- CLAUDE.md | rule "- Roll a probe back by a byte copy taken before the corruption and com..." | mark "...function's verdict proves the point: corrupt a copy. (tool: none yet) (case: FR-250, FR-75)"
- .claude/agents/builder.md | rule "- Work strictly to the spec: a gap, ambiguity or contradiction that ca..." | mark "...ing on the coordinator's behalf is a role violation. (tool: none yet)"
- .claude/agents/builder.md | rule "- A spec with no DoD or no manifest is returned to the coordinator as..." | mark "...the coordinator as questions, without starting work. (tool: none yet)"
- .claude/agents/builder.md | rule "- A wait loop with no bound is refused by the gate, which prints the f..." | mark "...amed in your report (old forge docs/RUNBOOK.md 9.8). (tool: none yet)"
- .claude/agents/critic.md | rule "- A critic writes only its one handoff file and returns its verdict th..." | mark "...d roots and foreign trees, not the handoff-only rule: tool: none yet). (case: FH-3021, a reviewer edited product files)"
- .claude/agents/designer.md | rule "- The designer writes nothing but the one draft file at `handoff:`, an..." | mark "...ed the draft comes back as text in the final message (tool: none yet) (case: FH-3021, a reviewer edited product files)."
- .claude/agents/scout.md | rule "- Judgment above your station is forbidden: for a choice, evaluation o..." | mark "...eported as a fork, never closed by a recommendation. (tool: none yet)"
- .claude/agents/scout.md | rule "- A dispatch with no explicit question and no completeness criterion i..." | mark "...r as a clarifying question before the search starts. (tool: none yet)"
- .claude/skills/boot-diet/SKILL.md | rule "- A breach never authorizes a cut: cutting or over-compressing a rule..." | mark "...hat is not loaded every session is silently skipped. (tool: none yet -- size_ratchet.py gates a raise of a ceiling, nothing gates a cut of"
- .claude/skills/boot-diet/SKILL.md | rule "- Confirm every path a trimmed and full pair names still exists: the p..." | mark "...h liveness the `refs` job (B13, not built) will run. (tool: none yet)"
- .claude/skills/boot-diet/SKILL.md | rule "- A section is at most about 40 lines; one table is not a defect. (too..." | mark "...s at most about 40 lines; one table is not a defect. (tool: none yet -- the byte ceilings bound files, not sections)"
- .claude/skills/boot-diet/SKILL.md | rule "- CLAUDE.md imports nothing (no `@` import): an import loads into ever..." | mark "...ules_worker row, so the `size` job would not see it. (tool: none yet)"
- .claude/skills/boot-diet/SKILL.md | rule "- A retelling of a rule outside its home, a section over 50 lines and..." | mark "...nters and contents (the `refs` job, B13, not built). (tool: none yet -- forge/calibration.md row 33(h) is the weekly reading)"
- .claude/skills/session-handoff/SKILL.md | rule "- A session that ends below Lead rank (degradation or mid-tier mode, ...." | mark "... was done below Lead rank and what waits for a Lead. (tool: none yet -- journal.py has no degradation event)"
- .claude/skills/session-handoff/SKILL.md | rule "- The handoff report lists the session's commits over 100 lines (by nu..." | mark "...DINATOR.md, Acceptance; forge/calibration.md row 2). (tool: none yet -- the old informant tools/r3_integration_check.py has no forge 2 twi"
- .claude/skills/session-handoff/SKILL.md | rule "- Every file forge/BOOT.md and the session-start print name still exis..." | mark "...oes not update them breaks the next session's start. (tool: none yet; B13's `refs` job checks keys and card lines, not these paths)"
- .claude/skills/session-handoff/SKILL.md | rule "- The report line is `retro: written <path>` or `retro: skipped -- <re..." | mark "...n>` (a worker session, or a session of a few turns). (tool: none yet -- `retro.py missing` keeps a skipped session listed as missing)"
- .claude/skills/session-handoff/SKILL.md | rule "- A dirty tree or a divergence from origin at the next start means the..." | mark "...nd` and `previous session: no session_end after ...`; tool: none yet for the dirty tree)"
