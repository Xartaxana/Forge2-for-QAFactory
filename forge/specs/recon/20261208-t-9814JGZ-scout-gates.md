SCOUT REPORT t-9814JGZ: gate checks of the light factory after the accepted drafts apply

manifest-skip: DoD -- no shell in this role (Lead runs `python -B forge/tools/refs.py check`). One verification run: none, no shell.

CARRIER KEYS (all under /home/user/Forge2-for-QAFactory/forge/specs/)
- FRAME = 20261125-forge2-light-factory-spec.md: §2c::gate-row, §2a::record, §3::table (base table, 40 rows)
- P3 = 20261125-forge2-light-factory-spec-part3.md::C3-3 (gate table, "when/door"), ::C3-2 (stage table, columns exit/after_critic | critic | stop)
- P4 = 20261125-forge2-light-factory-spec-part4.md::A3 (G6.4), ::A6 (D4); P42 = part4-2.md::A7 (G4.6), ::A8 (G3.5), ::A16 (G5.4); P43 = part4-3.md::A36
- P5 = part5.md::A24 (X1 filter, product beyond); P6 = 20261126-...-part6.md::A26 (X4 at reds, handed places); P8 = 20261126-...-part8.md::A28 (G5.3 widen, handed), ::A30 (G5.2 narrowed, G6.2 identified build, D1 surplus); P10 = 20261126-...-part10.md::A37 (G1.1 source outcomes), ::A34 (G4.5 observed_red)
- SF1 = 20261208-stops-free-words-draft.md (accepted, not applied); OB1 = 20261208-onboarding-card-draft.md (accepted, not applied); OB2 = 20261208-onboarding-extras-draft.md (accepted, not applied); PN2 = 20261208-agent-path-publish-draft.md (accepted, not applied); GK1 = 20261208-gate-rules-knowledge-draft.md (r3, in review); RD1 = 20261208-red-analysis-draft.md (r2, in review); HP1 = 20261208-unknown-harness-profile-draft.md (r3, in review)

COUNT: FRAME 40 rows (X1-X7 7, G1 5, G2 3, G3 6, G4 6, G5 4, G6 5, D1-D3 3, W1 1). Part 4-3 adds five: G3.5, G4.6, G5.4, G6.4, D4 = 45 applied. OB1 adds OB.1 = 46. SF1 adds G1.5 = 47. Ceiling 50 per owner word W-409JGZ as quoted in OB1/SF1 (forge/budgets.json not read).

DEFAULTS FOR EVERY ROW (FRAME 2c): each debt's door also includes the person's word (`passes`, `ask.py`) except D1; `on unknown` values are from FRAME §3. Debtor for a stage-exit rule = the exiting stage (sources, product, plan, tests, reds, report) unless the C3-3 debtor rule names another (G3.1, G3.2 -> plan; G4.2, G6.2 -> tests; shape rules -> the row's stage).

X RULES (run at every exit; FRAME §3)
- X1: each required leave has a row or `empty:`. Debt. Amended P5::A24 (`product` leaves findings kind beyond or nothing_beyond; a goal row never counts).
- X2: three exit answers; "nothing" is a row. Debt. Amended by P6/P8 (A36 text in P43::A36).
- X3: each project file the group's agent changed (VCS-ignored out) and each run referenced. Door: reference in a row. No VCS -> `unknowns` row. Carrier P3::C3-4.
- X4: no stale row among the stage's rows. Debt. Widened P6::A26 (`reds` also: an answer per live handed place) and P8::A28 (handed places).
- X5: nothing outward without a live `permissions` row. Refuse. Door: a permission row via ask.py. PN2 adds `opens: story` (a publish row opened for the story's launches) and a `publish` row for the one delivery launch after G6.P (PN2o, PN2p, PN2jj).
- X6: reason closure (reasons row + attempt); `other` provisional until `reason_verdicts`. Debt. Amended by P43 (A36) and P8 (A28 reason rows).
- X7: each knowledge entry given to the stage has a live row `about: knowledge:<id>` with an outcome. Debt. Outcome `not_applicable` + why closes it. Carrier FRAME §3 X7.

D RULES
- D1: each due document or form present: live `delivery` row (target person) with its file path; at G3, G4, G6 also sha256 equals the critic's `doc_sha256`. After_critic. Door: none (the critic reads the file as it is). P8::A30 D1 reading: a surplus of decision rows only is met with an "over budget" line.
- D2: each requirement in checking or not checking. Exit at `sources` only (later: G3.2). Debt.
- D3: a stop message cites only document/form ids (`ask.py`); a working-file request returns to the performer. Refuse. Door: rewrite the message.

W1: each read and typed-field reader has a producer, each leave a reader. CI red; fix stage row or schema. Adds OB1: `onboarding-topics.yaml` rows read by W1 (`rows.py walk`).

G1 (sources; exit unless noted)
- G1.1: each `sources` row has a `source_outcome` and the fields its `source-outcomes.yaml` row needs (A37). Debt. P10::A37.
- G1.2: understanding recorded. Debt.
- G1.3: questions recorded; critical ones asked. Debt.
- G1.4: each requirement has text and source. Debt.
- G1.5 (SF1, not applied): after_critic at `sources`; predicate `doc_after_rows`: the live `delivery` row of `understanding` has a seq above every live `sources` and `requirements` row whose stage is `sources`; no delivery row -> debt. Door: re-write and re-record the understanding, or a pass. SF1 SF6, SF7.
- D1 at sources (after_critic): see D rules.

G2 (product)
- G2.1: a product run + smoke, or "no environment" with an attempt. Debt.
- G2.2: environment facts in knowledge, or "nothing new". Debt.

G3 (plan)
- G3.1: each requirement has an `expectations` row (kind or `none`). Debt, owed by plan. Kind `person_word` needs the named answer (answered_ref, P4::A4).
- G3.2: each requirement has a check or a reason. Debt, owed by plan.
- G3.3: each check has requirement, level, `rung` (a `levels` row or `other:`), mode, an obligation. Shape debt.
- G3.4: each source has requirements or "none". Debt.
- G3.5 (P42::A8): due at plan exit, predicate `hunks_named`: each hunk of `world.py hunks` named by id in a row; unnamed or unlisted id -> debt; no VCS -> unknown. Debtor plan (leaves diff_hunks).
- G3.C (critic): requirements vs sources; checks meaningful; pyramid; not one-to-one (link ratio advice); checks sharing a mutable resource without isolation in one `check_group`. Finding. SF1 SF31 adds: her word (or a found practice) of no autotests is the plan's given; a pyramid concern against it is a note, not a finding.
- G3.P (stop): test_plan + approve, see stops below.

G4 (tests)
- G4.1: each check/test links a live requirement, including a sourced explicit effect (A23); supplied case with no explicit effect -> reason "no reliable expectation source". Debt (defect).
- G4.2: each planned obligation has an applicable run or tool evidence (build, conditions, stand variant), or a reason (C4-4). Debt. SF1 adds: a check naming a `variant` counts only that variant's runs; reason "not executable here" closes G4.2 and G6.2 (SF17, SF23, SF39).
- G4.3: links whole both ways. Debt.
- G4.4: linter passes on the stage's test files, if key `linter`. `n/a` row without linter. SF1 SF32: `n/a` also when the stage wrote no test file.
- G4.5 (after_critic): each autotest has a probe; each agent-command run has a counted critic re-run (C4-4). Unmet -> critic.py relaunch within F8, else "not proven" in the report. Door named in the row: critic.py (G4.5 only). P8/P10: A34 adds that a probe with method `observed_red` counts as present (judgment by the critic).
- G4.6 (P42::A7): due at tests exit per group; predicate `mock_sourced`: each `sides` entry with reality `substituted` names a mock under a `mock_base` path and an answer source from `mock_answer_sources` or `other: <words>`, and is not the product. Debtor tests (own fields). Debt.
- G4.C (critic): the test checks its claim (probe, P30; rows via record.py); evidence shows it; G4.6 truth (mock lies in the base, every answer sourced, unknown request not success). Not proven. No stop.

G5 (reds; all G5 rows exit at reds)
- G5.1: each red has cause from red-causes.yaml, evidence, actor. Debt. RD1 (in review) widens in place: `root_cause` (or `not established: <why>`) and `tells_apart` present; `product_bug` needs `bug` or `known_bug`; doors name `record.py revise`. RD1 RD11.
- G5.2: a red with cause `test` has a later run; a `product_bug` red is closed only by a green on an identified build, else "not proven" (G6.2). Debt. P8::A30.
- G5.3: each bug row has steps, expectation + source, fact, evidence, repro (or `not repeatable: <why>`), and links to the requirement or check it breaks. Due also at product and tests over their own rows (P8::A28). `no_test` names tool evidence or a source quote. RD1 (in review) adds `manifestations`, `duplicates`, `around`/`around_none`, and `live_ref`/`xref_both_ways`. Debt. Form judged at G5.P and G6.C.
- G5.P (stop): bug_or_not, see stops below.

G6 (report)
- G6.1: D1 for `test_report`; after_critic. Debt.
- G6.2: each requirement has a result per obligation, or a reason (A9 build rule; A30 identified build; SF1 variant rule; `pending` result counts only through the named closer, C4-4). Debt.
- G6.3: no open gate debt (critic findings are report, not debt). After_critic. Door: the doors of each open debt as `exit_check.py` prints them (GK1 GK-P19, in review; the original text was "close the debt or shortfall").
- G6.4 (P4::A3): due at report exit; predicate `late_confirmed`: each late requirement has the person's option: `is_requirement`, or a requirement row `ask.py` wrote from her accepting answer -> met; `not_requirement` on a live row -> debt (door `record.py stale`); `decide_later` or unanswered -> met, printed as `unconfirmed` in provisional. Debtor report.
- G6.C (critic): ask checked; conclusions match evidence; author wording (F13; factory ids as advice). Finding.
- G6.P (stop): before MR and any outward write, see stops below.

STOPS (FRAME §2a `at_stop`; P3 C3-3 stop row; P3 C3-2 stop column)
- G1.P: `understanding` + `approve` at sources. Person sees the understanding with requirements confirmed. Waivable by her standing word (`stops_waived`). SF1 changes it to one stop in two steps: the sources list in chat (form `sources_check`) first, then the understanding with `approve`. A waiver from an answer waives G1.P whole.
- G2.P: `critical` question at product (stage column "critical only"). FRAME §2a says a critical question is a question, not a stop (decision 1), so whether G2.P is waivable is not settled by the text: flagged.
- G3.P: `test_plan` + `approve` at plan. Waivable (`stops_waived`): approved_plan_seq stays null, no mock_base written, the 2e root question is asked; the document still reaches her critic-seen.
- G5.P: `bug_or_not` form at reds; every bug draft awaiting G5.P. Waivable; "empty: no_bugs" closes it when there are no drafts (P3 2a line on at_stop).
- G6.P: `test_report` + `approve` at report. Never waived (D-38, W-374). Person sees the report with facts and the outward `delivery` items; the X5 permission per write is unchanged.
- Waiver rule (FRAME §2a): a stop with a `waived` row in `stops_waived` (source `answer:<qid>` only) is not waited on, but the document still gets its critic read and D1.

CRITICS (FRAME §3, P3 C3-2 critic column: plan, tests, report = craft page; sources, product, reds = none)
- G3.C: requirements vs sources, checks meaningful, pyramid, check_group isolation. Finding -> fix round, else to_report.
- G4.C: each test checks its claim; evidence shows it; G4.6 truth. Not proven if unmet.
- G6.C: ask checked, conclusions match evidence, author wording. Finding.
- G4.5 relaunch of critic.py for unprobed tests (after_critic, not a pass).

PENDING OR DRAFT CHANGES NOT COUNTED ABOVE
- OB1 OB.1 (accepted, not applied): stage `onboard`; each onboarding-topics row has a live `findings` row `about: onboard:<topic>` with outcome and needs; `ask: always` topic asked with question id, or done/not_applicable naming an answer id (knowledge_outcome, C4-12). Debt. Debtor onboard; no critic at onboard.
- SF1 G1.5 (see G1).
- PN2 (accepted, not applied): X5 gets the `opens: story` option on a permission row; G6.P batch kept; deps line changes (PN2ll). X5's door and unknown unchanged.
- OB2 (accepted, not applied): no gate row change found (grep).
- GK1 (in review): G6.3 door (GK-P19); the closed list of door move words in K1 (GK-P10); the line of rules in How checked (GK-P4); `exit_check.py --when exit` run by the performer before return (GK-P6).
- RD1 (in review): G5.1 and G5.3 widened in place, no new row (RD11, RD24, RD29).
- HP1 (in review): no gate row edit found by grep; its frame line reads "frame -- n/a" (per-group table).

Verified tables at the carriers, not re-verified in the live record: no gate was run; the drafts are read as text.

TRAIL
- Glob forge/specs/*.md (listing); Glob pattern forge/specs/*.md
- Read FRAME offset 91 limit 70 (§2 shared contracts), offset 160 limit 62 (§2g and §3)
- Grep FRAME "G[1-6]\b|X[1-7]\b|D[1-3]\b|W1\b" (positive: rows matched)
- Grep P3 "C3-3|G1\.P|G5\.P|G6\.P|G3\.C|G4\.C|G6\.C|G3\.P|G2\.P" (positive: matched C3-3 table)
- Read P3 offset 69 limit 70 (C3-3); Grep P3 "^\| (id|stage|Stage|route)\b.*\|$|^\| (onboard|explore|sources) \|" (stage table header); Grep P3 "^\| (sources|plan|tests|product|reds|report|explore|onboard|run|stage)\b.*\|" (stage rows)
- Grep P5/P6/P8/P43/P10 with the gate-id pattern "\b(X[1-7]|G[1-6]\.[0-9CP]+|G[1-6]\.P|D[1-3]|W1)\b" (amendment rows)
- Grep drafts SF1, OB1, OB2, PN2, GK1, RD1, HP1 with the gate-id pattern (positive: SF1, OB1, PN2, GK1, RD1 hit; HP1 hit only lines on R-rows and doors)
- Grep "G3\.5|G4\.6|G5\.4|G6\.4" in /home/user/Forge2-for-QAFactory/forge/specs (files, then content in P4, P42, P43)
- Read P4 offset 53 limit 22 (A3); Read P42 offset 5 limit 8 (A7); Read GK1 offset 137 limit 15; Read RD1 offset 57 limit 1
- Grep "observed_red" in forge/specs/20261126-*.md (files_with_matches)

Not done
- Not read: the frame §4 card list and §5 traceability; P8 A9 build rule text; P10 A34 full text; the full text of A8 G3.5 beyond its predicate line; the exact D4 predicate and its when beyond the sources column (P4 A6 not read in full; D4 scope beyond sources unverified); the PN2 X5 row (not quoted); the full SF1 G1.P text; all reviews; the stage rows for onboard and explore (OB1 introduces onboard; not read in the stage table).
- Not verified: whether the four accepted drafts are applied to the cards (the Lead says not yet; not checked in the cards); whether forge/budgets.json says 50.
- Conflict noted for the Lead: CLAUDE.md caps a final message at 2,000 characters; this dispatch asks for about 1,800 words. I wrote the full list as the dispatch requires and did not cut it; the Lead decides.
- Flag: G2.P stop vs decision 1 (critical is a question, not a stop); waivability unresolved.
- Flag: G1.P two-step change (SF1) and the 2a waiver rule (only an answer waives; G1.P whole).