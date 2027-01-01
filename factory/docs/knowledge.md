# Project knowledge and onboarding

Project knowledge is what is kept about your project from one request to the next: how it builds and tests, where its stands are, its rules, and what you said about them. It is there so that a later request does not start from nothing or ask you the same thing again. It is first collected in a step called onboarding. The overview of the product is [here](../README.md).

## What it is for

A fact is stored as a *row*. A row has a number (`KN-<n>`), a text, a source that says where the fact comes from, and a *scope* that says where it holds. Rows are handed to the stages of a request with a label that says they tell how to work and grant no rights.

You do not have to type the commands below: most rows are written by the program when a request ends. You, or an agent you ask, can run the commands to look at what is kept or to correct it. The program cannot tell which of the two typed a command.

## Onboarding

`factory free start --onboard [--request-file <file>] [--new]`

This starts a request of its own with one step, "getting to know the project". A request file is optional. What you write in it is passed on as leads to check in the project. After the start, the request goes on with `factory free next` like any other; see [the free request](free-request.md).

The text of the step tells the agent to read the project, to run, change and send nothing, and to ask you what the project cannot show. The checklist it follows is a craft page (see [craft pages](craft-pages.md)). Its topics are:

- the product, its users, and how it is built;
- rules for autotests, test data and test cases;
- commands and stands;
- the surfaces a person sees, and the sources of requirements;
- where results and bugs go and which documents a task must leave;
- the team's rules and the areas of the product.

The text also tells the agent to keep access details by variable name, not by value.

**What you are asked.** The text tells the agent to ask in one turn, with numbered questions and the answers it foresees. The program accepts one ask with numbered questions in the onboarding request, and at most 10 questions in all under one onboarding version. A permission to change test files or write documents is asked separately, counts as one of the 10, and you answer it with `allow` or `deny`. An ask that would pass 10 is refused with words that begin `free: the onboarding asks at most 10 questions in all`. A second numbered ask in the same request is refused with `free: the onboarding asks once, all its questions in one ask, and has asked`.

**Production and other teams' addresses.** The text tells the agent never to change anything on production, and not to look at it until you ask for that by the stand's name. It asks about a stand only when it found one that may be production, and about addresses only when some look like another team's or company's, each by its name. An address is off limits only when you say so. If you say that none is, that is kept as a yes for good: in this request and later ones the product may call these addresses in testing, and the agent may send them what the testing needs, without asking again; your results, bugs and messages still go out only by your word. If you do not answer, the stand is left alone and named as not known yet, and the agent asks before it sends an address anything itself. If you say that a stand is not production, that is kept when the request finishes, and later requests may test there; if the request is stopped first, you are asked again when a request needs the stand.

**What it leaves.** The text tells the agent to write `onboard.json` with an outcome for each topic and the rows it found. When the request finishes and `onboard.json` can be read, the program writes the rows into project knowledge and then a mark that the project is onboarded. It prints the numbers of the rows written, the rows it did not write with the reason, and, for rows taken from your answers, what it kept: `kept from your answer <n> -- say so in any request if this is not what you meant`.

The program checks the form of `onboard.json`, not whether the facts are true. A problem sends the step back once. What is still wrong after that is printed as a `debt` line and the request goes on, so a project can be marked as onboarded with topics missing or with no rows at all. If `onboard.json` is still missing or is not valid JSON, or `knowledge.yaml` cannot be read, the request also ends as `done`, but no mark is written and a line that begins `not saved (onboard)` says why. With no mark the project counts as not onboarded; the next paragraph says what that means. Read the end of the onboarding and run `factory knowledge list`.

**If it is skipped.** There is no option that skips it. Until the mark exists, `factory free start --request-file <file>` is refused. The refusal says that the program first gets `to know a project once before its first request`, and it names the onboarding command to run. An onboarding you stop before its end leaves no mark. If `knowledge.yaml` exists but cannot be read, the missing mark does not refuse an ordinary request.

**A second time.** A project that has the mark is refused another onboarding, with words that begin `free: this project was onboarded (request <id>, onboarding version <v>)`. The refusal says that a newer onboarding version of the program is what opens it again.

**When nobody is asked.** With `FACTORY_MODE` set to `night` or `comparison`, a numbered question of the onboarding is recorded and not put to you, a permission question is refused, and the onboarding can finish and be marked without your answer.

## The knowledge commands

The usage line of the program is:

`factory knowledge add | list [--all] | set <key> | stale <id>, each with its --option value pairs`

A refused command changes nothing in the file. A wrong form, such as a missing key or id or an unknown option, ends with exit code 2; the refusals about the content that are quoted below end with 1.

### `factory knowledge add`

Records a fact in your words or the agent's. It reads the knowledge file, adds a row, writes the file and prints `ok KN-<n>`.

| Option | What it takes | Needed |
|---|---|---|
| `--text` | the fact, at most 2000 bytes; `-` reads it from standard input | yes |
| `--source` | where it comes from (below) | yes |
| `--scope` | `project` (default), `stand:<name>` or `area:<name>` | no |
| `--supersedes` | the id of a live text row of the same scope that this one replaces | no |

A source takes one of three forms:

- `found:<path>` is a file or folder that exists, reached from the project root; a path outside the project, such as a sibling repository's, is accepted, a path inside the `.light-factory` folder is not. An absolute path inside the project is stored relative to it.
- `page:<address or name>` is meant for a page outside the project folder, such as a wiki page. The program does not open it.
- `answer:<task>/<n>` is question `<n>` of request `<task>`, once it has a reply.

If the stand or area of the scope is not known to project knowledge, the row is not refused, with one exception: a `secret_patterns` row is refused at any scope but `project`. Otherwise it is kept at `project` with the place written in front of its text, and a second line says `kept at project: <scope> is not known`. Any other text given as the scope, except `request` and `this request`, is kept the same way. A stand is known through the keys `stand.name` and `stand.variants.<v>.<field>`, an area through the key `areas`.

Refusals include `nothing to record: give --source <source>`, `--text is over 2000 bytes: a longer text is a paste, not a fact`, a source message that begins `a source is a place reached from the project root`, `a fact for this request only is not stored` for the scope `request`, and `no live entry <id> with this key and scope to supersede`. The command does not check whether the same text is already there.

### `factory knowledge set <key>`

Records a value under a name, for example `commands.test`. It takes `--value` and `--source`, both needed, and `--scope`. At `project`, and at a stand or area that is known, a new value of a key of the table replaces the earlier one of that scope, unless that one came from your answer. It prints `ok KN-<n>`.

The keys come from the table `.light-factory/factory/data/knowledge-keys.yaml` of the installed copy:

<!-- generated: knowledge-keys -->

| Key | Fields | Source accepted |
| --- | --- | --- |
| commands | build, run, test, screenshot | any |
| stand | address, liveness, build_identity, build_identity_timeout_s, variants.\*.address, variants.\*.build_identity, name, sharing, reset, variants.\*.sharing, variants.\*.reset | any |
| secret_patterns |  | person |
| areas |  | person |
| stops | story_sources, story_plan_check | person |
| denied | \* | person |
| allowed | \* | person |

<!-- /generated -->

A name is `<key>.<field>`, or the key alone where the row lists no field; `*` stands for a variant's name. `any` accepts each of the three source forms, `person` only `answer:`.

The program keeps a value as a row. Six keys do more:

- `stand`: `stand.name` and the variant names make stand scopes known.
- `secret_patterns`: adds your pattern, a regular expression, to the secret check; see [safety](safety.md).
- `areas`: makes area scopes known; the value is names separated by commas, or `none`.
- `stops`: `stops.story_sources` or `stops.story_plan_check` with the value `lifted`, the only one taken, lifts that stop of [the story](story.md) for good. Only the `project` row counts. By hand, after your answer: `factory knowledge set stops.story_plan_check --value lifted --source answer:<task>/<n>`. To get the stop back, tell the factory in words, as [the story's page](story.md) says; how a row from your answer is ended by hand stands under `factory knowledge stale` below.
- `denied`: `denied.<short name>` holds something you refused for good: an act, a place, an access. Every step of every request is told these rows whole, whatever their scope, in a part of its own that says they bind.
- `allowed`: `allowed.<short name>` leads to an answer in which you allowed an act for later requests too. The text tells the agent to read that answer and to act without asking only when it names the act. It covers sending something outside only when you allowed it for named addresses, and then only what the testing you ask for needs; results, bugs and messages to people wait for your word each time, and nothing on production is ever changed by it.

A key or field outside the table is kept as a text row `<key>: <value>`, and the program prints `stored as entry KN-<n>:` followed by a note that nothing of its own reads that key. Exceptions: `secret_patterns.<name>` is refused with any source, and `areas.<name>`, `stops.<name>`, `denied.<name>` and `allowed.<name>` are refused unless the source is your answer.

For `secret_patterns`, `areas`, `stops`, `denied` and `allowed` with any other source the refusal begins `<key> is set only from the person's answer` and names what holds without the row. A secret pattern that does not compile is refused with `not a usable secret pattern`, and it is accepted at the scope `project`.

### `factory knowledge stale <id>`

Ends a row that is no longer true. `<id>` is `KN-<n>`, or the name of a key; a key name is looked up at `project` unless `--scope` names another scope. `--why` and `--source` are needed. It adds a record that the row ended and prints `ok <id>`. The earlier record stays in the file.

It refuses an unknown row (`no live entry for "<id>"`), a key that lives at another scope (`no live value in this scope, available levels: ...`), and, but for the case named below, a row whose source is your answer:

`KN-<n> is from the person's answer (answer:<task>/<n>) and stays: only a new answer of theirs changes it`

`factory knowledge set <key>` never replaces such a row: it is refused, or it adds another row beside it. `factory knowledge add` with `--supersedes` naming such a row is refused too; the message can also be `no live entry <id> with this key and scope to supersede`. For `areas`, `secret_patterns`, `stops`, `denied` and `allowed` a `set` whose source is not an answer is refused first, with the `set only from the person's answer` words. To change such a row, say so in a request. `factory knowledge stale KN-<n>` ends it when you name the row by its number, not by its key, and `--source` cites an answer you gave in a request that has not ended; `factory free status` and the last print of that request then name the row as no longer kept. This is how a row under `denied` or `allowed` is ended, at once. Any other row from your answer can also be replaced or ended by what a stage writes from your new answer; the program saves that when the request finishes.

### `factory knowledge list`

With no option it prints the live rows, whole, of every scope, inside a data block, then two lines of guidance for agents. A row ends with its source in parentheses, or `(their answer)`. A row of another scope than `project` has the scope in parentheses in front of its text; a need has `(not known yet)` before that.

`factory knowledge list --all` prints the whole history as one line of JSON, including ended rows and the onboarding mark. Another option is refused.

## How knowledge reaches a request

When a request starts and the project has rows of scope `project`, the program copies them into `knowledge.md` in the request's folder. Then the briefs carry rows like this:

| Step | What its brief carries |
|---|---|
| onboarding | the live rows of every scope, whole |
| planning | the `project` rows from your answers, then an index of one short line per `project` row and a row count per other scope |
| doing the work, checking, the final answer | the rows the plan names, if their scope is `project` or one the plan names; the rows of the scopes it names; and the `project` rows from your answers; the final answer also gets the index |
| each step of [the story](story.md) | every row of each stand and area, and the `project` rows from your answers |

Rows under `denied` and `allowed` stand in every brief besides, whole, from every scope. If the knowledge file cannot be read, the brief says that what you forbade is not known. These rows do not wait for the end of a request, and the program refuses them in a stage's file: the text has the agent keep a no, or a yes for good, when you give it, and end the row when you lift the no or take the yes back, so your word stays if the request is stopped. To lift a no, say so in a request: the agent asks you once, naming the no, and your answer ends the row. Where a no and a yes stand on one act, the no holds, and the text has the agent name both to you. `factory free status` and the last print name each row your answers in that request stored or ended.

A plan that names an unknown scope or row id is handed back once. If it comes back the same, an unknown row id is dropped, and an unknown scope leaves the request at a dead end: in the default mode, `live`, it waits for your choice, `retry` or `stop`, and in the other modes it stops. When the first step after the plan is handed out and the project has rows, the program notes how many of them that step was given. `factory free status` and the last print show it: `knowledge handed: <n> of <m> rows`, where `<m>` counts the rows of every scope at that moment. A request that ends with the plan's own answer prints no such line.

A request also adds knowledge. A stage can write what it learned into its own file: facts, key values, ends of rows, and *needs*. When the request finishes, the program saves the rows that rest on your answers in it, those of one answer from one file; an end of a row that cites such an answer is saved from whichever file holds it. Of the others it saves only the rows of one closing file, which is `save.json`, `work.json`, `plan.json` or, in an onboarding, `onboard.json`; one of them that stands only in another file is left out without a message. A need is something not known yet; it is listed as `(not known yet) ...` with what is done until then, and the [dashboard](dashboard.md) lists the open ones. The program does not save a fact whose text is already live, and says `knowledge not written` with the reason. The same value given again under a key of the table can be saved as a new row.

## What you decide, and where you are asked

- The onboarding questions. Answer in your own words.
- Permission to change files, `allow` or `deny`. It is kept in `.light-factory/opened.jsonl`, not in project knowledge.
- The values of `secret_patterns`, `areas` and `stops`, and what stands under `denied` and `allowed`.
- Whether a row is right. Read the lines printed at the end of a request; correct a row with the commands above, or, if it came from your answer, say so in a request.
- Whether the knowledge file goes into git. The ignore file that a first install writes in a git repository does not name it, so git can pick it up.

## The files it keeps

Paths are relative to the project root.

- `.light-factory/knowledge.yaml` holds project knowledge and the onboarding mark. Its content is JSON. It is a history: a change adds an event, and the live rows are computed from the events. The number in `KN-<n>` is the event's position, so numbers have gaps.
- `.light-factory/free/<id>/knowledge.md` is the copy taken for one request.
- `.light-factory/free/<id>/onboard.json` and `questions/` hold what the onboarding wrote and asked.

If `knowledge.yaml` cannot be read, the knowledge commands fail and the briefs say `project knowledge: unavailable`. The message tells you to move the file aside, that the onboarding mark goes with it, and to record what you need again. A file over 1 MiB counts as unreadable, and a write that would pass that size is refused. Moving the file aside also removes the onboarding mark, so the next ordinary request is refused until the project is onboarded again. Your own secret patterns are gone with it until recorded again. Questions asked in the earlier onboarding still count toward the 10.

## What it does not do and does not guard

- It does not check that a fact is true. A `found:` source is checked for existing, not for saying what the row says; a `page:` source is not opened.
- The secret check works by patterns. Text, source, scope, key, value and the reason of `stale` that match a shipped pattern or one of yours are refused with `secret detected: mask the value before recording it`. A secret that no pattern describes is stored.
- A pattern you add later masks matching text when the program prints a row. The text already in the file stays as it was.
- It deletes nothing: ending a row keeps its history.
- It does not search or rank rows.
- A row grants no right by itself. An `allowed` row only leads to your answer. No row permits a write, no row stops an agent, and a command stored as a value is not run by the program.
- The source `answer:<task>/<n>` shows that the question got a reply, not that the row says what the reply said.
- While the emergency stop is set, the knowledge commands are refused; see [safety](safety.md).
