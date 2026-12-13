# Architect answer: cost per ticket spec after its third plan blocker (L-439PKP; L-430PKP)

Session 5c534ac3, 13.12.2026. Judged as a task first (COORDINATOR, Escalation and delegation). Read: the plan v1, the spec r2 whole, the r2 review whole, C4-6 and frame 2f, W-541PKP..W-546PKP, W-552PKP, W-555PKP, the scout map of the old dashboard (forge/specs/recon/20261213-t-10248AMX-old-dashboard-map.md) and, in the old repository (Xartaxana/QAFactory at 8310d668), `qa-factory/scripts/cost_capture.py` header, `task_at`, `activity_binding`, `sticky_activity_binding`, `factory_dashboard.py::task_binding`.

## Decision

The spec r2 is stopped in this form; no r3. L-430PKP goes back to design, inside the idea "carry the old dashboard into the light factory" (owner's words of 13.12.2026), not as a patch on C4-6. The owner's answers stay as they are: W-541PKP, W-542PKP, W-543PKP, W-544PKP, W-546PKP. The outcome W-552PKP approved stays (time by bounds, tokens from a transcript, no readable transcript -> `unmeasured`, a reviewer counted into the request); the means change, so the new scheme returns to the owner for her word before a spec.

## Cause (what was wrong in the statement, not in the rounds)

1. No recon of the old factory's capture. The old factory solved this very problem and its tests name the edges: subagent usage, a resumed agent, the turn that starts an activity, gaps between segments, a missed tail, a session touching several labels (its open B-195). The plan's facts table cites Langfuse and one Claude Code page and nothing of the old `cost_capture.py`. The three reviews then met those same edges one by one: r2 C and D are B-195's class, r2 D is `test_cost_capture_subagent_usage`, the marking turn of m41 is `test_cost_capture_start_turn`.
2. The spec made the agent carry the measurement. The plan priced it at "two journal lines per free request and one per stage change". The spec reached nine mark kinds, three counters, `FACTORY_WORK` beside `FACTORY_STORY` on every command, a refile verb that copies lines between journals, a three-mark join protocol a reviewer must run first and last, about 1.1 KB of constants plus up to 20 story lines in every `--free` text. A forgotten variable gives `unmeasured`, so the figure depends on the agent's discipline. The old capture asks the agent for nothing: it reads the session's transcript whole and assigns every request to the last marker before it, markers being acts the transcript and the journal already hold. That is also the forge's first requirement (no code that hinders the agent).
3. Two tasks in one spec: which ticket a free request belongs to (a product behaviour of the free path, W-542PKP, W-543PKP) and how usage is measured (C4-5, C4-6). Their joint is where the blockers sit: r2 A exists only because a request's lines are copied into the ticket's journal, so a late correction must move copies; r1 N1 was the same road.
4. The base it patches is going away. The 31 pairs edit the C4-6 of 25.11.2026 (the plan's "does not carry the 48 metrics"). The owner's words of 13.12.2026 replace that base.

## Direction for the redesign (for the designer; each line is a recommendation until the goal document is approved)

- Measurement by reading, not by marking: a whole-session read of the transcript, each usage record assigned to the last bound before it; bounds are the factory's own journal lines (`--free` start, path line, stage exit checks, launches). Totals reconcile: session total = main chain + children, both sums shown.
- The transcript is named by the host, not searched for: a host-profile row says where a hook event or the environment names it. The printed-line search of r2 stays as the fallback for a harness that names nothing. A profile row also names the usage form inside a transcript (r2 B); a form not measured on that harness -> `unmeasured`, never 0.
- A reviewer and any child agent are counted through the host profile's "children of a session" form (Claude Code: the sibling subagent files); a harness without it -> those tokens `unmeasured`, named. No join protocol.
- A request's ticket is one attribute, written once and rewritable at any time by one line (`filed under <ticket>`), read at display. Nothing is copied between journals; a correction after the end is the same one line (r2 A gone at the root).
- No work id on later commands: an end closes the open request of its ticket in its transcript; two requests open at once on one ticket in one transcript is named `ambiguous`, never guessed.
- Time: the old capture's capped gaps and measured question waits are the starting point for "how long", apart from wall time.
- Split: (a) the ticket of a free request (C3-2, C4-1) and (b) capture and views (C4-5, C4-6 successor), two specs with one seam: the journal lines (a) writes are the bounds (b) reads.

## What is kept from r2

The NUMBER RULE and `LOCAL-<n>` with its counter; the TICKET block's match line and the one chat line (W-543PKP); `--request` reprint; task U's ticket `U-1` (m47); node N-R's wording idea; the invariants list and the adversarial inputs of the trail file; findings E and F of the r2 review as input to the new draft.
