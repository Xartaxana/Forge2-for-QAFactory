# Second pass over two external kits: what the forge and the factory take from them

Date 26.12.2026, the Architect, session 02d564ff. The owner linked two repositories and asked whether each is worth adding.
First pass: their README files and file lists. Second pass, this file: the spots that looked useful, read at the source.
Nothing from either repository was downloaded to disk or run; every file was read through the GitHub API.

## What was read

`githubnext/pdd-kit` at commit 74543c6415e8 (26.12.2026), a research prototype created 09.12.2026:

- `README.md` whole; `packages/core/docs/proof-backends.md` (the first 9,000 bytes: the backend table, the commands, the files it adds);
- `packages/core/docs/spec-quality.md` (the first 9,000 bytes: mutants, survivors, the quality bars, the review by another model family);
- `packages/core/src/backends/gobra-kit/pin-data.ts`, `gobra-kit/pins.ts`, `gobra/support.ts`, `gobra/gobra-run.ts`, `gobra/unit.ts`
  (how Gobra is pinned, started and asked whether it takes a package).

`shade-familiar/sabotage-finder` at commit 363a8eb8f660 (25.12.2026), created 24.12.2026, one author, 10 commits:

- `README.md` (the first 14,000 bytes); `skills/sabotage-finder/SKILL.md` (the first 7,000 bytes);
- `references/claims-audit.md` whole; `references/taxonomy.md`, classes 8 to 11; `references/domains.md`, the security and data sections;
- the five scripts under `scripts/` by a pattern search only (imports, network modules, process launches, file writes):
  standard library only, no network module found, git started with its protocols switched off, writes only to `--output`.
  The control of that search: the same pattern matched `subprocess` in four of the five files.

## Not taken, and why

- pdd-kit as a whole. The forge's tools are Python, for which it has no backend (such a unit stays "trusted, with tests").
  The factory is Go, where its backend is Gobra, "for self-contained Go packages"; whether Gobra takes the factory's packages
  is being measured: `measure/runs/20261226-gobra-probe/`. Its installer adds skills to every agent on the machine.
- sabotage-finder as a skill or a CI gate. Half of its classes are about marketing copy; three flag what this repository does on
  the owner's word (a gate that stops without leave, a list against injected instructions, a test that pins a rule's wording);
  it reads an agent-written rule as unrequested unless git names a person, and here the owner's word stands in
  `forge/owner-words.yaml`, which it does not know. Its `claims.py` reads the owner's session logs and quotes them.
- Go fuzzing of pure gate verdicts: already here, the `go-fuzz` row of `forge/ci-jobs.json`.

## Corrected the same day: what the repository already holds

The six ideas below were named useful after reading the two kits, and before reading our own pages. The owner then said
to build all of them now (W-846YTF), and the first look at where each would be built showed:

- Items 1, 2 and 6 are already in the factory's craft pages, in a stronger form, so their records are dropped
  (L-679YTF, L-683YTF, L-684YTF): `factory/craft/report.md` keeps apart proven ("a test green and shown to catch a
  failure"), reviewed only and not proven, and lists an unconfirmed assumption under not proven; `check-selection.md`
  says "Think in mutations ... a check no such change turns red is weak" and gives the plan critic its self-check lines;
  `test-code.md` has the critic probe every new or changed test with a planted wrong value and names masking as a fail.
- Item 5 is mostly held by other means: the main checkout's hooks refuse `reset --hard`, `clean` and the like, `words.py`
  keeps the owner's words verbatim, an `accept` stores its witness. What is left of it (L-682YTF): `retro.py` names the
  destructive commands a session ran where the hooks do not reach, in a linked worktree.
- Items 3 and 4 are new here (`memory.py find` on TLA, race, another vendor, Codex critic: no earlier decision; the control
  query "exam" returned records). Records L-680YTF and L-681YTF.
- The Gobra measurement is done: 0 of 17 packages taken, `measure/runs/20261226-gobra-probe/README.md`.

## Taken, as ideas (the owner's word of 26.12.2026: take everything named as useful)

Each is a work-list record of kind `idea`; none is designed yet, and none brings code from either repository.

1. **How each conclusion of a report is known.** pdd-kit's report separates Proven, Tested, Trusted and Not applicable
   (README, "Read the report"). For the factory's report: checked by a run, read without a run, taken on trust with the
   assumption named, outside this story.
2. **The check plan is attacked.** pdd-kit changes one place of a spec or of the code and asks whether any check fails;
   a change no check fails on is a survivor, "something nothing checks", and an independent agent looks for a case where
   the proof passes and the behaviour is wrong (spec-quality.md; README, "Test the spec"). For the factory: the critic of
   stage 3 names plausible defects and the planned check that catches each; a defect with no check is a gap in the plan.
3. **A TLA+ model of the parallel-writers protocol.** pdd-kit models "a protocol between several actors" in TLA+ and ties
   the model to the code by tests (proof-backends.md). The forge has one such protocol: id issue under the journal lock,
   take and take-over, one writer per store, the merge driver.
4. **A check by another vendor's model.** Both kits demand it: pdd-kit for every survivor claimed equivalent ("a reviewer
   on another model family"), sabotage-finder as its first rule ("never audit your own work"). Here every role of one host
   is bound to one vendor (`.claude/agents/`, `.codex/agents/`), and `forge/COORDINATOR.md` has no such rule (searched for
   codex, another family, other vendor, second model, cross-family: one hit, the host-bindings line, which is the control).
5. **Said against done, from the session's own log.** claims-audit.md, sections 1, 2, 4 and 6: every reported number worked
   out again from the raw log; the person's words beside the record they became (flipped, narrowed, padded, never saved);
   the destructive commands a session ran that git keeps no trace of; planned, started, finished, failed, skipped against
   what the person was told. For `retro.py`.
6. **The signs of a faked or weakened check.** taxonomy.md classes 8 and 9 with their false positives; domains.md "a scanner
   that skips a check and reports the target as clean", "rows lost in a join and never counted". For the factory critic's
   craft page on autotests and runs.
