# Spec: collect skill, phases 1 and 2 (26.12.2026)

designer: t-11122ALQ. Revision r1 (26.12.2026): the fixes F1 to F14 of the plan review `forge/specs/reviews/t-11122ALQ-collect-skill-spec.md` are applied by the Lead, each at the place the review names.
 Card of the work list: L-379JGZ. Idea: `forge/specs/20261226-collect-skill-plan.md`; newer facts and rulings: `forge/specs/20261226-collect-skill-brief.md` (R1 to R8, R1a, R2a, R5a are followed here).
Parts: this file is part A (sections 1, 2, 3, 6, 7, 8, 9: card CS1 and what all cards share); part B is `forge/specs/20261226-collect-skill-spec-b.md` (sections 4 and 5: cards CS2 and CS3). The designer's one draft was 49,600 bytes, over the cap of 40,000; the Lead cut it by whole sections with no text change (journal: `decomposable`, t-11122ALQ).
Память: not searched: cloud host (forge/tools/memory.py has no archive here); the plan's own line names the words found earlier.

## 1. Scope, invariants, variety

Three cards, one builder each, owns disjoint. Order: CS1 is merged first; then CS2 and CS3 in parallel.

| card | gives | waits for |
|---|---|---|
| CS1 | `factory collect pack`, the ignore file, the mask of words, the second cleaning, the tracked-files line | nothing |
| CS2 | the skill page `qa-collect` delivered by `host_adapter register --print --command qa-collect` | CS1 (its text names `collect pack`; `TestNamedVerbsAreShipped` reads `collect.Usage`) |
| CS3 | `measure/tools/collect_rank.py`, the ranking of a folder of packs | CS1 (one test row reads CS1's fixture file) |

Out: phases 3, 4, 5; sending, archive, manifest, transcripts, dashboard page, reminder, prices (phase 4: forge/specs/20261227-collect-phase4-spec.md). Success measure 1 on the owner's real run folders is NOT proved here (F16): its counting rule is proved on our own fixtures.

**Invariants touched, and the check each puts into a DoD**

| invariant | how kept | DoD check |
|---|---|---|
| W-848CWD: collect data never gets into the project's repository | the folder's own ignore file (R1); the skill page for other systems (R1a) | CS1 T1 |
| W-844CWD: the person sends | no network code; the print says nothing was sent | CS1 T3 |
| W-561AMX, W-848CWD: no money and no collect data in the project's repository; the price of requests is in the pack (W-850CWD, phase 4) | the pack lies under collect/, kept out of git by the folder's own ignore file; the price is read from the dashboard's own counting (dashboard.Requests: Load of data/rates.yaml and <work>/dashboard/rates.yaml, Capture, total, Amount), never priced a second time; with no price countable the row says so in gaps, never 0 | CS1 T1; phase 4 P4A T1, T2 |
| AR-15, one secret table | the pack cleans through `Store.RedactText` and `Store.Check` only | CS1 T2 |
| one place runs git (F12) | the call is a function of `factory/tools/changes` | CS1 T5 |
| one writer per collect file, one lister per collect folder | `create` stays the one writer of records and packs; `list` is the one lister | CS1 T3, the existing `TestFinding` |
| AR-4, printed paths | printed through `paths.WorkRel` | CS1 T3 |
| AR-5, no harness name in code | the second command is a data row; the host row is unchanged | CS2 T1 |
| P31, one road per action | the second command uses the same verb, form, host row and block as the first | CS2 T1 |
| P27, AR-29: meaning is a role's | names of firms and people: the role; similar findings: the Architect; code counts equal keys | CS3 T1 |
| AR-27: an unknown is never reported as none | "could not check" for git; "could not be read" for a name | CS1 T5, T2 |

**Variety walk** (axes of the frame spec's section 1): axes 1, 2, 3, 4, 5, 7, 11, 12, 13: not touched, no code here reads the project's code, tests, sources or stand. Axis 6 (where a result lands): records and pack stay under `<work>/collect`, not a project document; the person moves the finished file wherever they like. Axis 8 (harness): the host's own `command` row, else the shipped default form, as for `qa-factory`; where the program cannot run, the page's last step gives a file made by hand. Axis 9 (questions): two questions in one message, once; a refusal is recorded and stops nothing. Axis 10 (language): the package text is English, the questions and the summary are in the person's language, their words are verbatim.

**Owners of the checks** (class): record is a record of its kind -- data, shape; ignore file, secret table, places mask -- data, safety (P13); tracked files -- data, presence; firm and person names in a text -- the role, judgment (P27); sending, replacing, taking files out of git -- the person, intent.

## 2. The pack file

Place and name: `<work>/collect/pack/<stamp>-<n>-<project>.json`, for example `20261226T101500Z-1-k3v…q.json` (`<project>` whole, 26 characters, so packs of two people never share a name in one folder). UTF-8, no byte order mark, JSON syntax, indented by one space, `<`, `>`, `&` and letters not escaped, one line feed at the end. A new pack never replaces an old one.

This is the committed fixture `factory/tools/collect/testdata/pack.json` (CS1 writes it byte for byte; CS3 reads it). Its strings are invented.

```json
{
 "schema": "collect-pack/1",
 "about": "What the light test factory recorded about itself in this project, for the factory's developers. Nothing has been sent. Before you send this file you may change any text between quotes, or delete whole rows.",
 "factory_version": "factory 0.0.0 fixture",
 "project": "abcdefghijklmnopqrstuvwxyz",
 "made_at": "2026-12-26T10:15:00Z",
 "from": "20261201T080000Z",
 "to": "20261202T080000Z",
 "questions": "answered",
 "left_out": 1,
 "findings": [
  {
   "name": "20261201T080000Z-1.json",
   "kind": "other",
   "text": "The report of <firm> repeats itself.",
   "factory_version": "factory 0.0.0 fixture",
   "at": "2026-12-01T08:00:00Z"
  }
 ],
 "words": [
  {
   "name": "20261201T080001Z-1-request.txt",
   "text": "Too many questions."
  }
 ],
 "paths": [
  {
   "name": "20261201T080002Z-1.json",
   "steps": [
    {
     "action": "write-test",
     "read": [
      "test-code"
     ],
     "gap": "no_page"
    }
   ],
   "factory_version": "factory 0.0.0 fixture",
   "at": "2026-12-01T08:00:02Z"
  }
 ],
 "doubt": [
  {
   "name": "20261201T080003Z-1.json",
   "between": "answer / work",
   "why": "the request names no result",
   "request_masked": "look at the orders page"
  }
 ],
 "return": [
  {
   "name": "20261202T080000Z-1.json",
   "stage": "free_plan",
   "group": 0,
   "problems": [
    "`targets` has 0 main targets"
   ],
   "factory_version": "factory 0.0.0 fixture",
   "at": "2026-12-02T08:00:00Z"
  }
 ]
}
```

| field | meaning | absent or empty |
|---|---|---|
| `schema` | `collect-pack/<n>`; `<n>` grows only when an existing field changes its meaning | never absent |
| `about` | one fixed sentence for the person | - |
| `factory_version` (top) | the packing program | - |
| `project` | the random number of section 3 | `""` only in a file made by hand (CS2, last step) |
| `made_at` | RFC 3339, UTC, seconds | - |
| `from`, `to` | least and greatest stamp in the names of the packed records | `""` with no record |
| `questions` | `answered`, `declined`, `not_asked`, or the agent's own word (cleaned, 40 characters) | `not_said` when the flag is absent |
| `left_out` | how many entries of `collect/` were not packed | `0` |
| `findings`, `words`, `paths`, `doubt`, `return` | the five kinds, oldest first; `name` is the record's file name | `[]`, never null, never missing |
| `gap` | as recorded | left out of a step with no gap |

**A file made by hand** (CS2, last step) holds only `schema`, `project`, `questions`, `words` and `findings`: every other field of this table is absent there, and the reader takes an absent kind as `[]` and an absent `left_out` as `0` (`measure/tools/collect_rank.py::read_pack`). Settled on the other-vendor review of 27.12.2026, finding 2.

**Not carried, by design**: `task` of a finding and `story` of a path (a ticket id holds the project's key, and nothing reads it at our side); `stage`, `group`, `kind` of a path (null in every file written today). The list of fields is closed as a safety limit: a field of a record that is not in the table never reaches the pack.

**Phase 4 (R5a)**: the section requests, its fields and its print line stand in forge/specs/20261227-collect-phase4-spec.md section 2. Adding it changed no field above and keeps collect-pack/1.

**After a person's hand edit** the file must still be JSON: only text between quotes changes, or a row goes whole. The reader takes a byte order mark and CRLF line ends (Windows Notepad). `from`, `to`, `left_out` are not recomputed by anyone.

## 3. Card CS1: pack, ignore file, cleaning

owns: `factory/tools/collect/collect.go`, `factory/tools/collect/collect_test.go`, `factory/tools/collect/pack.go` (new), `factory/tools/collect/pack_test.go` (new), `factory/tools/collect/hide.go` (new), `factory/tools/collect/hide_test.go` (new), `factory/tools/collect/testdata/pack.json` (new), `factory/tools/changes/changes.go`, `factory/tools/local/store.go`, `factory/tools/local/store_test.go`
test target, from the folder `factory/`: `go test ./tools/collect ./tools/changes ./tools/local`
estimate (not measured): 290 nonblank code lines (pack.go 165, hide.go 85, collect.go +25, changes.go +10, store.go +5). The branch carries no more test lines than that (forge/TESTING.md rule 5): write the test rows top-down.

### 3.1 collect.go

1. `Usage` becomes `collect words --file <file> | collect finding [--kind <word>] [--task <id>] --file <file> | collect pack [--questions <word>]`. `parse` takes `pack` with the one optional flag `questions` (value flag, once; an empty value is as absent); its refusal reads `collect takes words --file <file>, finding with --file <file>, or pack`. `Run` sends `pack` to `pack(s, got["questions"], whoami(), out)` after the existing `s.Redact == nil` refusal.
2. `mask(s, v) string` is `s.RedactText(emailRe.ReplaceAllString(s.RedactText(v), "[masked]"))`: the secret table reads the text first, because the address mask would eat the `@` a password in a link is known by; `emailRe` takes `(?:@|%40)` in place of `@`. `clean` calls it, then `s.Check`. `words` calls `mask` where it calls `s.RedactText` today and keeps its other checks in their order (the size after masking is still refused with its own text). Its notice becomes `A secret or a mail address was removed from your words.`
3. `ignore(s) error`: `os.Lstat` of `<work>/collect/.gitignore`; a regular file of 0 bytes is a cut write, so `s.Write` puts `*` there; anything else that stands there (a file, a link, a folder) -> nil, untouched; else `s.Create("collect/.gitignore", []byte("*\n"))`, where `os.ErrExist` is nil (another command was first). `create` calls it first, before any record; its error is `create`'s error, so no record is written that git could take. A refusal of bad input still writes nothing at all (it happens before `create`).
4. `create(s, dir, tail, b)`: the third argument is the whole tail of the name after `<stamp>-<n>`: `.json`, `-request.txt`, or `-<project>.json`. The special case for words goes.
5. The two word lists move to package variables `kinds` and `gaps`, read by the writers and by the pack.
6. `list(s, dir) ([]string, error)` is the one lister of a collect folder: `os.Lstat` of `<work>/collect` and of `<work>/collect/<dir>`; absent -> nil, nil; not a folder (a link included) -> an error `collect/<dir> is a link or not a folder`; else the entry names in the order `Findings` sorts by today. `Findings` reads its names from it and keeps everything else as it is.
7. A free word longer than 40 characters (a kind, a gap) goes through `h.text` with the names of `whoami()` before it is cut: half of a path or of a name is known to no later cleaning. A known word, and a free word of 40 characters or fewer, keeps its bytes.

### 3.2 changes.go and store.go

- `func Tracked(project, rel string) ([]string, error)`: one call `git(project, "ls-files", "-z", "--", ":(literal)"+rel)`, split at NUL; the names as git gives them, below the project. It writes nothing.
- `func Plain(text string) string { return joined(ModelView(text)) }` in store.go: the text as a model reads it, without the splitters. The pack cleans this form, so a character that hides nothing from a reader cannot hide a name from the mask.

### 3.3 hide.go: the second cleaning

`whoami() person{homes, names []string}` joins every source that answers, never one instead of another: `os/user.Current()` (`HomeDir`, `Username`, `Name`), `os.UserHomeDir()`, the environment variables `USER`, `LOGNAME`, `USERNAME`, and the last part of each home. A `Username` holding `\` gives both halves. Blank values, repeats and a home that is a volume root (`/`, `C:\`) are dropped. A source that fails is skipped. A `Name` of several words gives itself and each of its words. A project folder that is a volume root gives no rule.

`newHider(s, p person)` builds the rules once; `(h) text(v string) string` is applied to every string the pack takes from a record:

1. `v` is one of the factory's own words -> kept: the ids of `actions` and `pages` of `pagescheck.ReadIndex`, `kinds`, `gaps`, `other`, `s.Version`, and an `at` that parses as RFC 3339. An unreadable index gives no ids: then those words go through the mask too, and the pack goes on.
2. `v = local.Plain(v)`, then `clean`. An error of `clean` makes the whole text `<secret>`: one text no redactor can settle never stops the pack.
3. Places, in this order, each to its label: the project's folder path -> `<project>`; each home path -> `<home>`; any `/home/<x>`, `/Users/<x>`, `\Users\<x>` with an optional drive before it -> `<home>` (this also stands in when the home could not be read, and hides another person's home). `<x>` runs to the next separator, `"` or backtick on the same line when one follows within 64 characters, else to the next white space. What goes on after the project's or a home's own last part (`-marie`, `.lee`, ` Smith`) is hidden with it by the same limits.
4. Names, longest first: the user's names -> `<user>`; the project folder's own name -> `<project>`. A label already in the text (`<secret>`, `[masked]`, `<project>`, `<home>`, `<user>`) is stepped over, never masked again.
5. `s.Check` once more; an error makes the whole text `<secret>`.

Path form: letter case ignored; each separator matches one or more of `/` and `\`; a drive `C:` also matches `/c`; each character, in a path and in a name, also matches its percent form (`%20`, `%D0%98`). A letter or a digit right after the last part makes it another folder.

**The rule for a short name (R7)**, by its length in characters, letter case ignored:

| name | masked |
|---|---|
| 1 or 2 characters | only right after `/`, `\` or `~`, as a whole word |
| 3 or 4 characters, all ASCII | everywhere as a whole word: no ASCII letter or digit beside it |
| 5 or more, or 3 or more with a character outside ASCII | everywhere, inside longer words too (an inflected name, `Ивану`, is still hidden) |
| 2, holding a Han, Hiragana, Katakana, Hangul or Thai character | everywhere, inside longer words too |

The text a rule reads is not the text that was written (the statement of this section, added by the Architect after the second review of the pack verb). Before a rule reads it our own code has changed it: `local.Plain` (zero-width, bidi, tag and control characters dropped, every line end made a line feed), the first cleaning (a secret and a mail address become a label), the trim of white space at its ends, and in a kind or a gap the join of white space and the cut at 40 characters. The invariant: the pack holds no project path, home or user name of this machine in the form any of those steps leaves it; the allowed error is a wider mask, never a leak. So each rule is built twice, from the name as the machine gives it and from the name as `local.Plain`, the first cleaning and the trim leave it (a form that is empty or equal to the first is not built); white space in a name matches any white space or a mark, and the second and later ones of a run may be absent; the cut is closed by 3.1 item 7. A later step that changes a stored text is added to this list and to the second form.

A regular expression with a consumed border misses the second of two neighbours, so each rule is applied until nothing changes. Known limits, left to the role that reads the whole file before anything is sent (part B, the page's step 5): another person's home with a space in its name, with no separator, `"` or backtick within 64 characters after it on the same line, keeps the words after the space (a single quote ends nothing); another person's home outside `/home` and `/Users`, or below a second level, keeps its name; a kind or a gap that an earlier version of the factory cut at 40 characters can end in half of a path or of a name; a folder or a user name of which only a part is a mail address or a secret keeps its other part where the name stands alone, without its path, or where its path is written in percent form; the first cleaning also reads the text around a name, so after a key word (`password: <path>`) it can hide a path only up to its first white space, and the rest of the path stays; a folder or user name with a zero-width character inside a mail address keeps the half before it, and its path stays; a name with an accented letter is not found where the text composes that letter in the other way (one character, or a letter and a mark). A name cleaned too widely (`test`, `admin`) is allowed; the factory's own words are kept by rule 1.

### 3.4 pack.go

`pack(s, questions, p, out)`, in this order:

0. `tracked, trackedErr := changes.Tracked(s.Project, <collect folder, project-relative>)`: the one git call, made before any record is read.
1. For each of the five kinds: `list`; a list error -> one left-out line for the folder, the kind stays `[]`. Each name must match `^[0-9]{8}T[0-9]{6}Z-[0-9]{1,9}(\.json)$`, or for words `-request\.txt` in place of `.json`; another name is left out, reason `not a record name`.
2. Read by `s.ReadBounded`: records `maxFinding` bytes, words `maxInput` bytes; over it, a link, a folder -> left out with `local.Cause(err)`. Not UTF-8 or holding NUL -> left out. A words file that `tracked` names is left out of the pack and stays on disk (ruling Q1): it may be another person's. When the check could not be made (`trackedErr`), words are packed and the "could not check" line stands.
3. A record is `json.Unmarshal`ed into its kind's struct and must hold its required field: `text`; at least one step; `request_masked`; `stage` and at least one problem. Else left out, reason `not a record the factory wrote`. Extra keys are not carried; a null or absent field that is not required is its empty value.
4. Every string, the `questions` word included, goes through `h.text`; that word is cut to 40 characters after it. Names and stamps do not (their form is fixed).
5. Every other entry of `collect/` but `findings`, `words`, `paths`, `doubt`, `return`, `pack`, `project.txt`, `project.txt.lock`, `.gitignore` is left out, reason `unknown to the pack` (so a folder `words-before`, CS2 step 6, is left out and named). Nothing left out is touched.
6. The number: `project(s)`: `ignore(s)`, then `s.ReadBounded("collect/project.txt", 64)`; read and, when absent, made under `s.Locked("collect/project.txt", …)`: `strings.ToLower(rand.Text())` (`crypto/rand`) plus a line feed by `s.Create`. Every read error but absence gives the refusal below. The trimmed text must match `^[a-z2-7]{26}$`, else the pack is refused: `collect/project.txt holds no project number: delete that file and run factory collect pack again; a new number is made`. The number is made after all records are read, so a pack refused for its secret table makes none; one left by a later write error is kept and serves the next pack.
7. Encode with `SetEscapeHTML(false)` and `SetIndent("", " ")`; write by `create(s, "pack", "-"+number+".json", b)`.
8. (moved to step 0.)
9. Print. What comes from outside (a left-out name, a cause, the name of a words file) goes through `h.text`; the fixed words and the path do not:

```
Packed: 1 finding, 0 words, 2 paths, 0 doubts, 1 return.
Left out: collect/notes.md (unknown to the pack)
Already in this project's repository: 3 files of .light-factory/collect. Nothing in the repository was changed; whether to take them out is the person's decision.
Of them words, left out of the file because they may be another person's: 20261201T080001Z-1-request.txt
File: .light-factory/collect/pack/20261226T101500Z-1-<project>.json
Nothing was sent: read the file, then send it yourself if you wish.
```

- At most 20 `Left out:` lines, then `Left out: and <n> more`.
- The third line has three forms: `<n>` above 0 as shown; 0 -> `No collect file is in this project's repository.`; an error -> `Could not check whether collect files are already in this project's repository (<cause>).`, never "no" or "none"; when words were packed under that error form the line goes on: ` If records of other people can reach this folder, some of the packed words may be theirs: read them.` The fourth stands only when tracked files of `collect/words` exist.
- When `collect/.gitignore` is not a regular file reading `*`: ``The ignore file of .light-factory/collect is not the factory's own (`*`), so git may show these records: look before you commit.``
- With no name found by `whoami`: `Your user name could not be read, so it is not masked: look for it in the file.` With a name of 1 or 2 characters: `Your user name is too short to mask everywhere: look for it in the file.`

### 3.5 Edges (17), each with its invariant

| id | case | expected | keeps |
|---|---|---|---|
| E1 | a finding, words, a path, a doubt, a return or a pack written in a git project with no ignore rule; one that tracks other files of the work folder; one whose own ignore file is absent, and one where it is read-only | `git status --porcelain -uall` names no collect path | W-848CWD |
| E2 | a folder of an earlier version with records and no ignore file | the next write or pack makes it; the records are packed, untouched | W-848CWD, R2 |
| E3 | `.gitignore` of the folder exists with other content, or is a link | kept byte for byte; the write goes on; the pack's print says so; a file of 0 bytes is filled | R1, W-848CWD |
| E4 | a record committed by an earlier version | packed; its bytes, `git ls-files` and `git diff --cached` are unchanged; the print counts it | R2, R2a |
| E5 | no git, no repository, a failed or timed-out call | the "could not check" line; exit 0 | R2a, AR-27 |
| E6 | tracked words files | left out of the pack, counted in `left_out`, named on their own line, untouched on disk; untracked words are packed; a words file moved to `collect/words-before` is left out as unknown (ruling Q1) | only the sender's own words leave |
| E7 | secret table unreadable (`s.Redact == nil`) | the existing refusal; no pack, no number, no ignore file | F11 |
| E8 | `collect/` absent, empty, or one kind absent | exit 0, a pack of empty lists, `Packed: 0 findings, …` | null outcome recorded |
| E9 | the person declines both questions | `questions` is `declined`; the pack goes on | axis 9 |
| E10 | first pack of two people, or two first packs at once on one computer | two people: two numbers; one computer: one number | R3 |
| E11 | `project.txt` empty, hand-written, longer than 64 bytes, a link | refusal with its door; its text is never printed | R3, no name leaks |
| E12 | two records of one second | two names by the counter, both packed | F8 |
| E13 | a text with a key, an address, the user name, the home and project path in slash, backslash, doubled backslash, `/c/` and `%20` form, any letter case, split by U+200B or U+200E; a link `postgres://<user>:<password with !>@<host>`; an address and a name in percent form; a home `C:\Users\Anna Smith\x` | none of them in the pack | success measure 3 |
| E14 | short names: 2, 3, 4 and 5 characters, two neighbours, Han of 2; `Иван` in `Ивану`; `Ivan Petrov` in `ask Petrov`; the user name `user` or `project` beside its own label | by the table of 3.3; no label is masked twice | R7 |
| E15 | planted: an unknown file or folder, a link as a record and as a kind's folder, a name with `\`, `..` or an address in it | left out, named after cleaning, still there | otherwise |
| E16 | a record broken, truncated, of a wrong type, without its field, not UTF-8, with a byte order mark; at its read limit and one byte over | the good ones packed; each bad one left out by name | report, not halt |
| E17 | unknown `kind`, `gap`, `action`, `stage` or `questions` word | kept, cleaned, under its own name | Every choice has an otherwise |

### 3.6 Tests (strongest first; `expected from:` this spec's edges and the word named)

- T1 `TestCollectStaysOutOfGit` (collect_test.go; real `git` in a temporary repository through `os/exec`): the rows of E1, E2, E3, with a control row: the folder's ignore file removed by hand -> status names the record. (W-848CWD)
- T2 `TestPackHidesPeopleAndPlaces` (pack_test.go; a planted `person`, the shipped secret table as in `TestWordsPairMasked`): E13 over every string field of all five kinds, then the bytes of the pack searched for each planted value, case ignored; the print searched the same way. (success measure 3)
- T3 `TestPack`: E8, E9, E12, E17, the refusals E7 and E11 (no pack file, and for E7 no `collect` folder) and one record of each kind: the parsed pack equals the expected value; the print's counts, path and last line; a second pack adds a file and changes none.
- T4 `TestPackShape`: `testdata/pack.json` decodes with `DisallowUnknownFields` into the pack struct and encodes back to the same bytes.
- T5 `TestTrackedRecords`: E4 and E6 in a temporary repository, E5 in a folder with no repository. (R2a)
- T7 `TestPackLeavesOut`: E15, E16 with the limits as in E16; one row per class of bad record, no repeated form.
- T8 `TestHideNames` (hide_test.go): E14; `whoami()` on the machine running the test gives at least one name and one home (the unknown of the dispatch, measured by CI on Linux and Windows).
- T9: in `TestWords` a mail address in the words is stored as `[masked]`; in `TestRunUsage` the rows `pack` true, `pack --questions declined` true, `pack x` false, `pack --questions a --questions b` false; a link `postgres://<user>:<password with !>@<host>` in words and in a finding leaves no part of the password (shipped table).
- E10 has no test of its own: the lock is `Store.Locked`, tested where it lives.

Battery rows. record-file: absent (E8), empty, broken, truncated, wrong type, key absent or null, not UTF-8, byte order mark (E16), very large (E16 limits), unknown key (T7: a `task` never reaches the pack); duplicate key: the last one wins, no harm, not tested; a value out of range, a row valid only under an old table: not applicable, no range and no table is judged here; a new key through an existing reader: `Findings` ignores unknown keys, unchanged. cli-args: flag twice, an extra word (T9); spaces, non-ASCII, quotes in `--questions`: one row of T3; wildcard, a command or a document as a value: not applicable, the value is only a word that is cleaned. generic: magnitude zero and one (T3); nesting deeper than expected: `encoding/json` refuses at its own depth -> E16; CRLF inside words: `Plain` folds it; a link in the last part and in a parent (E15); a dropped character between two hits (E13).

project differs:
- another version control system, or none: the ignore file is inert there and `Tracked` answers "could not check"; code asks nothing about the system. START.md at setup and the skill page (CS2 step 7) tell the agent never to add the folder or the pack to the project's version control. Without git nothing can be committed.
- the project tracks the work folder, or negates ignore rules at its root: the folder's own rule still wins (F3, F5).
- the project keeps the factory's work folder elsewhere: not possible today, the store confines it; when it is, the paths come from `s.Work` and `paths.WorkRel`.
- the project's language, size, layout: `n/a -- nothing of the project is read but its folder name`.
- the limits (1 MiB of words, 7 MiB of a record): the existing limits of the factory's own files, `n/a -- package-internal`.

free agent: no worse: a free agent would have to find five folders and clean by eye, and it still reads the result. Outside a flow it works the same: `collect pack` needs no open request. It puts no demand on any route.

otherwise: record kind -> an unknown file or folder is named, counted, left in place. Finding kind, gap, action, stage, `questions` -> kept as written, cleaned. A record that cannot be read -> named, the rest packed. A git state that cannot be read -> said. A name that cannot be read -> said, and the general home rule still holds. A text that cannot be cleaned -> hidden whole. `collect/project.txt` in an unknown form -> refusal with its door, never replaced silently (a silent new number would count one project twice).

## 6. Readers

| file | who else reads it, and the answer |
|---|---|
| `collect.go` | `free/run.go`, `free/save.go` (`Return`, `Path`, `Doubt`, `Step`): unchanged, signatures kept; `dashboard/factory.go`, `dashboard/blocks.go` (`Findings`, `Found`): unchanged, `TestFinding` and the dashboard's own row "a file in the folder's place" still get an error; `cmd/factory/main.go` (`Usage`, `Run`, `CheckArgs`): unchanged. The 3 hits of the brief: archive, unchanged |
| the folder `collect/` | `free/run_test.go`, `free/save_test.go`, `free/next_test.go` glob files inside a kind's folder: unchanged; a new `.gitignore` beside them matches no glob. A file standing in a kind's place still gives their refusal |
| `craft-pages.yaml` | the only decoder is `pagescheck.ReadIndex`: changes in CS2; `collect_test.go`, `free/record_test.go`, `rows/walk_check_test.go`: unchanged, no command key is read; `adapter_test.go`, `pages_check.go`, `pages_check_test.go`: in CS2 (`pages_check.go` itself unchanged) |
| `hosts/claude-code.yaml`, `hosts/codex.yaml` | not edited; all readers unchanged |
| `adapter.go` | `measure/tools/arm.py`, `forge/tests/test_arm_prepare.py`, `forge/tests/test_score.py` read the default print through the golden: unchanged (D1) |
| `selfcheck.go` | `selfcheck_test.go` builds `Common`: unchanged, a new field |
| `START.md` | `verbs_test.go`: in CS2; `install/state.go`, `install/tree.go`, `install_test.go`, `factory_build.py`, `install_smoke.py`: by its name and presence only, unchanged; `RULES.md`, `pages_check.go`: name it, unchanged; the golden names its path, unchanged |
| `cmd/factory/main.go` | not edited; `test_budgets.py`, `test_factory_build.py`, `test_rule_cuts.py`: unchanged |
| `install/swap.go` | not edited: R1 takes the folder's own file |
| `changes.go`, `store.go` | one added function each; existing callers unchanged |
| `mechanisms.json`, `calibration.md` | `size_ratchet.py`, `test_budgets.py`, `test_calibration.py`, `test_carry.py`, `test_rule_cuts.py`: one added row each, the forms unchanged |
| the twin `dashboard/page.go::place` | unchanged on purpose: there a deleted ignore file stays deleted, here it is made again, because W-848CWD forbids the leak and names no wish to show |

Blind spots. Transitive: `free` and `dashboard` compile against collect; their tests run on CI. Built names: record names are built in `create` alone. Pinned values changed: `A secret was removed from your words.` stands in `collect.go` alone, and the test asks only for `secret`. Prose: FACTORY.md and the C4-9 card describe the older collector; the plan withdraws it. Base: `7ae7a9b9` as the brief names it; whether it is origin/main: not measured, for the Lead.

Grep, by the designer: `Findings\(|command_text|command_name|\bUsage\b.*collect|collect\.Usage|parse_register` over `forge/{tools,tests,hooks,board}`, `factory`, `.claude`, `measure/tools`, `.github`: 22 in 11 files; `\bcleaned?\(|\bwords\(` in `factory/tools/**/*.go`: 11 (3 in dashboard and 3 in free are other functions of that name); `emailRe|maxFinding|writeRow|collect\.Path\(|ModelView|Findings\(` in `factory`: 49 in 12 files; the new names `other_commands|Tracked\(|func Plain` in `factory`: 0, and `more_commands|collect pack|same-projects|collect_rank|qa-collect|collect-pack` in the repository: 20 in 12 files, all specs, recon and archive (positive control: the first pattern).

## 7. Forks, ruled

Each ruling is "decided by the Lead, until the owner's word" (26.12.2026, the coordinator of the cloud session; reversible).

- **Q1. Words of another person that git brought here (R6, F4).** Code can see that a words file is tracked, not whose it is. Ruled: (b) tracked words are left out of the pack, named in the print and left on disk; the page tells the person that their own words among them can be said again in answer to the two questions. Reason: "only the sender's own words go into a pack" is a decision already taken, and code keeps it without leaning on a step of the role; the edge exists only where a version before the release committed words. Not taken: (a) packed and named, the role deletes the rows of others.
- **Q2. A text edited by hand in one pack and not in the next** counts as two records (other content, R4); so does a record cleaned differently in two packs (the folder renamed, a newer secret table). Ruled: (a) accepted: counts over projects do not move, and a stored id would change every record writer.
- **Q3. A user name of one or two characters** is masked only in paths, and the print says so. Ruled: (a) as drafted (R7).
- **Q4. The second entry line** adds about 45 tokens (estimate, not verified) to every session of a project that sets the command up. Ruled: (a) kept: one road for every host; a host that lists its commands itself is a later data key, not this work.

## 8. Small choices closed by the designer

- The name `qa-collect`, not `collect`: a short common name can meet the project's own.
- The number is 26 characters of `rand.Text`, one standard function, in a plain text file.
- The packer has no limit on the whole file; a real record is about 1 KB (estimate), the reader's limit is 64 MiB.
- `task` and `story` are not carried (section 2).
- The ignore file is remade after a person deletes it, but an edited one is kept (R1).
- The print has no JSON form: no program reads it.
- The reader refuses a repeated key: a hand edit that pasted a section twice would drop rows silently.
- `group` of a return is packed for a person reading the file; the ranking does not use it.

## 9. Reading trail

Read whole: the plan, the brief (section 4 again after R1a, R2a and R5a), both recon files (the second to its end), `factory/RULES.md`, `factory/START.md`, `collect.go`, `collect_test.go`, `adapter.go`, `adapter_test.go`, `main.go`, `project.go`, `project_test.go`, `verbs_test.go`, `store.go`, `options.go`, `package_data.go`, `json.go`, `caller.go`, `changes.go`, `selfcheck.go`, `pages_check.go`, `claude-code.yaml`, `register-claude-code.golden`, `forge/TESTING.md`, `forge/calibration.md`. In part: `craft-pages.yaml` (to `critic_criteria`), `pages_check/run_test.go` (index checks), `dashboard/page.go` (`place`), `stop.go` (`set`), `arm.py` (`parse_register` by search), `calibration.py` (its head), `test_arm_prepare.py`, `mechanisms.json` (two rows), the frame spec's section 1. By search only: `test_score.py`, `forge/budgets.json`, `ci-jobs.json`, `forge/PRINCIPLES.md`, `blocks_test.go`, `codex.yaml` (through F10). Not read: `forge/FACTORY.md` (the recon's quotation of its section 8 is used), the branch of the story flow, `test_budgets.py`, `test_calibration.py`.

Load-bearing facts added by reading: `arm.py::split_block` takes exactly one block, so a second one in the default print would refuse every arm; `changes.go::git` drops inherited `GIT_` keys but the config ones and has a time limit; `TestStopHoldsEveryCommand` walks one list of arguments per command; `Store.access` refuses a link in any part of a name.

Not measured (no shell): the estimates of lines; `os/user` and the home functions on the CI systems (CS1 T8 measures them); the exact size of this file (`wc -c forge/specs/20261226-collect-skill-spec.md`).
