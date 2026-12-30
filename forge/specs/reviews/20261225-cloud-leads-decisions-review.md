# The Architect's review of what five cloud Leads decided on 24.12.2026

Asked by the owner on 25.12.2026: check, as the Architect, every decision of the cloud Leads that is usually brought to her, and make sure the problems of their retros are fixed. Sources: the decision lists named below, the five retros of 24.12.2026 (`logs/retro/`, sessions 8de61ba2, 810d6a4b, 0d704ee3, bbaf1360, a97e646a), the work list of `main`. "Stands" means: I would have decided the same; her word still undoes it.

## 1. Small forge bugs (record L-644HJZ, `forge/specs/20261224-small-bugs-track-decisions.md`, 11 items)

All eleven stand. Notes:
- Item 4 is hers: the `forge_code` row of `forge/budgets.json` counts `forge/tools` and `forge/hooks` only. The row has no ceiling (measured and printed, never judged, W-226), so adding `forge/board` and `measure/tools` changes one printed number: 13,705 nonblank lines become 18,291 (488 and 4,098 more; counted on `main` at 828687e6 by `git show` of each `.py` file). Nothing turns red and nothing is allowed by it. A change of a row's paths needs a `ratchet-raise:` line, which is why the Lead left it. My recommendation: add both.
- Item 9: git on her computer is 2.56.0, the check needs 2.43.0 (measured). Its tests failed on Windows (17 errors) and were fixed before landing (pull request 192).
- Item 6, record L-641HJZ (`measure/tools/arm.py::transcript_calls`): after the role exam ends, the exam runs on that file.
- Item 10, record L-561LOQ: stays open; the measured gain is about 135 s of runner time and no shorter run.

## 2. Twelve craft pages (record L-641SDF, `forge/specs/20261224-craft-pages-forks.md`, 11 items)

- Items 1 to 6, 9, 10 stand. Item 1 is no departure from W-504PKP (corrected 25.12.2026 after the owner's question: "Я всегда говорила что мы подстраиваемся под проект"): her word sets "a quick look" for a project that answers "do not know" or does not answer, and names no case of a project that already tests a type its own way; the Lead added that case, and such a project keeps its way, by "the project's practice is adopted" (`forge/BOOT.md`, What "light" means). Item 3 on the accessibility page: a law is named as a candidate with its source until the project or the person says it applies, and the page never writes a legal verdict; that answers her word that the page reckons with norms and laws.
- Items 7 and 8 are unfinished work, not decisions: until the draft `forge/specs/20261224-nfr-depth-onboarding-spec.md` is built and measured, no stage sends a plan to the six types and onboarding does not ask the depth; the pages are reached only when a request names the type. Executor: the Lead, after the thin pass of the story flow, on the same stand (record L-409PKP).
- Item 11 is not accepted as it stands: the last round of thirteen wording fixes had no reader. Critic t-11019CWD reads it (25.12.2026); its findings are fixed in the same round.

## 3. The exam track (records L-641JEE, L-642JEE)

- Codex adapter, forks F1 to F10 of `forge/specs/20261224-codex-exam-adapter-spec.md`: all stand. F4 measured on 25.12.2026: with `CODEX_HOME` set to a new folder `codex login status` prints "Not logged in", without it "Logged in using ChatGPT" (codex-cli 0.179.0), so a private home works and needs her one sign-in. F1: the model is asked for by `-m`; what is open is whether Codex's own record names the model that answered or repeats the request; probe P4 decides it with no login.
- Runner fixes, forks F1 to F6 of `forge/specs/20261224-exam-runner-fixes-spec.md`: all stand.
- K1 rebuilt in the cloud, K1-R, the role-neutral judge head, lead/T1 T1-I1: confirmed by the live judge calibration of 25.12.2026 (decision D-94CWD: 20 of 20, 347 of 347 and 436 of 436 marks after seven rulings).

## 4. The story-flow sync (retro bbaf1360, four decisions)

All stand. The merged branch is the base of step 1 of the story flow (pull request 193, CI green).

## 5. Emergency stop, phase 1 (record L-645XKW, `forge/specs/20261224-emergency-stop-lead-decisions.md`)

- K1 to K9 and the cut of the work stand. Pull request 189 landed on 25.12.2026 as d1848f6e: 17 checks green, every node read by a code critic, every fix round read again.
- The foreign task t-10944IMT closed in that session's journal: its work is in `main` (commit f220056f), so the accept stands.
- Size: 896 code lines against an estimate of 340. Each code review carried the audit for duplicates; none was found. It is safety code, which `forge/BOOT.md` allows ("minimum code: gates and security"); the estimate was wrong, not the code. Hers to look at if she wishes.
- Open after it: L-641XKW (the dashboard misreads a ceiling stop), L-643XKW (the person's words at a ceiling; needs a designer's spec). Executor: the Lead.

## 6. Problems the retros name, and who fixes each

A cloud session started on 25.12.2026 ("fixes from the retros of 24.12") carries:
- the refusal "history lost an entry of the base's" gains its door (three sessions, eight refusals);
- `forge/hooks/foreign_write.py` refuses git inside scratch clones (L-642XKW; two retros);
- `git log` without `--no-show-signature` in four tools (L-643HJZ);
- `forge/tools/dispatch.py`: a header printed again by task id, the form's requirements shown before the first attempt, a file held by a task whose work is already in `main`;
- `forge/tools/journal.py`: the note-length refusal names the length;
- rule texts: a critic reads its own replacement text (two retros), the unit of the test-volume rule is the branch (L-644XKW), what the Lead writes when it applies a blocker's fixes itself, one rule for the attribution line;
- a cloud start page and script (shallow clone, Python 3.12, no memory archive, closing a record on a work branch, the work list rides in one pull request);
- L-642HJZ: a merge can revert a change inside an owner-words record.

Not given to it: L-641HJZ (after the exam). Nothing owed: the craft-page brief's class of the first round (the twelve pages are fixed and the brief is not reused), the estimate of the emergency-stop parts.
