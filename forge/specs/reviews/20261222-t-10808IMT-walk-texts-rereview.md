# Re-review t-10810IMT: 5c2e5714..538ae9d7

- texts: blocker -- F1 to F10 are closed; the new checker line, on a returned checker and an answer turn, orders a command that erases the checker's findings (R1)
- Q1 fixes close F1 to F10: fit -- two additions beyond them, both right: the refile command whole, the deep-look rows
- Q2 register: fit_with_fixes -- only "no receipt" reaches the default form; a person who forgot step 2 is misled (R2)
- Q3 the added line: blocker -- right on pages 1 and 2, led and solo; wrong on a return and an answer turn (R1)
- Q4 START.md setup: fit -- Claude Code (grant none), Codex and no profile each get a command to place, no refusal
- one road, factory node, VARIETY: fit -- a harness no file names now has its road
- tests: fit_with_fixes -- R3
- duplication, code quality: fit -- none found: one producer, `saidCommand`; grep `free said --task` over tools/free

failure_class: capability

## Findings

**R1, blocks, small logic. free/next.go:202.** A return and an answer turn stand at the last page, whose reply is already recorded. `writeSaid` replaces a page's block. My walk: page 2 reply "defect found, evidence e1"; gate return; the printed command with the second reply "checks/1.md written as asked"; `1.said.md` lost the defect, and the final's brief reads that file. The launched road records no such second reply (run.go:841, ask.go:552). `next` does not need it either: `needSaid` already passes. Replace the condition:
> `if k > 0 && !returned && r.answers == nil {`

START.md:35, same class: "A checker page's reply goes back" -> "A checker page's first reply goes back (not the one after a return or an answer)". Fix not run.

**R2, this round, text only. adapter.go:588.** Claude Code without step 2: step 4 used to refuse; now it prints plain words instead of `/qa-factory`, and `free start` takes the solo road ("not independently checked") instead of led. Replace `why`:
> no profile is chosen; if factory host_adapter list names your harness, run factory host_adapter probe --profile <id> and print this again

**R3, this round, test only. next_test.go:180.** Mutant `saidCommand(k, 1)` survived: no row reads a later page's command. In TestNextPagesAndSaid keep that turn's `out` and require `--checker 1 --page 2`. For R1, one assertion on a returned checker: no `free said --task`.

class completeness: receipt absent, foreign profile, broken, `{}`, empty; explicit profile known, unknown; page 1, 2, return, answer turn; led, solo; launched by code only.

## Trail

- scratchpad/t-10810IMT-1: lead-pkg-4 copied (data, START.md equal to the head), installed into fresh and copied projects.
- register: no receipt -> default form, rc 0; foreign, broken, `{}`, empty receipt -> refusal with the probe door, rc 1; `--profile nope` -> rc 1; `--name` empty or twice -> rc 2.
- Solo walk: the copy's road row edited from led.
- Not run: `grant --answer grant` (real harness).
- Control, in a clone of the head: free, host_adapter, rows, narrow `-run`: ok, ok, ok.
- probe 1: next.go `saidCommand(k, page)` -> `(k, 1)`, TestNextWalksTheRoute: survived.
- probe 2: invalid (two test names).
- probe 3: adapter.go `!errors.Is(idErr, errNoProfile)` -> `idErr == nil`, TestReceiptDoorsF3F4: killed.
- Batteries: empty, twice run; the rest not applicable, no argument parser changed.
- CI 50989419582: in progress when read, on this head.
