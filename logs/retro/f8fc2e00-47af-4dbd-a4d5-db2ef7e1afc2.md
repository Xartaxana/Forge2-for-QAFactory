# retro f8fc2e00-47af-4dbd-a4d5-db2ef7e1afc2
session: f8fc2e00-47af-4dbd-a4d5-db2ef7e1afc2
window: 2026-12-30T14:19:56Z .. 2027-01-01T14:32:58Z
<!-- retro:counts:begin -->
counts: ok
dispatch: critic=8 scout=16
accept: 25
reject: 0
return: 24
retried tasks: 0
cut: 0
cap_warning: main=2
hook_failed: 0
refuse: foreign_write=1
refuse (git hooks): pre-push=3
ask_owner: 34
ask_owner repeats: 11
refuse (worklist.py): 5
refuse (words.py): 2
refuse (store tools, compound): 2
evidence page read: 1
destructive commands: 2
requests by role and model: coordinator/claude-fable-5-2=1050 critic/claude-opus-5-6=71 other/claude-haiku-5-5=21 scout/claude-haiku-5-5=378 scout/claude-sonnet-5-6=72
one-call turns: coordinator=650/917(71%) critic=31/71(44%) other=19/20(95%) scout=199/446(45%)
dispatch prose lines after the header: median 3 of 23; 2=1 3=11 4=3 8=2 9=1 10=1 11=2 14=1 15=1
Agent calls with no header: 2
  destructive: main: C:/QAFactory/forge2-repo: git branch -D w/a39-land-20270101
  destructive: main: C:/QAFactory/forge2-repo: git branch -D w/arch-close-20270101
<!-- retro:counts:end -->
## REASONS
destructive commands: 
dispatch: 16 scouts read the unprocessed retro files and the logs of cloud sessions, so that their text stayed out of the Architect's context; 8 critics read rule and role texts (the brief templates, the cloud start, the price rules) and, on 01.01.2027, three rounds of the wording of forge/BOOT.md and the project's principles (t-11835EIN, t-11837EIN, t-11841EIN). Lead-class building went to cloud Lead sessions, which the counts do not see. Fix place: nothing.
accept: 25: each scout digest by its trail and one checked claim, each critic verdict with its fixes put in; the first review of the BOOT wording was a blocker (my own sentence about the report gate claimed a check no code makes), its fix round went to a fresh critic. Fix place: nothing.
return: 24 against 25 accepts: which task has an accept and no return line is not known after four compactions (not measured). Fix place: nothing.
cap_warning: 2, both on 30.12.2026 at about 305K and 350K tokens of the main context: the session ran three days on one chat and was compacted four times; each compaction cost a re-read of forge/COORDINATOR.md and the snapshot before the next commit. Fix place: nothing (a coordinator session is closed sooner).
refuse: 1 of foreign_write, 30.12.2026: a compound command whose first part was a cd, which would have run in the main checkout had the cd failed; rewritten with &&. Fix place: nothing.
refuse (git hooks): 3 of pre-push, two on the branch of pull request 479 and one at the close, on the records branch: the work-list check was red because decision D-189EIN names card L-770EIN and the card had no note of the same change; the full local check after the record would have shown it, and it was not run while a neighbour's paid run held the computer. First: rule-cuts, 12 reworded sentences with no `rule-reworded:` line in a commit message. Second: words, three tails named W-1035EIN, a record that stood only in local main while the branch was cut from origin. Cost: two extra commits and pushes, about 8 minutes of checks each. Fix place: rule text or tool (a branch cut from origin cannot cite a record made the same hour; the door, naming the word by its date, is printed only after the refusal) -> no record.
ask_owner: 34 over three days: the owner was often away or on Remote Control, and the Architect's queue held many of her decisions (A39 alone: 9). Fix place: nothing.
ask_owner repeats: 11: a question stayed in the closing message of each later turn until she answered, because on Remote Control she sees no next-step box; each repeat is one question carried over, not a new one. Fix place: nothing.
refuse (worklist.py): 4 over the session; the add of record L-770EIN was refused for an unknown topic, a text over 500 characters and an unknown feature. Whether that was one refusal or three is not known after the compaction; the tool's help says a refusal names every form problem at once (L-458WAS). A fifth, 01.01.2027: `set --note-ru` replaced card L-370JGZ's Russian description with a state line, the tool printed the replaced text and it was put back in the next call; the flag's name does not say that it replaces. Fix place: nothing for the refusals; tool for the replaced description (a word in the help) -> no record.
refuse (words.py): 2: the field `rests_on` given to a record of kind word; it belongs to a decision. Fix place: nothing.
refuse (store tools, compound): 2: a store tool joined with another command in one line; run apart. Which lines: not known after the compactions. Fix place: nothing.
evidence page read: 1, at the fork of how to start a cloud Lead on a named model without the owner. Fix place: nothing.
## QUESTIONS
Q1 What did the session have to find out itself although it belonged in the dispatch or on the boot page? -> (1) How a cloud Lead is started on Opus with nobody at the screen: found by probes, now in forge/CLOUD.md. Fix place: rule text -> fixed in this session (W-998EIN names the road). (2) That the wording of forge/BOOT.md and of the principles still named the old stages and roles after the package changed: found only when the owner asked about the craft pages. Fix place: rule text -> fixed: f6f1d0005. (3) Which sentence of a rule file a push counts as cut: known only from the refusal. Fix place: nothing, the refusal names the line to write.
Q2 What was read at the start and never needed? -> nothing known: after each compaction forge/COORDINATOR.md is re-read whole (149 lines) before the first commit, and on 01.01.2027 two of its sections (Critic gate, Escalation) were not used by the turn that followed. Fix place: nothing.
Q3 Per refusing hook or gate of the counts: refused rightly | refused wrongly | noise? -> foreign_write: rightly. pre-push rule-cuts: rightly. pre-push words: rightly by its rule, and the rule costs a round for every branch that cites a fresh record. worklist.py: rightly, one fault a run. words.py: rightly. An outside one, not in the counts: the host's auto mode refused a comment on a pull request twice; the fact went into a record instead.
Q4 Which decisions did the session take itself and is not sure about? -> (1) D-181EIN to D-186EIN: the word 'steps' on the whole BOOT page, the wording of provision 4, and for card A39 the border 'an act that is not plainly a read counts as a change'. (2) D-188EIN: the texts of card A39 are not edited again before the measuring run, although four fix rounds left two rows longer (part_acts 322 to 564 words, part_lasting 508 to 681). (3) D-189EIN: 'the pull requests that waited for the release' read as 462 and 457 only, and 457 closed instead of merged, since its merge changes no file. The owner then asked why 470 waited and said to merge it (W-1043EIN, D-190EIN): the hold 'after the measuring run' had been the Architect's own. (4) The report to the owner that part_safety 'did not grow' was true only against the branch's earlier state; against main it grew 547 to 750 words. Corrected in chat before the merge and in the pull request's text. Fix place: nothing (a count is compared with main, not with the branch's past).
Q5 Which questions to the owner are still open (only what she alone can know or decide)? -> (1) Card A39, two behaviours the Lead chose: one question before a look at production the request did not ask for; one question before a change on a stand once called production and now called a test stand. (2) The common byte ceiling of the rule files has 2 bytes left (63185 of 63187, forge/tools/size_ratchet.py): the next rule edit needs her raise or a cut. (3) The key edit of L-765BKO waits for her word. (4) The entries of the scheduled tasks that started cloud Leads can be deleted only by her. (5) The measuring run of card A39, owed before release 3.0.0 is published: when, and on which project.
missing: 01a21dac-01ca-7c21-9c11-60d846214861, 01a23d20-8a21-7dd3-83f3-62b045985e42, 01a2405a-4e79-73b2-ab45-c67d37e3a175, 4a36c8e4-7014-410b-9d48-a3b36ca0cd1a, 90d4afc4-2c4f-4694-a38b-df8f4ac34380, 9cc6dd3e-6258-523c-88b4-c141ac442e55, 9e7e945f-2ed2-452d-850f-9165aec76211, 9fdef586-eece-50e8-ad81-0991bea9057e, bdf741ed-bbf1-4694-aeeb-c74b0795fa32, c40d929e-cded-5796-9bda-300972703272, codex-pdca-63801b61e005, fff1607f-d06d-47e9-b62d-933406e582b5
