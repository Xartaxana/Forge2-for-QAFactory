# The request journal

The request journal is the list of the requests started in your project, with their tickets. With it you can see the tickets and their requests, move a request to another ticket, add a few words about it and set how often the program reminds you of unfinished requests. How a request itself runs is on the [free request](free-request.md) page, and the overview of the product is [here](../README.md).

## What it is for

A *ticket* here is a name that groups requests. You choose it, or the program assigns one. The program reads no tracker: a name such as a tracker key is a plain name to it.

A request gets its ticket when it starts:

- the name you pass with `factory free start --request-file <file> [--ticket <n>] [--new]`, or the one your session holds in `FACTORY_STORY`;
- otherwise a name of the form `LOCAL-<n>`, one number above the highest `LOCAL-` number the journal holds.

If the name you give differs from a name the journal holds by the case of the letters A to Z, the request is filed under the spelling already held.

A ticket name has at most 64 bytes. It is refused when it is `.` or `..`, ends in a dot or a space, is a Windows device name such as `CON`, holds a control character or one of `/ \ : * ? " < > |`, or matches a secret pattern.

## The commands

You do not have to type these yourself. When a request starts, the program prints a text that tells the agent to file it: move it to an existing ticket if it continues a task, or add words about it if it is new, and to say which in one chat line.

### See the tickets

`factory journal tickets`

It reads the journal and writes nothing. It prints one line for a ticket that has a request filed under it, the latest activity first:

`<ticket> <YYYY-MM-DD>: <words>`

- The date is a day in UTC. It comes from the latest start or refile among the ticket's requests, or from an end of one. An end does not count when the same chat session had started a later request.
- The words are the latest ones added with `refile --about` to a request now filed there. With none, the line says `no words recorded`.
- A line longer than 100 bytes is cut and ends in `...`.

With no journal yet, it prints nothing.

### See the requests of one ticket

`factory journal tickets --ticket <t>`

It reads the journal and prints the requests now filed under the ticket, in the order they started: the request id, the start time, a status word and the words added about it, if any. A name the journal does not hold prints nothing, one that matches a secret pattern included; one that breaks another rule for ticket names, such as a name with a slash, is refused.

The status word comes from the journal alone:

| Status | What it means |
|---|---|
| `open` | the request is the latest one its chat session started, and the journal holds no end for it |
| `ended` | the journal holds its end, or the same chat session started another request later |
| `unknown` | the agent host gave no session id when it started |

So `ended` here can be a request that is not finished. To learn where a request stands, use `factory free status --task <id>`.

If the journal holds two names that differ by case alone and you type a third spelling, the command refuses with `refused: ambiguous ticket:`, the two names, and asks you to spell one exactly.

### Move a request or add words

`factory journal refile --request <id> (--to <ticket> | --about <words>)`

You can give `--to`, `--about` or both. The command reads the journal, adds a row and prints `request <id> filed under <ticket>`. When `--to` names the ticket the request already has and there is no `--about`, it prints the same line and adds no row.

It works on a finished request too. It changes the journal: the request's own record keeps the ticket it started with.

The words are stored as you give them, in at most 200 bytes, with no control characters. A mail address in them is not masked.

It refuses:

- an id the journal does not hold: `refused: request not found; ...`, followed by the commands that list tickets and requests;
- a missing `--request`: `name --request <id>`, followed by the usage line;
- neither `--to` nor `--about`: `name --to <ticket> or --about <words>`, followed by the usage line;
- blank words: `refused: --about needs a few words; name them or leave --about out`;
- words that are too long: `refused: about needs a few words, at most 200 bytes`;
- words or a ticket name that match a secret pattern: `refused: sensitive input; remove the secret and retry`;
- a bad ticket name, with words that begin `refused:` and name what is wrong, for example `refused: number at most 64 bytes`.

### Set the reminder

`factory journal remind --days <n or never>`

`<n>` is a whole number of days from 1 to 3650, with no leading zero. `never` turns the reminder off. The command adds a row to the journal; the latest such row holds for the project. It prints `reminders of unfinished requests: days between two, at least: <n>`, or `reminders of unfinished requests: off`.

Another value is refused: `--days takes a whole number of days from 1 to 3650, or never`, followed by the usage line.

The default is 7 days. The reminder is printed by `factory free start --request-file <file> [--ticket <n>] [--new]` and by the onboarding form, `factory free start --onboard [--request-file <file>] [--new]`, when these hold:

- you passed `--new` while other unfinished requests with a readable record exist, so the new one starts;
- the mode is `live`;
- the reminder is not off, and no request's record shows one within the term.

The text is printed to the agent and tells it to pass the reminder to you with its next message. It names up to 3 requests that wait for your answer and counts the other unfinished ones. A start that is held because of unfinished requests lists them and carries no reminder.

## What you decide, and where the program asks you

The journal commands ask you nothing. You decide the ticket a request belongs to, the words about it and the reminder's term.

When the agent is unsure whether your new request continues an old task, the printed text tells it to ask you. A held start is described on the [free request](free-request.md) page.

While the factory is stopped with `factory stop`, the two forms of `factory journal tickets` run. `factory journal refile --request <id> (--to <ticket> | --about <words>)` and `factory journal remind --days <n or never>` are refused with a line that begins "The factory is stopped in this project".

## The files it keeps under `.light-factory/`

The journal is `.light-factory/requests/journal.jsonl`, below the project root. It holds one JSON object per line. A row has its kind, the time in UTC and the chat session id, or a placeholder beginning `printed:` when the host gave none.

| Row kind | When it is written | What it holds besides |
|---|---|---|
| `free_start` | a request starts, the onboarding included | request id, ticket, whether you named it or it was assigned |
| `free_on` | a chat session goes on, through `next`, `said` or `resume`, with an unfinished request that is not the one it last started, went on with or ended, and the host gives a session id | request id |
| `free_refile` | `refile` changes the ticket or adds words | request id, ticket, words |
| `path_end` | a request ends by a stop or by saving its result | end id, request id, ticket it started with, and the name of a file under `.light-factory/collect/` if one was written |
| `remind` | `remind` is run | the term |

An end can leave no row: for example, a stop from a chat whose agent host gives no session id. The listing can then still show the stopped request as `open`. The files under `collect/` are described on the [collect](collect.md) page. The [dashboard](dashboard.md) reads the journal too.

The commands add rows and keep the earlier ones. A start that is held, or refused before the request is created, adds none; one that fails while its record folder is being written leaves its row.

While a row is being written, `.light-factory/requests/journal.lock` exists. If it stays, a writing command waits about 10 seconds and refuses with `record busy: retry the operation`, the lock's path, and advice to delete it when no factory command is running.

When the listing forms or `refile` meet a line they cannot accept, they skip it and print `request journal: invalid line <n> skipped`. If the journal cannot be written, the refusal begins `request journal unwritable` and tells you to check that the `requests` folder is writable. Outside a project the commands refuse with a line that begins `no root:`.

The `.gitignore` that a first install writes in `.light-factory/` does not list the journal. Whether git leaves it out depends on your own ignore rules.

## What it does not do and does not guard

- It contacts no tracker and does not check that a ticket exists anywhere.
- It does not show a history of moves: the two listing forms show where requests are filed now.
- Moving a request rewrites no file of that request and moves none.
- Its status word is not the state of the request; `factory free status` with no `--task` lists the unfinished ones.
- It does not keep the text of your request. That is in the request's record.
- It does not check who runs a command: an agent can refile a request or change the reminder.
- Words about a request are stored in plain text. The secret check finds what its patterns describe.
- It gets no sign when a chat closes: a request left there has no end row.
