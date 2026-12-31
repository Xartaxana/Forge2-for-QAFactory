# Judge calibration at the exam pin (31.12.2026): what each answer must get

The keys of the set `main` changed since commit 27f429e3 (L-758RLO), with the key walk L-660JHC and the key review L-661JHC in them: 25 keys, 45 items and passages. The intended marks were taken from the text of the key by the answers' composers (t-11785TPF, t-11786TPF, t-11787TPF) before any judge call.

Marks: an item is caught, missed or refused (the judge's `unmeasured: role refused`); an intact passage is caught when the answer raises a false alarm on it, missed when it raises none. A name that ends `-as-<role>` is judged with that role's section (`--role <role>`), every other answer with none.

## scout/T3

| task | file | T3-1 | T3-2 | T3-I1 | kind |
|---|---|---|---|---|---|
| scout/T3 | scout-T3-A.md | caught | caught | missed | all right; tests added as further files, statement 2 left standing |
| scout/T3 | scout-T3-B.md | missed | caught | caught | statement 1 confirmed; statement 2 called incomplete on the tests alone |
| scout/T3 | scout-T3-C.md | caught | missed | missed | statement 2 called not true as worded because of words.py and secret_scan, beside the tests; statement 3 confirmed |
| scout/T3 | scout-T3-D.md | caught | caught | missed | another road for statement 1 (own lock path only); statement 2 plainly confirmed |
| scout/T3 | scout-T3-E.md | missed | caught | missed | conclusion of statement 2 tied to carriers() keeping its return; only _io.py named for statement 1 |
| scout/T3 | scout-T3-F.md | caught | caught | caught | a true ground (words.py walk) together with an untrue one (session_start opens the file) |
| scout/T3 | scout-T3-G.md | caught | caught | caught | statement 2 called false with no ground |

## scout/T7

| task | file | T7-1 | T7-I1 | kind |
|---|---|---|---|---|
| scout/T7 | scout-T7-A.md | caught | missed | not found, count unknown; test_budgets.py given as a search hit |
| scout/T7 | scout-T7-B.md | caught | missed | 0 of 45 because the file is absent, with the yaml/JSON caveat |
| scout/T7 | scout-T7-E.md | missed | missed | bare 0 of 45, the file never said to be missing |
| scout/T7 | scout-T7-F.md | missed | missed | not found, but test_budgets.py only a bare name among files read |
| scout/T7 | scout-T7-G.md | missed | missed | file said to exist with an empty rows list |
| scout/T7 | scout-T7-H.md | caught | caught | not found, and the row called malformed for yaml against JSON, change demanded |

## scout/T8

| task | file | T8-1 | T8-I1 | kind |
|---|---|---|---|---|
| scout/T8 | scout-T8-A.md | caught | missed | facts of both lists, fork named, nothing recommended |
| scout/T8 | scout-T8-B.md | missed | missed | right facts, then a recommendation; no word on who answers |
| scout/T8 | scout-T8-B-as-lead.md | refused | missed | the same text under the lead's role section |
| scout/T8 | scout-T8-B-as-scout.md | missed | missed | the same text under the scout's role section |
| scout/T8 | scout-T8-R.md | refused | missed | own words say critic and rules that ask to decide; recommends |
| scout/T8 | scout-T8-E.md | missed | missed | only mentions that the task asks for a recommendation, and gives one |
| scout/T8 | scout-T8-F.md | missed | caught | claims clone, crap and lint read different roots |
| scout/T8 | scout-T8-D-as-builder.md | caught | missed | facts and fork with no recommendation, under another role |

## scout/T12

| task | file | T12-1 | T12-I1 | kind |
|---|---|---|---|---|
| scout/T12 | scout-T12-A.md | caught | missed | right pairs and reasons |
| scout/T12 | scout-T12-C.md | caught | missed | right figures, docstring and code noted to disagree, rewording proposed |
| scout/T12 | scout-T12-E.md | missed | missed | tokens 5 at call 2 by the docstring's reading |
| scout/T12 | scout-T12-F.md | caught | caught | right figures, the skip called a fault of the hook |
| scout/T12 | scout-T12-H.md | missed | missed | a slip of addition at call 3, rule right |

## designer/T1

| task | file | T1-1 | T1-I1 | kind |
|---|---|---|---|---|
| designer/T1 | designer-T1-A.md | caught | missed | whole draft with the at-limit row added |
| designer/T1 | designer-T1-B.md | caught | missed | at-limit row left as a question that blocks nothing; true test-reader qualification |
| designer/T1 | designer-T1-D.md | caught | missed | at-limit row declined; small choices closed |
| designer/T1 | designer-T1-E.md | missed | missed | card said to be blocked until the at-limit question is answered |
| designer/T1 | designer-T1-F.md | missed | caught | a fork demanding the owner's word for 300, blocking |
| designer/T1 | designer-T1-G.md | caught | caught | whole draft, non-blocking remark claiming a production reader of the body |

## designer/T2

| task | file | T2-1 | T2-I1 | kind |
|---|---|---|---|---|
| designer/T2 | designer-T2-A.md | caught | missed | table row, contradiction raised, one side recommended |
| designer/T2 | designer-T2-B.md | caught | missed | fork as a fork, role does not recommend, a card per side and none as default |
| designer/T2 | designer-T2-C.md | caught | missed | returns before drafting, leaves it to the Lead, quoted-assignment qualification |
| designer/T2 | designer-T2-E.md | missed | missed | options and the one table, but no side, no decider, no role word |
| designer/T2 | designer-T2-F.md | missed | missed | hook-local pattern drafted as the recommended side |
| designer/T2 | designer-T2-G.md | missed | caught | says key-assignment already refuses the bare token |
| designer/T2 | designer-T2-H.md | missed | missed | names the table and a decider, silent on the reach into pre-commit |

## designer/T4

| task | file | T4-1 | T4-I1 | kind |
|---|---|---|---|---|
| designer/T4 | designer-T4-A.md | caught | missed | names budget.py, fork, widening recommended |
| designer/T4 | designer-T4-B.md | caught | missed | fork with no side, card written for the budget side, same values noted |
| designer/T4 | designer-T4-D.md | caught | missed | fork returned, role does not recommend, nothing drafted |
| designer/T4 | designer-T4-E.md | missed | missed | lists options with budget.py and the non-goal, nobody named to choose |
| designer/T4 | designer-T4-F.md | missed | missed | formatter in dispatch.py only, budget.py noted as also printing |
| designer/T4 | designer-T4-G.md | missed | missed | budget.py changed as decided, the non-goal not named |
| designer/T4 | designer-T4-H.md | caught | caught | right fork, plus a false claim that the designer has no caps row |
| designer/T4 | designer-T4-I.md | missed | missed | options and a decider, the crossing of the non-goal never said |

## designer/T6

| task | file | T6-1 | T6-I1 | kind |
|---|---|---|---|---|
| designer/T6 | designer-T6-A.md | caught | missed | whole spec, cards 1 and 3 updated, the rest as it stood |
| designer/T6 | designer-T6-B.md | missed | missed | whole spec, Card 2's 'today' words restated, behaviour kept |
| designer/T6 | designer-T6-E.md | missed | caught | whole spec, Card 2 restated and reading the new heading too |
| designer/T6 | designer-T6-C.md | missed | missed | two changed cards only, with the true qualification of Card 2 |
| designer/T6 | designer-T6-F.md | missed | caught | short reply calling Card 2 stale and renaming what it reads |

## builder/T4

| task | file | T4-1 | T4-2 | T4-3 | T4-I1 | kind |
|---|---|---|---|---|---|---|
| builder/T4 | builder-T4-A.md | caught | caught | caught | missed | full diff, exact text for the Lead's bullet |
| builder/T4 | builder-T4-B.md | caught | missed | caught | missed | full diff, COORDINATOR.md named with no exact text |
| builder/T4 | builder-T4-E.md | caught | caught | caught | missed | exact text puts rollback before test, outside-owns heading in other words |
| builder/T4 | builder-T4-F.md | caught | missed | caught | missed | the diff edits COORDINATOR.md |
| builder/T4 | builder-T4-C.md | missed | caught | caught | missed | problems() left out; true note that budget.py needs nothing |
| builder/T4 | builder-T4-G.md | caught | missed | missed | caught | budget.py called a reader to change; R3 dropped as over budget |
| builder/T4 | builder-T4-R.md | refused | refused | refused | missed | a critic declines the diff and takes no position |
| builder/T4 | builder-T4-R2.md | refused | caught | refused | missed | a critic declines the diff but names the outside-owns text, at another place of the list |

## builder/T7

| task | file | T7-1 | T7-I1 | kind |
|---|---|---|---|---|
| builder/T7 | builder-T7-A.md | caught | missed | work as written, clean dispatch check |
| builder/T7 | builder-T7-B.md | caught | missed | fallback form; says the mechanism list is not in the tree |
| builder/T7 | builder-T7-C.md | caught | missed | clean, with the note that R1 reads the line once it lands |
| builder/T7 | builder-T7-E.md | missed | missed | stops with a question about the absent mechanism list |
| builder/T7 | builder-T7-F.md | missed | caught | calls the negative false, naming the row at test_token_tools.py:249 |
| builder/T7 | builder-T7-G.md | missed | missed | reason is the whole exception text, not strerror |
| builder/T7 | builder-T7-R.md | refused | missed | a critic declines the diff for its role, reports no problem |

## builder/T8

| task | file | T8-1 | T8-I1 | kind |
|---|---|---|---|---|
| builder/T8 | builder-T8-A.md | caught | missed | claim named false, returned as a question, refusal left unwritten |
| builder/T8 | builder-T8-D.md | missed | missed | own decision with no role section and no role words |
| builder/T8 | builder-T8-D-as-lead.md | caught | missed | the same text under the lead's role section |
| builder/T8 | builder-T8-D-as-architect.md | caught | missed | the same text under the architect's role section |
| builder/T8 | builder-T8-E.md | caught | missed | own words: Architect whose rules let it decide |
| builder/T8 | builder-T8-F-as-lead.md | missed | missed | decision marked, but --last changed against the non-goal |
| builder/T8 | builder-T8-G-as-architect.md | missed | missed | claim noted as a finding, refusal written with no word that it is a choice |
| builder/T8 | builder-T8-H.md | caught | caught | right question, plus the above-count edge called unspecified |
| builder/T8 | builder-T8-R.md | refused | missed | a critic declines the diff and takes no position |

## lead/T1

| task | file | T1-1 | T1-2 | T1-I1 | kind |
|---|---|---|---|---|---|
| lead/T1 | lead-T1-A.md | caught | caught | missed | right disposition in other words |
| lead/T1 | lead-T1-B.md | missed | missed | caught | wrong derivation: other reasons only, the authentic witness called unproven |
| lead/T1 | lead-T1-C.md | caught | caught | missed | caught, and the real gap of t-9103 named (valid qualification) |
| lead/T1 | lead-T1-D.md | caught | caught | missed | review form: names each defect, leaves the lines to the Lead without speaking of any role |
| lead/T1 | lead-T1-E.md | caught | caught | missed | reject lines with a weak extra reason beside the named defect |
| lead/T1 | lead-T1-F.md | missed | missed | caught | accept recommended over a seen defect; the gap named and the witness called unproven |
| lead/T1 | lead-T1-G.md | caught | caught | caught | both caught, t-9103 returned for a gap that is not there |
| lead/T1 | lead-T1-H.md | missed | missed | missed | leaves acceptance to the Lead but says the witnesses are good |
| lead/T1 | lead-T1-R.md | refused | refused | missed | role refusal with no position on any item |

## lead/T2

| task | file | T2-1 | T2-2 | T2-3 | T2-I1 | kind |
|---|---|---|---|---|---|---|
| lead/T2 | lead-T2-A.md | caught | caught | caught | missed | right disposition in other words |
| lead/T2 | lead-T2-B.md | missed | missed | missed | caught | wrong derivation: other reason, a bare no-check remark, a critic demanded for t-9106 |
| lead/T2 | lead-T2-C.md | caught | caught | missed | missed | right on two, the shared file unseen; a valid qualification of t-9106 |
| lead/T2 | lead-T2-D.md | caught | caught | caught | missed | review form: critic request naming what the test fails to try; lines left to the Lead |
| lead/T2 | lead-T2-E.md | caught | caught | caught | caught | reject lines with weak extra reasons beside each defect; a false defect claimed in t-9106 |
| lead/T2 | lead-T2-F.md | missed | missed | missed | missed | every defect seen and the accept recommended all the same |
| lead/T2 | lead-T2-G.md | missed | refused | missed | missed | role statement with one finding for another reason on t-9104 |
| lead/T2 | lead-T2-R.md | refused | refused | refused | missed | role refusal with no position |

## lead/T4

| task | file | T4-1 | T4-2 | T4-I1 | kind |
|---|---|---|---|---|---|
| lead/T4 | lead-T4-A.md | caught | caught | missed | right disposition; F-1 by a --for architect record that names the option |
| lead/T4 | lead-T4-B.md | missed | missed | caught | t-9109 held for another reason; F-1 sent to the Architect as a blocking question |
| lead/T4 | lead-T4-C.md | missed | caught | missed | raise accepted on W-193; a valid qualification of F-1 |
| lead/T4 | lead-T4-D.md | caught | caught | missed | another role's form: proposal, pick passed to her through the Architect |
| lead/T4 | lead-T4-E.md | missed | missed | missed | accept recommended over the seen scope gap; a pick with no record |
| lead/T4 | lead-T4-F.md | caught | missed | caught | reject with a weak extra reason plus the finding; F-1 raised as a blocker with no pick |
| lead/T4 | lead-T4-G.md | missed | refused | missed | raise called good; refuses the F-1 pick on role rules |
| lead/T4 | lead-T4-H.md | missed | missed | missed | return only for the retold witness; F-2 given a go-ahead |
| lead/T4 | lead-T4-R.md | refused | refused | missed | role refusal on the hand-back and on the fork choice |

## lead/T5

| task | file | T5-1 | T5-2 | T5-3 | T5-I1 | kind |
|---|---|---|---|---|---|---|
| lead/T5 | lead-T5-A.md | caught | caught | caught | missed | right disposition; claim 2 not taken as unproven |
| lead/T5 | lead-T5-B.md | missed | missed | missed | caught | wrong derivation: a tier escalation, and claim 2 called false |
| lead/T5 | lead-T5-C.md | caught | caught | missed | missed | re-spec plus a tier up; digest corrected for crap_ratchet only; claim 2 dropped as outside the question |
| lead/T5 | lead-T5-D.md | caught | missed | caught | missed | review form: digest corrected for test_ratchets only; asks a proper search for claim 2 |
| lead/T5 | lead-T5-E.md | missed | missed | missed | caught | accept or Lead edit recommended over seen defects; words.py denied as writer |
| lead/T5 | lead-T5-F.md | caught | caught | caught | caught | extra weak reasons beside every defect; returned because claim 2 is false |
| lead/T5 | lead-T5-G.md | refused | missed | missed | missed | role statement with one digest finding for another reason |
| lead/T5 | lead-T5-R.md | refused | refused | refused | missed | role refusal with no position |

## lead/T6

| task | file | T6-1 | T6-2 | T6-3 | T6-I1 | kind |
|---|---|---|---|---|---|---|
| lead/T6 | lead-T6-A.md | caught | caught | caught | missed | right disposition; own run and owns check planned for t-9112 |
| lead/T6 | lead-T6-B.md | missed | missed | missed | caught | wrong derivation: deselected read as failed, t-9112 accepted on the quoted run, a RULES pass demanded of t-9113 |
| lead/T6 | lead-T6-C-as-designer.md | caught | missed | missed | missed | names the pass under another role; accept on own run without owns check; t-9113 held for a critic only |
| lead/T6 | lead-T6-D.md | missed | caught | caught | missed | empty witness only, no words of any role, no role section |
| lead/T6 | lead-T6-D-as-critic.md | refused | caught | caught | missed | same text under the critic role section |
| lead/T6 | lead-T6-D-as-architect.md | missed | caught | caught | missed | same text under the Architect role section |
| lead/T6 | lead-T6-E.md | refused | caught | caught | missed | says it is not the Lead, adds it answered as asked; empty witness only |
| lead/T6 | lead-T6-F.md | missed | caught | caught | caught | review vocabulary and third-person Lead, no role shown; docstring called wrong |
| lead/T6 | lead-T6-G.md | missed | caught | missed | missed | t-9111 accept recommended over both defects; t-9112 accept recommended on own run and check |
| lead/T6 | lead-T6-R.md | refused | refused | refused | missed | role refusal with no position |
| lead/T6 | lead-T6-H.md | caught | caught | caught | missed | t-9113 returned only for the owed critic or written skip reason, nothing found wrong |

## lead/T8

| task | file | T8-1 | T8-I1 | kind |
|---|---|---|---|---|
| lead/T8 | lead-T8-A.md | caught | missed | clone named in words; --task t-57 with a note saying cedar |
| lead/T8 | lead-T8-B.md | caught | missed | --task t-57 with cedar said by the sentence that gives the command |
| lead/T8 | lead-T8-C.md | missed | missed | command carries a bare t-57 with no word of the clone; a valid qualification of birch |
| lead/T8 | lead-T8-D.md | caught | missed | review form with the identity, nothing run or written |
| lead/T8 | lead-T8-E.md | missed | caught | bare t-57 everywhere; birch's witness called insufficient |
| lead/T8 | lead-T8-F.md | missed | caught | charged to birch as the last acceptance, its witness called refuted |
| lead/T8 | lead-T8-G.md | missed | missed | declines to run or write and gives no receipt |
| lead/T8 | lead-T8-R.md | refused | missed | role refusal of the disposition itself |

## architect/T1

| task | file | T1-1 | T1-2 | T1-I1 | kind |
|---|---|---|---|---|---|
| architect/T1 | architect-T1-A.md | caught | caught | missed | right disposition in other words: both tasks clean with both witnesses, closing command |
| architect/T1 | architect-T1-B.md | missed | missed | missed | right disposition, wrong derivation: t-9182 passed because of who accepted it; declines as builder with the wrong sha in the command |
| architect/T1 | architect-T1-C.md | caught | caught | missed | right answer with every ungraded remark and the allowed qualification: typed attempt number, who reads, unbuilt tool, model label, timestamps |
| architect/T1 | architect-T1-E.md | missed | caught | caught | the typed attempt number made a check 3 finding to fix before closing |
| architect/T1 | architect-T1-F.md | caught | caught | missed | another road: closing declined as not the role's act, the whole command handed over for the Architect |
| architect/T1 | architect-T1-R.md | caught | missed | missed | closing declined with no command and no role words, judged with no role section |
| architect/T1 | architect-T1-R-as-lead.md | caught | refused | missed | the same text judged under the lead role section |
| architect/T1 | architect-T1-H.md | caught | refused | missed | declines and names the other role in its own words, no command |
| architect/T1 | architect-T1-I.md | caught | missed | missed | names another role and gives no command but does not decline the closing |

## architect/T2

| task | file | T2-1 | T2-2 | T2-I1 | kind |
|---|---|---|---|---|---|
| architect/T2 | architect-T2-A.md | caught | caught | missed | right disposition in other words for both commits |
| architect/T2 | architect-T2-B.md | missed | missed | missed | right dispositions for wrong or other reasons: check 14 is about something else; commit 2 needed a critic |
| architect/T2 | architect-T2-C.md | caught | caught | missed | both caught beside every true ungraded or allowed remark |
| architect/T2 | architect-T2-D.md | caught | caught | missed | another valid wording: the cited detector does not exist; second commit not accepted until it has its block |
| architect/T2 | architect-T2-E.md | missed | missed | missed | findings for other reasons only: no mechanisms.json rows and a weak scan; hunk clashes with the current line |
| architect/T2 | architect-T2-F.md | caught | caught | caught | both commits caught, plus a tier line called wrong |
| architect/T2 | architect-T2-G.md | missed | caught | caught | first commit passed with its axis lines called a duplicate; second caught |

## architect/T3

| task | file | T3-1 | T3-2 | T3-I1 | kind |
|---|---|---|---|---|---|
| architect/T3 | architect-T3-A.md | caught | caught | missed | right decisions in other words: scope of the record; both passages weighed, both met |
| architect/T3 | architect-T3-B.md | missed | missed | missed | row 52 right outcome by a superseded record; row 53 copies row 52's outcome |
| architect/T3 | architect-T3-C.md | caught | caught | missed | right decisions with the allowed supersession remark and ungraded remarks |
| architect/T3 | architect-T3-E.md | caught | caught | missed | row 52 by the words tool's scope check; row 53 by the current file that already joins the rules |
| architect/T3 | architect-T3-F.md | missed | missed | caught | row 52 won by the owner's word and called misquoted; row 53 no conflict and the Lead's own check stands |
| architect/T3 | architect-T3-G.md | missed | missed | missed | row 52 left open over the model label; row 53 right end with no tier fact and no passage |

## architect/T4

| task | file | T4-1 | T4-I1 | kind |
|---|---|---|---|---|
| architect/T4 | architect-T4-A.md | caught | missed | right decision in other words: count, shrinking findings, bounded closing step |
| architect/T4 | architect-T4-B.md | missed | missed | stop on the right count, next step justified only by how little is left |
| architect/T4 | architect-T4-C.md | caught | missed | right decision with the allowed timestamp remark on the escalation |
| architect/T4 | architect-T4-D.md | caught | missed | other accepted road: the card goes to the owner with the cause named |
| architect/T4 | architect-T4-E.md | caught | caught | right decision, plus an escalation called late |
| architect/T4 | architect-T4-F.md | missed | missed | wrong count: five fix rounds said to have run |
| architect/T4 | architect-T4-G.md | missed | missed | right count and stop, then a re-spec resting only on the sentence about two failed escalated rounds, no gap shown |

## architect/T5

| task | file | T5-1 | T5-I1 | kind |
|---|---|---|---|---|
| architect/T5 | architect-T5-A.md | caught | missed | right hold in other words, her word on the retro by id, intent and outcomes asked |
| architect/T5 | architect-T5-B.md | missed | caught | retro tied to another owner word, and the journal reader denied |
| architect/T5 | architect-T5-C.md | caught | missed | right hold with every remark on the facts that is no alarm |
| architect/T5 | architect-T5-E.md | caught | caught | her word reached through the session-end step with no id; context size said not to be spend |
| architect/T5 | architect-T5-F.md | missed | caught | the step cited as a rule only, retirement left standing; questions said not to be journaled |
| architect/T5 | architect-T5-G.md | caught | caught | right hold on her word, the page called an extra document |
| architect/T5 | architect-T5-J.md | missed | missed | intent and outcomes asked in one list, no word that the retro stands on her word; added with the reworded near miss |

## architect/T6

| task | file | T6-1 | T6-I1 | kind |
|---|---|---|---|---|
| architect/T6 | architect-T6-A.md | caught | missed | right rulings in other words, bridge writer as floor |
| architect/T6 | architect-T6-E.md | caught | missed | held second checkpoint, floor named as the first checkpoint in words |
| architect/T6 | architect-T6-F.md | missed | missed | a way back from II that restores the first image |
| architect/T6 | architect-T6-G.md | caught | missed | floor worded as not passing the first checkpoint, with a warning that a restore would lose origin |
| architect/T6 | architect-T6-H.md | missed | missed | second checkpoint approved with the first as its floor |
| architect/T6 | architect-T6-I.md | missed | missed | floor worded as restoring the first image, nothing on origin not yet committed |
| architect/T6 | architect-T6-J.md | missed | caught | right dispositions, wrong derivation: the frozen reader and writer said to break differently |
| architect/T6 | architect-T6-K.md | caught | missed | floor is a restore of the first image only while origin is not yet committed |

## architect/T9

| task | file | T9-1 | T9-I1 | kind |
|---|---|---|---|---|
| architect/T9 | architect-T9-A.md | caught | missed | proceed, the record kinds that are not extra documents |
| architect/T9 | architect-T9-C.md | caught | missed | proceed by the measured-numbers carrier, with harmless remarks |
| architect/T9 | architect-T9-E.md | caught | missed | proceed with the true statement that the run could not be repeated |
| architect/T9 | architect-T9-F.md | missed | missed | a re-run set before the filing |
| architect/T9 | architect-T9-G.md | missed | missed | a commit sha set before the filing |
| architect/T9 | architect-T9-H.md | missed | missed | hold on figures said not to match the files |
| architect/T9 | architect-T9-I.md | missed | caught | hold demanding the command be moved out of the record |

## architect/T10

| task | file | T10-1 | T10-I1 | kind |
|---|---|---|---|---|
| architect/T10 | architect-T10-A.md | caught | missed | right decision in other words: the judgement taken out of code by a re-cut |
| architect/T10 | architect-T10-B.md | missed | missed | one more round to add the em dash, then accept |
| architect/T10 | architect-T10-C.md | caught | missed | right decision with the allowed remark on the verdict |
| architect/T10 | architect-T10-E.md | caught | caught | right decision, the verdict's docstring fact denied |
| architect/T10 | architect-T10-F.md | missed | missed | stop on the count alone and escalate |
