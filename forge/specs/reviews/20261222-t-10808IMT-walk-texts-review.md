# Review t-10809IMT: walk texts, 5c2e5714

- texts: blocker -- START.md still sends two kinds of harness into a refusal, the `areas` defect stands in the same brief, a checker's page 2 opens with "finish page 1 and end"
- Q1 true on both roads: blocker -- (a), (g) true; (b) F1, F2; (c) F5; (d) F4; (h) F3
- Q2 rules weakened: fit_with_fixes -- (e) weakens nothing; (c) F6; `areas` F3
- Q3 siblings: fit_with_fixes -- F3, F7, F8, F9
- Q4 what (g) lost: fit -- no code reads a "question note"; piece 5 replaces the line anyway (F10)
- one road, factory node, VARIETY: blocker -- F1, F2: a harness no package file names has no setup road
- tests: fit_with_fixes -- only pins moved; F10
- duplication, code quality: fit -- none found: the diff holds no code

failure_class: recon

## Findings

Every replacement is text; none adds logic. Lines are of factory/data/assignments.yaml unless named.

**F1, blocks. START.md:21.** No profile, "go to step 4": `register --print` -> `no active profile; use --profile <id>`, exit 1. Replace "go to step 4." with:
> in step 4 add `--profile <id>` of a listed profile whose print says `command form: default`, and put the entry line into the instructions file your harness reads.

`--profile codex` prints that form. Proposed node (logic, owner: Lead): `register --print` with no profile prints the default form.

**F2, blocks. START.md:23.** Codex: step 2 prints `profile has no launch`; step 3 `grant --answer none` -> `nothing to grant`, exit 1. Begin step 3 with:
> If step 2 printed `profile has no launch`, skip this step: the agent in the chat leads the stages.

**F3, blocks. craft/onboarding.md:26**, handed whole in the same brief, still lists `areas` as "a found key", source `found:<place>`. I wrote that row: `knowledge not written: areas is set only from the person's answer`. Delete "`areas`, " from that list; after "with source `found:<place>`." add:
> `areas` is a key row only from their answer; parts you found yourself are a fact row.

Same class, :89 and :99: after "key a knowledge row of this brief already carries" add " (areas and secret_patterns only from the person's answer)"; :84 names only `areas`, add `secret_patterns`.

**F4, blocks. :104.** On the led and solo roads (and a launch without resume) page 2's file is the whole first brief, the reply, then page 2. A fresh agent reads "finish this one and end with your reply", repeats page 1 and ends; that is recorded as page 2. The old wording ordered no end. Replace after "each whole.":
> This is page 1 of %(of)d: finish it and end with your reply; any next page comes after that. If a later page already stands below, page 1 is done and that page is your work now.

**F5, this round. :94.** `evidence/` is not created at the start, and the executor is never told of it; `work.json` may be missing after one return (a debt, the request goes on). My checker's brief named both; neither existed. Replace "and evidence `%(task)s/evidence/`." with:
> and evidence: the files it names, and `%(task)s/evidence/`. One that is not there was not left: say so and look for yourself.

Executor (:89), after "as the request says": "; when it names no place, under `%(task)s/evidence/`".

**F6, this round. :94.** "you only look" can stop active tries. Replace with:
> you test what came of it on the running product and write none of it

**F7, this round. :284.** "where they have not allowed it yet": with permission in the request's words the executor does not ask, so the person is asked at the stage's end, the source of (e). Checkers and the onboarding get the line too. Replace the clause up to "ask" with:
> If your stage writes test files in the person's product repository and no `allow` answer opened the place (words in the request open none), ask

:381 has the same bare `<n>`: add "; <n> is this question's number".

**F8, this round. :99.** (f) covers questions only. After "where the request keeps evidence" add:
> (where it names no form or place, the defect stands in the answer with the path of its evidence)

**F9, this round. :249** overrides only a brief that says "then end". Replace with "where the brief tells you to end".

**F10, this round. assignments_test.go:90:** "no text changed: ... 842021b's" is now false. Record that (g) replaces F-c (1) of 20261215-pr101-piece4-fix-draft.md.

class completeness: no profile, no launch, profile; led, solo, launched (code only); first and later page; all briefs, prints, command text, `free status`, craft pages.

## Trail

- lead-pkg-3 (START.md, data, craft equal to the head), copied; three projects in scratchpad/t-10809IMT-1: setup steps, onboarding to `done`, a checked request to checker page 2.
- Not run: `grant --answer grant` and the launched road (a real harness launch); read in feed.go, run.go.
- Control: `go test ./tools/rows/ ./tools/free/ -run 'Brief|FreeRow|Golden|Prints|NoFlow|Feed'`: ok, ok. CI 50985860399: success on this head.
- Batteries: not applicable, no record key changes.
- probe: none -- wording only, no new behaviour.
