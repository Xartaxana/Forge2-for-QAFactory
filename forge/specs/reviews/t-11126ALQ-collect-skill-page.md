# Critic verdict: t-11126ALQ, card CS2, the skill page qa-collect and its road

t-11126ALQ: fit_with_fixes -- the road works on every host form and the default print keeps its bytes; the page's text leaves three cases without a right move, one name collision is not warned of, and `--command qa-factory` has no test. Blocking: 0; F1 to F7 go in this round, before the merge.

Head 1be6c4a2, base 21a709cf. The pack verb is not in this tree, so nobody has yet followed the page end to end with the real program.

## Verdict lines

- Q1 fit to the spec: fit -- D1 to D7 below; nine lines, `about`, `entry` and both START.md sentences equal the spec, compared by script. The page's defects are the spec's (F1 to F4, class spec)
- Q2 decisions on silent points: fit_with_fixes -- `--name` equal to another command's name: accepted in code (a project may swap names), but START.md must warn (F4). `<request>` in mid-call removed in place: accepted; `/x <request> now` gives `/x  now`, `ask "<request>"` gives `ask ""`, and no shipped row has such a form
- Q3 seams: fit -- one key added after `command_default`, existing keys untouched
- Q4 class completeness: fit_with_fixes -- step 6 serves one version control system (F3)
- Q5 tests: fit_with_fixes -- two mutants killed, one survived (F5); volume under Size
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- one reader of "which command"; grepped `CommandText|CommandName|EntryLine|CommandAbout|command_text|command_name` over Go and Python: no second product reader; the index check repeats one check (F6)
- Q7 CODE QUALITY: fit_with_fixes -- no new function over 60 lines or 3 levels; one comment is now false (F6)
- Q8 hygiene: fit -- the diff holds no CR; no Cyrillic seen in it
- Q9 ratchets: not judged -- no ceiling row in the diff; no CI run of this branch was read
- Q10 architecture: fit_with_fixes -- AR-5 and P31 are kept (host rows unchanged, no harness name in code) but not named in the commit (F7). Producer and reader walked: `more_commands` -> `Common.Command` -> `register`; the default print -> `arm.py::parse_register`
- VARIETY: fit -- an unknown host gets the default form and the print says so; nothing stops
- Q11 role's judgment in code: fit -- code picks a row by name only
- Q12 one road: fit_with_fixes -- the second command takes the first one's verb, form, host row and block. Step 6 gives a move for git alone (F3); not a blocker, because step 7 holds for every system and the print itself says "could not check"
- factory node: fit_with_fixes -- `project differs:`, `free agent:` and the harness answer stand in spec 4.3; the harness answer is proved by the print with no profile; F1 and F3 are the cases they miss
- otherwise: fit_with_fixes -- tried: no profile, a host with no row, unknown command, `more_commands` absent, another call form: all carried. A refusal that is no fault of starting (F1), a second pack (F2), a non-git repository (F3): no right move
- ratchet raises and staying exclusions: none added; `universality.py --base 21a709cf` exits 0, its `default:` lines are of files outside this diff
- class completeness: axis 1 (twin command) walked; neighbours: empty, repeated, ill-formed, absent, unknown value, other host forms, other version control systems, stopped factory
- the two failures of `./cmd/factory`: only the missing verb. In a scratch copy where I added `pack` to `Usage` and `parse`, the whole package passed

## Findings

**F1. Step 9 is open to a wrong reading and to a dead end** (`factory/data/craft-pages.yaml`, text line 9; class spec; not blocking). "When the program cannot run here" does not say whether a refusal counts. Input: a stopped factory, `collect words --file w.txt`. Output: exit 1, "The factory is stopped in this project ... show the person this line, end your turn". Read as "cannot run", step 9 walks round the person's stop by hand. The opposite reading strands `secret redaction is unavailable` (`collect.go::Run`), which names no way on. Replace `When the program cannot run here, make the file yourself:` with:

`When the program does not start here, or refuses and its line names no way on (a stopped factory names one: follow it), make the file yourself:`

**F2. A second pack loses the person's replacements** (line 6; class spec; not blocking). Step 5 edits the file by hand, then step 6 invites the person to say their words again. That needs a new pack, which is built from the records, so a firm's name replaced in the first file stands again in the second. The page neither orders the new pack nor repeats step 5, and step 8 does not say which file to send. By reading of spec 3.4; the verb is not here to run.

**F3. Records already in a repository that is not git** (line 6; class spec; not blocking). Input: a project under another system that took the collect folder from an earlier version. The print is "Could not check whether ...", and step 6 speaks only of "already in the repository" with git commands. Step 7 stops new commits only, so the records stay (W-848CWD).

F2 and F3, one replacement: in line 6 replace the end `they may say them again in answer to step 2.` with:

``they may say them again: record them as in step 3, run step 4 again and do step 5 anew on the new file, which holds none of your changes to the first; the new file is the one to send. When the print says that it could not check, use the project's own version control system, if it has one, to see whether it holds files of `<work>/collect`, and tell the person what you find; take them out only on their word, with the files kept in this folder.``

**F4. The same `--name` puts both commands in one file** (`factory/START.md`, Check the local setup, step 2; class spec; not blocking). Input: `register --print --profile claude-code --name test-it`, then the same with `--command qa-collect`. Both print `command place: .claude/skills/test-it/SKILL.md`. START.md says to repeat "with the same `--name`" and to place the second command "the same way", so an agent can overwrite the first command. Replace `the same way, again after an update. Git skips` with:

``the same way, again after an update; a `--name` you gave the first command is not for this one, because two commands of one name take the same file. Git skips``

F1 to F4 change the spec's text too: make the same replacements in spec part B, 4.1, so page and spec stay equal.

**F5. `--command qa-factory` (D1) is unguarded** (`factory/tools/host_adapter/adapter_test.go::TestRegisterSecondCommand`; not blocking). Mutant 3 makes `Common.Command` know the first command only by the empty name; the test stays green. The walk in `verbs_test.go::commandTexts` drops the found flag, so by reading it would skip the first command's text silently. The product is right today: both prints are byte-equal. Add before `var coded`:

```go
	s := commandStore(t, toyHost)
	plain, err := run(t, s, "register", "--print", "--profile", "fixture-one")
	named, namedErr := run(t, s, "register", "--print", "--profile", "fixture-one", "--command", "qa-factory")
	if err != nil || namedErr != nil || plain != named {
		t.Errorf("--command qa-factory: %v %v %q, without it %q", err, namedErr, named, plain)
	}
```

**F6. A doubled check and a false comment** (not blocking).
- `factory/tools/pages_check/run_test.go:143`: delete the line with `{"command_name", ...}, {"command_about", ...}`. Input: an empty first name; output: `common command_name is empty` twice. `validateOne` covers both.
- `factory/tools/host_adapter/adapter.go:69`: "an absent name = the command_name of the index" is false with `--command`. Write `an absent name = the chosen command's own`.

**F7. Invariants not named** (commit 1be6c4a2; not blocking). It lists what is kept in words, without AR-5 and P31, which the spec gives this card. Name them in the fix commit.

## Size

- Product Go: 67 nonblank lines added, 19 removed, net 48. Cut list for product code: none found. The estimate of 40 left out the replaced lines and the comments. `chosenCommand` keeps `register` short; `commandBlock` taking only the default form is narrower than the whole `Common`; both accepted.
- Tests: 72 nonblank added, 11 removed. The builder's 75 and 71 count blank lines. Against Go alone 72 is over 67; against Go plus the 18 data lines (85) rule 5 holds. I accept that count, because the data row carries the behaviour and the spec estimates it as lines of the card. After F5 and F6: 77 against 85.
- Rows to cut if the Lead counts Go alone, weakest first: in `TestRegisterSecondCommand` the refusal row `{"--command"}`, then `{"--command", "a", "--command", "a"}` (the one parser is tested by `TestRegisterName`).

## Edges

| edge | result on my run |
|---|---|
| D1 | default print equals the golden file (platform folder normalised); `--command qa-factory` byte-equal; `parse_register` accepts both |
| D2 | claude-code: host row; codex: default, "no measured command form"; no profile: default, "no profile fits"; one block each |
| D3 | `/qa-collect`, `qa-collect` |
| D4 | unknown: exit 1 with both names; empty, twice, no value, `QA x`: exit 2 with the usage; `--name` changes the chosen command only |
| D5 | empty name, about, text, entry; colon; mark; repeated name: each reported |
| D6 | proved here through `register`: with the key removed the first command prints one block, `qa-collect` gives `it has: qa-factory`. No row asked |
| D7 | the two reports of the missing verb in this tree are the proof |

## The page read as its agent

- Nothing makes the agent send or commit. It deletes only the reply file, and rows on the person's yes.
- Step 6 run in a scratch git repository: `ls-files` names the records, `rm --cached` keeps them on disk, and a later `git add .` takes none back. The decision and the commit stay with the person.
- Two questions in one message; a refusal becomes `declined` and the work goes on. An empty words file is refused (`the words file is empty`), so with no reply there is simply nothing to record.
- The end names the path and says nothing was sent.
- "Step 2", "step 4", "step 5" point at unnumbered lines, as the first command's text already does; no finding.
- Considered, no finding: a `more_commands` name that is not an id passes the index check. Only our own data can hold one, D5 does not ask for it, and the shipped row is run on every profile.

replacement texts: F1 to F6 re-read; not re-read: none. Applied together in a scratch copy with the stub verb: `./tools/pages_check`, `./tools/host_adapter`, `./cmd/factory` all `ok`. F5's kill of mutant 3 is by reading (the refusal sets `namedErr`), because the three runs were spent.

## Probes

Runner `mutate_once.py --root /home/user/wt/t-11126ALQ`, package `tools/host_adapter`, test `TestRegisterSecondCommand`; tree clean before and after; every control run PASS.

1. `if !command.Request {` -> `if command.Request {`: `outcome: killed`
2. the `<work>` slot of a text line left unfilled: `outcome: killed`
3. `if name == "" || name == c.CommandName {` -> `if name == "" {`: `outcome: survived` (F5)

## Trail

- Read whole: the diff, spec part B, spec part A, both host rows, `validateIndex` to `validateOne`. In part: `adapter.go` (`register` to `commandBlock`), `adapter_test.go`, `project_test.go`, `collect.go`, `arm.py::parse_register`, `factory/RULES.md` (searched, Universality), `forge/TESTING.md` item 5, the plan's owner answers.
- Not read: `forge/FACTORY.md`; the builder's own report (only the dispatch's summary of it).
- `go test -count=1 ./tools/pages_check ./tools/host_adapter`: `ok`, `ok`. `./cmd/factory`: the two failures named above.
- Not checked: Windows, CI, staticcheck (the builder's 0 findings is taken from the dispatch; its tail was not attached).
- Scratch: `t-11126ALQ-1` to `-4` in the session scratchpad.
