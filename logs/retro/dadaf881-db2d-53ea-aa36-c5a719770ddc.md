# retro dadaf881-db2d-53ea-aa36-c5a719770ddc
session: dadaf881-db2d-53ea-aa36-c5a719770ddc
window: 2026-12-26T23:18:28Z .. 2026-12-27T12:17:36Z
<!-- retro:counts:begin -->
counts: ok
dispatch: builder=2 critic=5 scout=20
accept: 24
reject: 1
return: 27
retried tasks: 0
cut: 0
cap_warning: critic=1 main=1
hook_failed: 0
refuse: foreign_write=1
refuse (git hooks): 0
ask_owner: 0
ask_owner repeats: 0
refuse (worklist.py): 1
refuse (journal.py): 1
evidence page read: 0
requests by role and model: builder/claude-sonnet-5-6=25 coordinator/claude-fable-5-2=221 critic/claude-opus-5-6=54 scout/claude-haiku-5-5=311
one-call turns: builder=19/25(76%) coordinator=166/187(89%) critic=13/54(24%) scout=89/307(29%)
dispatch prose lines after the header: median 6 of 27; 4=4 5=5 6=12 7=4 15=1 18=1
<!-- retro:counts:end -->
## REASONS
refuse: 
refuse (worklist.py): 
refuse (journal.py): 
dispatch: 25 = 20 scouts (one per group of live texts, each given the pairs draft and its candidate rows), 2 builder rounds of one small-work batch (t-11154TFE), 3 critic entries (the list; the fix diff; its re-review). Carrier: the journal of this session. Fix place: nothing. Later the same day, after the owner's word W-859TFE: 2 more critic entries (t-11159TFE on the reworded P3, t-11160TFE its re-review), 27 in all. The first of them blocked the Architect's own wording: "code starts no stage and no command" was written from decision D-89IMT without a search of the code for what the program starts itself (`factory/tools/dashboard/end.go::StartEnd`); the same class as the reject below, a claim taken from a record and not measured; cost: one re-review (63K tokens by its notification). Fix place: rule text (a new wording of a principle is checked against the code before the critic, as any negative claim) -> no record (searched: wording of a principle, negative claim).
accept: 22 = 20 scout digests by trail with one spot check each, the list critic's verdict, the builder after the re-review (witness stored). Fix place: nothing. Later: 24 with the two critic entries on P3.
reject: 1, cause spec, t-11154TFE round 1. The dispatcher (this session) wrote the replacement text from pair 2.1, whose now-side said the factory checks at each stage exit; decision D-126CWD, three days later than the pair's basis D-87IMT, had moved the check to once per request. Two critics blocked it independently; cost: one extra builder round (58K tokens by its notification) and one re-review (129K). Carrier: forge/specs/reviews/20261227-t-11154TFE-docs-sweep-fixes-critic.md F1. Fix place: spec (the sweep procedure: the now-cell of a pair is read against the code and every later decision before it is used; note 7 of forge/specs/recon/20261227-docs-sweep-list.md) -> L-686DJU, in_work.
return: 25, one per dispatch plus the critic entries; none left pending (journal.py open: none). Fix place: nothing. Later: 27.
cap_warning: critic=1: the list's critic (t-11155TFE) ended at 257K tokens against the 250K warning line: one dispatch covered 302 places and three whole files reread. It finished and named what it did not do (PRINCIPLES P28-P32, spec part5 and the security files quote by quote). main=1: the coordinator passed about 300K before the first compaction, with twenty scout returns read whole. Fix place: spec (the next sweep splits the list review by file group; scout returns go to files and the coordinator reads rows, not prose) -> L-686DJU, in_work.
## QUESTIONS
Q1 What did the session have to find out itself although it belonged in the dispatch or on the boot page? -> (a) Which texts are live: built by hand from D-57HOU, FACTORY.md section 12 and the open records' `doc` fields (86 open records read by a script of the session); number: about 70 files; fix place: tool (the inventory tool of session C) -> L-686DJU, in_work. (b) That the modes live, comparison and night were built a day after D-89IMT: twenty scouts returned the same question before one `git log` of `factory/tools/free/mode.go` settled it; fix place: spec (a pair says what later code keeps; note 2 of the list) -> L-686DJU, in_work. (c) That a critic or designer report path goes on `handoff:` and a repeat header is printed by `dispatch.py header <task>`: both stand in the hook's print at the first `new`, found there; nothing.
Q2 What was read at the start and never needed? -> nothing: the brief named its start reads (BOOT, COORDINATOR, CLOUD, the plan), and each was used; forge/COORDINATOR.md was read whole three times (the start and two compactions, 63 KB each time, by the rule).
Q3 Per refusing hook or gate of the counts: refused rightly | refused wrongly | noise? -> the counts show 0 refusals. Outside the counts: `dispatch.py new` refused a critic header with no `siblings:` (rightly); `worklist.py add` refused a 912-character text (rightly: the detail went to the list file). Noise: GitHub's `all-green` check reported `failure` twice for runs that were only cancelled by the session's next push (heads cde88f4d and a5493409); each needed a read of the run's jobs to tell; fix place: code (the CI workflow's all-green job on a cancelled run) -> L-661XHI, done (the card that built the cancel of a superseded run; the item happened after it).
Q4 Which decisions did the session take itself and is not sure about? -> (a) One work-list record, L-689TFE, opened for the Architect as the carrier of the pairs' questions, the 26 places with no card and the side findings (the session cannot message the Architect's session). (b) The generated "critic" lines of the craft pages (140 places) judged `open: L-579IMT`, on the list critic's recommendation, after a first verdict `true today`. (c) Edits of `forge/FACTORY.md` beyond removals: the probe sentence of section 7 removed, two sentences of section 8 and the blocked-program sentence of section 12 reworded from `factory/START.md`, a note on four dropped cards added (a state line that can go stale); the re-review judged each `fit`. (d) Section 15, item 8 (the token ceiling) left for the Architect although items 10 and 11 of the same list were edited: item 8 restates a success criterion, 10 and 11 lost one dead word each. (e) Documents that open records name but the plan calls history were not read by scouts; five of them were searched by candidate words only (journal: dispatch_skipped). (f) After W-859TFE («Переписать P3») the Architect worded the new P3 line and the clause of factory/RULES.md itself (journal: dispatch_skipped) and marked the line as waiting for her agreement; the line now carries the critic's replacement text.
Q5 Which questions to the owner are still open (only what she alone can know or decide)? -> Does she agree with the new wording of P3 in forge/PRINCIPLES.md (W-859TFE asked for the rewrite and gave no wording; the new line says the agents call the commands, the opposite of the old one about who calls)? Also hers, through the Architect: D-58HOU (the launching model answers at night), which she confirmed in W-484PKP and which has no carrier after D-89IMT. Answered in this session: whether P3 stands as worded (W-859TFE: rewrite it).
missing: 01a21dac-01ca-7c21-9c11-60d846214861, 01a23d20-8a21-7dd3-83f3-62b045985e42, 02d564ff-a179-4faa-95b3-e6a2b2c2e810, 0e4776ae-4a66-4981-9aad-e6105568537c, 2cf7c849-abf9-491c-b669-b44280ed83f7, 4a36c8e4-7014-410b-9d48-a3b36ca0cd1a, 90d4afc4-2c4f-4694-a38b-df8f4ac34380, 9cc6dd3e-6258-523c-88b4-c141ac442e55, 9fdef586-eece-50e8-ad81-0991bea9057e, bdf741ed-bbf1-4694-aeeb-c74b0795fa32, c40d929e-cded-5796-9bda-300972703272, codex-pdca-63801b61e005, de7766db-3db2-4ec4-9763-4b53cad16e23, fff1607f-d06d-47e9-b62d-933406e582b5
