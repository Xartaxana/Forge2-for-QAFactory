# A39, second part: nodes N2 and N3 (L-370JGZ)

Second part of `forge/specs/20261231-access-denials-spec.md` (scope, invariants, N1, otherwise, edges, readers, forks), split off by the rule of CLAUDE.md on the size of a draft. A section number without a letter means that file.

### N2. The exit check asks about a denied place

`owns:` `factory/tools/opened/opened.go`, `factory/tools/opened/opened_test.go`, `factory/tools/free/changes.go`, `factory/tools/free/changes_test.go`, `factory/docs/free-request.md`, `factory/docs/story.md`, `factory/README.md`, `factory/START.md`. Starts after N1.

**2a. `opened.go`.** One walk, two readers. About 10 changed lines:

```go
// Allowed says whether her answers let rel change; Denied whether they close it. Of the standing rows that match it the last
// decides, so a later deny of a part closes that part of a wider allow, and a later wider allow opens it again.
func Allowed(standing []Row, rel string) bool { return decides(standing, rel) == "allow" }

// Denied: see Allowed.
func Denied(standing []Row, rel string) bool { return decides(standing, rel) == "deny" }

func decides(standing []Row, rel string) string {
	for _, r := range slices.Backward(standing) {
		if Match(r.Glob, rel) {
			return r.Option
		}
	}
	return ""
}
```

`Standing`: on an unknown branch no allow stands, as today, and every deny does that a later allow of the same glob and branch (or of `Any`) did not lift. The walk becomes:

```go
	if branch != Unknown && r.Branch != branch && r.Branch != Any {
		continue
	}
	last = append(slices.DeleteFunc(last, func(o Row) bool {
		return o.Glob == r.Glob && (branch != Unknown || r.Branch == Any || r.Branch == o.Branch)
	}), r)
}
if branch == Unknown {
	last = slices.DeleteFunc(last, func(o Row) bool { return o.Option != "deny" })
}
return last
```

Comment: "An unknown branch: no allow stands and every deny does that no later allow of its branch lifted (fail closed both ways)."

**2b. `changes.go`.** About 8 lines:
- constant `lineDenied` after `lineDeleted`, before `lineCount`;
- in `exitChanges` the places come from one read that keeps its error, and its count of damaged lines, so a store that cannot be read whole passes no plan output unasked (G7, the Architect's ruling):
```go
list, skipped, unread := opened.Read(s)
places := opened.Standing(list, opened.Branch(s.Project))
...
case unread == nil && skipped == 0 && madeHere(pl, c) && !opened.Denied(places, c.Rel):
```
- `changesShown` takes `places []opened.Row` and, for a listed file with `opened.Denied(places, c.Rel)`, appends `row.Lines[lineDenied]` to its name. Its three calls pass the standing rows;
- the comment of `exitChanges`: "`made`, those in a place the plan names for the request's own results and she did not deny".

Why code: without it the agent's own plan lifts the person's no, and a file in a closed place leaves with the results unasked (F8).

**2c. `docs/free-request.md`, Changed files.** Old: `or about the places the plan names for the results (a file deleted there is still asked about).` New: `or about the places the plan names for the results (a file deleted there, or one in a place where you answered `deny`, is still asked about).`

**2d. `docs/story.md` (Where results go) and `README.md`**, the same clause. Old: `a file deleted there is still asked about`. New: `a file deleted there, or one in a place where you answered `deny`, is still asked about`.

**2e. `START.md`.** Old: `A deleted file is never taken for a result`. New: ``A deleted file, or one in a place where you answered `deny`, is never taken for a result``.

**Expected behaviour.** A plan output in a denied place is in the question with its marker, and in the list shown at a stop. `keep` settles it as any other file. With no deny row, nothing changes.

**test:** strongest first, rows in existing tests:

1. `TestOutputsAreNotAsked`: the plan names `bugs/` and `closed/`, the person denied `closed/**`: `closed/a.md` is in `left`, not in `made`, and its shown name ends with the marker; with the deny line cut short, and with an `opened.jsonl` over its bound, every plan output is in `left`. `expected from:` R7, reviews F5, G7.
2. `TestStore`: with an unreadable `.git/HEAD` a deny stands, an allow does not, and a deny that a later allow of the same glob and branch lifted does not. `expected from:` the edge "branch unknown".

About 12 test lines (`estimate`).

**project differs:** globs are the person's own answers; no git: today's debt line. **free agent:** no worse. **Outside a flow:** same check on a free request and a story.

### N3. Craft pages and product docs

`owns:` `factory/craft/onboarding.md`, `factory/craft/questions-to-person.md`, `factory/docs/knowledge.md` (outside its generated block), `factory/docs/safety.md`. No code, no test. Starts after N1.

**3a. `craft/onboarding.md`, Recording.**
- Old: `or a key a row of your brief carries; anything else, a permission included, is a fact row)`. New: `or a key a row of your brief carries; anything else is a fact row)`.
- Old: `A permission kept this way informs later stages; it never passes a ban: a ban is passed only by their option at the ban.` New: `An act they allowed for good is a key row `allowed.<short name>`; a no to an act, a place or an access is stored at once as `denied.<short name>`, by the command in the turn that hands you their answer. In later requests a no binds, and a yes counts only as far as the reply itself names the act. Neither passes a ban: a ban is passed only by their option at the ban.`

**3b. `craft/questions-to-person.md`.**
- Where their answer acts. Old: `The factory stores it after the last gate, and they see it at the end. A permission kept this way informs later stages; it never passes a ban: a ban is passed only by their option at the ban.` New: `The factory stores it after the last gate, and they see it at the end; a no to an act, a place or an access you store at once, by the command that turn gives. A no lasts unless their words keep it to this request; a yes lasts only when their words say so. No row passes a ban: a ban is passed only by their option at the ban.`
- Their words after a question. Old: `Their free words never become a permission, an acceptance, a pass or a waiver.` New: `Their free words never become an acceptance, a pass or a waiver, nor a permission at a ban; which of their words permit an act that waits for them, your brief says under "What waits for the person's word".` (the sentence reviewed in `20261225-safety-phase3-spec.md`).

**3c. `docs/knowledge.md`.**
- Old: `The program keeps a value as a row. Four keys do more:` New: `The program keeps a value as a row. Six keys do more:`. After the `stops` item add:

> - `denied`: `denied.<short name>` holds something you refused for good: an act, a place, an access. Every step of every request is told these rows whole, whatever their scope, in a part of its own that says they bind.
> - `allowed`: `allowed.<short name>` leads to an answer in which you allowed an act for later requests too. The text tells the agent to read that answer and to act without asking only when it names the act. It never covers sending something outside.

- Old: `Three exceptions:`, new `Exceptions:`; in the same sentence old `and `areas.<name>` and `stops.<name>` are refused`, new `and `areas.<name>`, `stops.<name>`, `denied.<name>` and `allowed.<name>` are refused`.
- Old: `For `secret_patterns`, `areas` and `stops` with any other source`, new `For `secret_patterns`, `areas`, `stops`, `denied` and `allowed` with any other source`; in the same sentence old `names the default the work goes on with: shipped patterns only, one area, or both stops.`, new `names what holds without the row.`
- The `stale` part. Old: ``For `areas`, `secret_patterns` and `stops` a `set` whose source is not an answer is refused first``. New: ``For `areas`, `secret_patterns`, `stops`, `denied` and `allowed` a `set` whose source is not an answer is refused first``.
- How knowledge reaches a request, a new paragraph after the table:

> Rows under `denied` and `allowed` stand in every brief besides, whole, from every scope. If the knowledge file cannot be read, the brief says that what you forbade is not known. A no is stored when you give it, not at the end of the request, so it stays if the request is stopped. To lift it, say so in a request: the agent asks you once, and your answer ends the row.

- What you decide: old `- The values of `secret_patterns`, `areas` and `stops`.` New: `- The values of `secret_patterns`, `areas` and `stops`, and what stands under `denied` and `allowed`.`
- What it does not do: old `- A row grants no right. It cannot permit a write, and a command stored as a value is not run by the program.` New: `- A row grants no right by itself. An `allowed` row only leads to your answer. No row permits a write, no row stops an agent, and a command stored as a value is not run by the program.`

**3d. `docs/safety.md`, What you decide and where the program asks you.**
- Changed files. Old: `for those that no permission or plan covers it asks you `keep` or `undo`.` New: `for those that no permission or plan covers, and for every one in a place where you answered `deny`, it asks you `keep` or `undo`.`
- A new paragraph after it:

> **What you forbade for good.** When you refuse an act, a place or an access in an answer, the text tells the agent to keep it in project knowledge at once, and every later step is told not to do it and not to ask again. Work that needs it is left undone and named. The program cannot stop an agent that does it all the same: only the rights of your environment can. A known limit: the program does not read a no about files that you gave in words. If an agent breaks such a no in a place its own plan names for results, you are not asked about the file; it stands among the results. Your answer `deny` to a question about changing files has no such gap. Not kept for later requests: a no in the text of a request itself, or one given after the request has ended.

**project differs:** n/a -- package-internal; the pages name no project form. **free agent:** no worse. **Outside a flow:** the craft pages serve any agent that opens them.

**3e. `forge/FACTORY.md`** (the Architect's ruling; written by the Lead, no node of `factory/`; the owner sees the three edits listed in the pull request). Each names the new case in the document's own language:

- "Хуков у фабрики нет": after `и за места, которые план запроса назвал для результатов,` add ` а также обо всём, что изменилось там, где вы ответили deny,`.
- "Защита действует в любой среде": old `перед закрытием ответа, и спрашивает вас (абзац`, new `перед закрытием ответа, и спрашивает вас, в том числе о местах, где вы ответили deny (абзац`.
- "Красная зона": after `и вне мест, которые план запроса назвал для результатов` add `, а также о любых там, где вы ответили deny`.
