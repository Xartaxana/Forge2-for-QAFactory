# Where your tokens go

One page that answers three questions: how many tokens were spent, by whom, and on what. The other pages start at
[README.md](README.md).

## Making the page

```text
python -B forge/tools/spend.py
python -B forge/tools/spend.py --memory <a folder outside git>
```

This command runs only when you ask, and the button on [the board](board.md) runs it for you. When you have [named a repository for the counts](spend-devices.md), the close of a session counts too, without a page. It reads the conversations in the usual folders of Claude Code and Codex, not the copies in the memory folder. The first run reads all of them, so it takes
minutes; later runs read what changed, and everything again after a change of the price table or the price module. The counts are
shared by all projects of the computer, so two projects with different price tables make each other read everything.
A conversation whose transcript is gone keeps the tariff names it was counted with.

It prints the path of the page, the files, replies and damaged lines of this computer, how many files it read this time and
how many conversations it kept unread, and, when it has counts of other computers, a line that names them. When there is no price table, or the price module fails, it also says so, once for each reason.

It writes the page, and two things in the folder `.forge/spend` of your home folder:

- the counts: numbers, the names of models, agents and folders, and session ids; no title and no words of a conversation;
- a state file with titles and file paths, which stays on this computer.

`spend.py` sends nothing. For one page with the spend of several computers, through a private repository that you name,
see [token counts of several computers](spend-devices.md).

If that folder cannot be used, for example because it lies inside a git work tree, the tool says so, reads everything and
keeps nothing there.

The page is one file, `spend.html`. Open it from disk: it needs no server and asks the network for nothing. It has two
views, an overview and "Where the tokens go", with switches for the period, the cache, the fixed part and whose spend.

## Where it goes, and why never into the repository

The page lands in the memory folder: `memory-archive` beside your main checkout, or the folder named by `--memory` or by
the variable `FORGE_MEMORY`. Making `memory-archive`, or setting `FORGE_MEMORY`, also switches on the copies of your
conversations ([what the forge remembers](memory.md)). For the page alone, name any folder outside git with `--memory`.

The page holds the titles of your conversations and your spend. A folder inside any git work tree is refused, an ignored
folder too: an ignore line can be changed, and a repository can be public. An absent folder is refused, not created.

## Where the numbers come from

```mermaid
flowchart LR
  claude["Claude Code transcripts, workers included"] --> tool["spend.py"]
  codex["Codex session files"] --> tool
  journal["Journal of this project: tokens"] --> tool
  rates["Rate table and price module"] --> tool
  settings["project.json"] --> tool
  tool --> page["spend.html"]
```

A session of this project that has no transcript on this computer and no saved count, a cloud session for example, is counted from the
`tokens` of its [journal](journal.md). With the key `journal_tokens` of `forge/project/project.json` false, the journal
gets no new token counts; counts written before still show. New cloud sessions then come only through
[your private repository](spend-devices.md), and with that not set up either, the page says that they are not counted.

## What is counted once

One reply stands on several lines of a transcript and may be copied into another conversation. It is counted where it
first appears, by its message id. A journal's `tokens` is a running total, so the last value counts, and it is spread
over the days it grew on. A session with a transcript or a Codex file here, or with saved counts, is never taken from its journal.

A reply stays counted once it was read, even after your host deletes the conversation or one transcript of it. If the state
file is lost, replies of a deleted conversation that were copied into another one are counted twice, and a conversation that lost
one of its transcripts keeps only what the others hold.

When there are counts of the same conversation from two computers, the fuller copy, the one with more tokens, counts
whole. What only the other copy holds is not added. Reply ids are not part of the counts, so a conversation copied to
another computer under another session id, or a fork whose original only one computer has, is counted twice.

A Codex file holds a running total and no message ids: its growth is counted, file by file. A conversation that Codex
copied into a second file is counted in both.

## What a price is

The price comes from your project's rate table and price module, by the exact model. Speed, the size of the prompt, and
five-minute and one-hour cache writes each have their own rate, and each reply is priced at the tariff of its day. These
are list prices, not a bill. A conversation counted where there was no price table is priced at the base rate of its model.

A model with no rate row is shown apart, with its tokens, never as zero. With no price table, or a price
module that cannot be loaded, the page shows no money. A module that fails on some replies costs the price of those, not
the page.

The price module must offer two functions:

| Function | What it returns |
|---|---|
| `bucket(model, speed, prompt_tokens, path)` | the id of the rate row one reply belongs to |
| `compute(tokens, at=, path=)` | for `{id: token counts}` at the day `at`: `price`, `currency` and `rate_rows`, the date of the row used for each id; a `price` text that begins `unmeasured:` when it cannot say |

The token counts of one id are `in`, `out`, `cache_read`, `cache_write` (five-minute writes only) and `cache_write_1h`.

## What is an estimate

| Figure | How it is made |
|---|---|
| Shares by kind of content in the context, and by kind of output | by the size of texts; the transcripts record no such split |
| The share of a worker's role file | the size of the role file, up to the fixed part of the reply |
| The money of a cloud session | the base rate: the journal holds no speed and no prompt size |

Token counts are not estimates.

## What is not counted

- Chats outside Claude Code and Codex.
- Codex sessions kept in another folder than `.codex` in your home folder, such as those of the critic of another vendor.
- Cloud sessions that did not [send their counts](spend-devices.md#cloud-sessions), and conversations your host has deleted
  that were never read before, unless this project's journal holds their tokens. The page
  shows how many sessions of this project have no count, and adds nothing for them.
- Damaged lines, and replies with no readable time. Their number is printed.

## What a project sets

| Key of `forge/project/project.json` | What it does |
|---|---|
| `spend` | `{"groups": [{"name": "...", "folders": ["*pattern*"]}]}`, or null for no groups |
| `rates`, `price_module` | the rate table and the module that prices tokens; null for no money |
| `chat_language` | the language of the page |
| `journal_tokens` | whether the journal holds token counts |

The patterns are matched against the name of the session's folder, in the order written and in any
letter case; the first match wins, and a session with no match stands under "other folders". Codex and cloud sessions
stand under their own names, in no group. The page ships with English and Russian. Another language is one more
set in `forge/tools/spend-texts.json`; a label it lacks stays English.

An example of a group, invented:

```text
{"name": "bakery", "folders": ["*bakery*"]}
```

## What each block shows

| Block | What it shows |
|---|---|
| Head and foot | the period, the sources, when the page was collected |
| Tokens with cache | the sum, with or without cache, counted cloud sessions included |
| At API prices | the money, at the tariff of each reply's day |
| Replies, Sessions | replies and sessions of your computers, and active days |
| Cloud sessions | the sessions counted from the journal, and how many have no count |
| Agents | a ring and a list by agent; the coordinating session is named by the post its model is bound to |
| Models | the share of each model |
| What it would cost at API prices | money by model, and models with no price apart |
| Projects | tokens and money by group |
| Devices | tokens and money by computer, and when each was counted; shown with a second computer or a file left out |
| By day, Token structure | columns by day; input, output, cache write, cache read |
| The four tiles of the second view | context read again, replies over 200k, the workers' share and launches, cache written again |
| What lies in the context | shares by kind and by group, with the fixed part of Claude Code in or out |
| Context size, What the model writes | five sizes of context; seven kinds of output |
| Agents: launches | tokens, launches and mean context per agent |
| Most expensive sessions | the twelve Claude Code sessions with the most tokens, of those whose last day is in the period; one from another computer shows that computer and the day, unless this computer knows its title |
