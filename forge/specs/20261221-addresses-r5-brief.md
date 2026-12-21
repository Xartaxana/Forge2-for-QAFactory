# Brief to the designer: addresses and outgoing text, r5 as an amendment file (L-371JGZ, L-373JGZ; ruling D-82IMT)

You write ONE new file, `forge/specs/20261221-addresses-r5-amendment.md`. You do not rewrite the r4 draft (`forge/specs/20261219-release-addresses-outgoing-draft.md`, 39,984 bytes, at its cap): it stays as it is, and your file states what replaces or joins which of its passages. A builder will get both files; where they differ, yours holds. Aim for under 14,000 bytes.

## What to read first
- The ruling: `forge/specs/reviews/20261221-architect-queue-4.md`, sections "What actually holds the release" and "L-535LOQ".
- The review it answers: `forge/specs/reviews/20261220-t-10680LOQ-addresses-r4-review.md` (findings 1-12, battery rows).
- The r4 draft whole. The earlier ruling it applied: `forge/specs/reviews/20261220-architect-queue-3.md`, section L-527LOQ.
- `factory/RULES.md` whole (a factory node carries its `project differs:` and `free agent:` answers, and a harness answer).
- Code the amendment names: `factory/tools/local/package_data.go` (`RegularFile`), `factory/tools/local/store.go` (`access`, `ReadBounded`), `factory/tools/free/ask.go`, `factory/tools/free/free.go` (Usage), `factory/tools/free/state.go` (`modeOf`), `factory/tools/knowledge/answers.go` (`AnswerOf`).

## The threat sentence (verbatim in your file, as in r4 1.1)
> The check guards an honest agent's mistake. It is not a sandbox. What the text hides is named once as the remainder, and a finding of that class is answered by the remainder line, never by a new rule.

## What the amendment must state (each item: the r4 passage it replaces, the new text, the test rows)
1. Finding 1: T1 `--live` and `liveSearch`, and T2's `readBounded`, read a project file with `local.RegularFile` on an `os.Root` of the project, 1 MiB. F17 restated. T1's DoD Grep follows.
2. Finding 2: `Allowed` -- a verified row of the same host whose port equals `t.Port`, or either port is 0. S1 reworded. The review's trace as a T1 test (4) row.
3. Ruling item 1 (finding 3): `Known` reads only a host that holds a dot, and an IP literal. A dotless known host is read by `Find` only. Remainder (3) gains its line. T1 test (2) rows: stand `http://api:8080`, `pytest tests/api/` no hit, `curl http://api:8080/x` refused; the three other traces of the finding (`test`, `mock`, `app`).
4. Ruling item 2 (finding 4): the verb `factory free names --task <id> --target <origin> --in <rel path> --why "<one line>"`.
   - It writes one row `{target, file, why}` into the request's own folder through the one keyed writer; you name the file and its one reader.
   - Refused: for a target the project's knowledge shows as live (door: the ask line); for a path inside `spare.places` (nothing to name there); for a path outside the project; `--why` empty or over 200 runes; a target `Canon` refuses.
   - Not person-only: a performer may call it. It needs no person, so it works at night and in comparison.
   - Only the write judge reads the rows: a target of a write is allowed when local, verified, or named for that file. Exec and web never read them.
   - The write refusal's door: three moves in the ruling's order, then the ask line by day.
   - A live host in a written file: her `allow` only; at night stopped and named. 1.1's sentence changes as the ruling words it.
   - Every row is shown where the request reports (the safety draft's stage-end list, F4 (a)): you name the function that prints it and the line's form.
   - Remainder (5) gains its line.
   - T1 owns the row and the verb, T2 the reader and the door. Test rows: a `nock('https://api.stripe.com')` write refused, named, repeated -> exit 0; a `pom.xml` namespace; the same host in another file still refused; `curl` to the named host still refused; a live host -> `names` refused with the ask door; night: `names` works, the live case stops.
5. Ruling item 3 (finding 5): the lone-factory-command rule, the critic's text. T2 owns the one function that decides it; name it. Remainder (4) reworded. T2 test (1) rows: the review's four.
6. Finding 6: O1 and O2 harness answers as the review words them.
7. Fixes 7-12 as the review words them: remainder line for a moved address (7); O2's hit door carries `SecretDoor` (8); `senders` matches the first word of a command, by the same reader as item 5 (9); `said` form `--task <id>`, and T1 Needs "N2 counts the option file as a reply" (10); the unreadable-knowledge door row (11); the seams rows the Lead adds are listed for the Lead, not written by you (12).
8. Battery: the two rows the review names for forge/batteries.json (the Lead's edit; list them).
9. Estimates: restate T1's and T2's `estimate:` lines with the verb added.
10. Order: say that `factory/tools/targets/targets.go` (`Find`, `Known`, `Canon`, `Allowed`) has no Needs in code and may be built first; the rest keeps r4's order line.

## Forks
Return a fork only when the ruling and the review do not decide it; each with a recommendation. The ruling's items are not forks.

## Facts (measured by the dispatcher, 21.12.2026, main 0eace7d8)
- no address code in main | `ls factory/tools/targets factory/tools/hook` | "cannot access ... No such file or directory" (both)
- the r4 draft's size | `wc -c forge/specs/20261219-release-addresses-outgoing-draft.md` | 39984
- knowledge keys name the targets | `grep -rIl -i 'verified_targets\|live_targets' factory --include=*.go --include=*.yaml` | factory/data/knowledge-keys.yaml

## Unknowns (say in your file what you could not check)
- Whether the stage-end list of the safety draft is built: read `factory/tools/free/` for it and say what you found with the Grep and its control.
- The exact name of the request's folder file for the `names` rows: choose it beside the request's other files and say why.

## Form of your file
Sections: 1 What this amends; 2 The amendments, one per item above (replaces: `<r4 section or node, quoted phrase>`; new text; test rows; red-before); 3 Forks; 4 For the Lead (seams rows, battery rows, edits outside your file); 5 Trail (read, Grep with controls). A negative claim from a search carries its positive control of the same form.
