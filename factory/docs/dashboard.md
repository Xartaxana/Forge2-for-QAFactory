# The dashboard and what requests cost

This page is about the dashboard: a local web page on what your requests did, how many tokens they used and what those tokens cost at list price. The overview of the product is [here](../README.md).

## What it is for

The dashboard answers questions you have after the work: which requests ran, what they tested, what they cost, how long you were waited for and what went wrong on the way.

It is one file, `.light-factory/dashboard/index.html`, below your project root. You open it in a browser. The page holds no script, and the commands start no server.

In the commands below, `factory` stands for the program under `.light-factory/factory/bin/` in your project. You can run them from the project folder, or ask the agent in your chat to run them.

## What the page shows

The page has four tabs.

- **Testing**: a view over the requests that tested the product, then one view per such request, with the verdict, bugs, tests and open questions that the request recorded.
- **Cost**: summary cards, weekly trends and the sections listed below.
- **Factory**: findings about the factory, what the factory still needs from your project, and figures on the work, such as hand-ins returned for rework.
- **Archive**: the names of the requests you or the page's own rule moved out of view, grouped by the month they closed; requests that are not closed stand first.

The cards on the Cost tab give the number of requests, the spend, a price per ticket, the tokens and the time spent waiting for you.

| Section of the Cost tab | What it shows |
|---|---|
| Trends | spend per week, and the share of the spend on requests that the main chat agent used, counted over the requests whose cost that week is known in full |
| Summary | requests, model requests, active time, waiting, tokens, list price and the dates of the rates |
| By request and stage | the same measures by stage, over the requests together and for one request at a time |
| By ticket | one line for a ticket, then its requests, then a line `no ticket` |
| By model, By day | model requests, active time, tokens and price grouped by model or by day |
| Token composition | tokens by kind, and the share of the prompt read from the cache |
| Top tools | the tools used by the most model requests, up to 10 |
| Waiting for the person | the count and length of the gaps that ended with a message of yours |
| Warnings | what the build could not read, and other notes about the figures |

The weekly charts cover the last 12 weeks, the archive included.

Active time is built from the gaps before model requests and the time the answers took to be written. A gap counts for at most 120 seconds. Waiting for you is counted whole, so a night shows as hours.

Some of the page's settings, such as the 12 weeks of the charts, are in `.light-factory/factory/data/dashboard.yaml`.

## Where the numbers come from

The program reads the journal of requests and the records of the requests below `.light-factory/`. The journal names the chat sessions the requests ran in.

For the tokens it reads the session files your agent host keeps outside your project. A shipped *host profile* says where they are:

- Claude Code: `~/.claude/projects/*/<session>.jsonl`, and the files of its subagents beside it;
- Codex: `~/.codex/sessions/*/*/*/rollout-*-<session>.jsonl`.

A model request in those sessions that falls outside the factory's requests is counted under `no ticket`. When some requests are archived and others are shown, the Cost cards and sections count such work only from the start of the earliest request shown, and the line reads `no ticket since` with that date; the weekly trends still count it all. Work just before a request starts, or after it ends, is counted with that request when no message of yours lies between.

If the session file cannot be found, the page does not show a zero. It shows `unmeasured` or `unknown`, with the reason, such as `session not found`.

## How a price is counted

A price is the number of tokens of a kind times the rate for a million tokens of that kind. The kinds are input, output, cache read, and two sorts of cache write. It is a list price: the page says it is not your subscription bill.

The rates are in `.light-factory/factory/data/rates.yaml`, one row for a model, a speed and a prompt size, with a date and a currency. The program takes the latest row dated on or before the day of the model request. When the rows are dated later, it takes the earliest one.

You can correct a rate with your own file, `.light-factory/dashboard/rates.yaml`. Write one row on a line:

```
- {"model": "<model id>", "in": 2, "out": 10, "cache_read": 0.1, "cache_write": 2.5, "cache_write_1h": 4, "currency": "USD", "tariff_date": "2026-01-01"}
```

A row needs a model, a currency and a date. Your rows for a model replace the shipped rows of that model, whatever their dates. If the file cannot be read, the page is built from the shipped rates and Warnings says so.

Amounts in different currencies are listed side by side and are not added together.

The page marks what it could not count:

- `unmeasured: <reason>` stands where there is no figure, for example `no rate for <model>`.
- `<amount> (incomplete: <reasons>)` is the part that could be priced, with what is missing from it.
- `<low> to <high>` is a range, used when the price depends on something the data does not settle, such as which sort of cache write it was.
- A cross in the `Data` column marks a line with something missing.

Server-side tool uses, such as a web search run by the model's service, have no rate and are named as a gap.

## When the page is built

The page is rebuilt when you run one of the commands below, and in the background when a request's end is recorded in the journal. That includes a request you stop. When your agent host gave the chat that stops it no session id, the stop can leave no end in the journal, and then the page is not rebuilt.

The background build has 60 seconds. If it fails or runs longer, the earlier page stays, and `build-error.txt` in the dashboard folder says why, unless that folder itself cannot be used. That line also stands under Warnings on a page you build later. `factory dashboard page` does not clear it; a background build that succeeds does.

`factory free status --task <id>` for a request that is finished, stopped or at a dead end prints a `cost: see` line with the place of the page.

## The commands

### Build the page

`factory dashboard page`

It reads the journal, the request records, your agent host's session files, the rates and your archive choices. It writes `index.html` and, for finished weeks, `weeks.json`. It prints `dashboard: built .light-factory/dashboard/index.html`.

When it cannot build, it prints `dashboard: not built: <reason>; if the dashboard folder is in the way, free it` and ends with an error. For example, when `.light-factory/dashboard` is a link or a file, the reason is `dashboard is a link or not a folder`.

A call with other words, such as a second argument that is not `--end`, is refused with `expected the verb page, archive or show` and the usage line.

With no journal of requests yet, a page is still built, and its warnings say `no request journal`.

### The background build

`factory dashboard page --end`

This is the form the program starts for itself when a request's end is recorded in the journal; its output goes to `build.log`. You do not need to run it. Run by hand, it builds the page under the 60-second limit and prints the same `dashboard: built` line.

When it cannot build, it prints `dashboard: not built: <reason>` and ends with an error. It also writes the reason to `build-error.txt`, unless the dashboard folder itself cannot be used.

### Move requests to the archive and back

`factory dashboard archive <id>...`

`factory dashboard show <id>...`

An `<id>` is a request id, or a ticket name, which stands for the requests filed under it. `archive` moves them out of view and `show` brings them back. The choice is kept in `archive.json`, and the page is rebuilt. The request records are not changed.

On success it prints `dashboard: moved to the archive: <ids>; built <page>` or `dashboard: shown: <ids>; built <page>`. It can add `also in the archive now:` with other requests that the page's own rule moved there because of this call.

An id or ticket the journal does not hold is refused with `no request or ticket`, the name and the usage line; a name that cannot be a ticket is refused with what is wrong in it. No choice from that call is saved. If `archive.json` cannot be used, the command says so, asks you to mend or delete it, and does not write over it.

## What you decide

The dashboard commands ask you no question. What you decide is this:

- **What stays in view.** Without your word, a request that is not closed is shown. Of the closed ones, the page shows the latest 5 that tested the product and the latest 5 of the others; older ones go to the archive. `archive` and `show` override this for the requests you name.
- **Which rates apply**, through your own `rates.yaml`.

Archived requests are left out of the Cost cards and sections and out of the views for single requests, and the page says how many are left out. The weekly trends still count them, and so do the findings and needs on the Factory tab.

## The files it keeps

The folder is `.light-factory/dashboard/`. When the program creates it, it puts a `.gitignore` with the line `*` inside, because the files hold amounts of money.

| File | What it is |
|---|---|
| `index.html` | the page |
| `weeks.json` | the figures of finished weeks that were counted without gaps |
| `archive.json` | your `archive` and `show` choices |
| `rates.yaml` | your rate corrections, if you write them |
| `build-error.txt` | why the background build failed; absent until a build fails, emptied by a good one |
| `build.log` | the output of background builds |

`weeks.json` keeps a past week when the host has since removed the session files. The page then shows the kept figure, and its hover text says `kept from` and a date. If the file cannot be used, the page says so and the program leaves it as it is.

## What it does not do and does not guard

- It is no bill. A subscription, a discount or a charge your provider makes outside the listed rates is not in the figure.
- It does not guess a price. A model with no rate has no amount. A total that includes it shows the priced part marked `incomplete`; when nothing in it has a price, it reads `unmeasured:` with the reasons.
- Warnings names the gaps and does not say which lines they touch, and a long list is cut. A price gap of an archived request is not there: the weekly trends still count that request, and the week's own words, shown when you point at it, name the gap. Read the price and `Data` cells too.
- It depends on the session files. If your host removes them, the figures of a request become `unmeasured`, apart from the finished weeks kept in `weeks.json`.
- It does not judge the work. The verdicts, bugs and tests on the Testing tab are what the agents recorded.
- While `factory stop` is in force, the dashboard commands are refused until you run `factory stop --lift`.
- The files are ordinary files in your project. The `.gitignore` keeps untracked files out of git; it does not stop anyone who can read your disk from reading the amounts.

The journal of requests and tickets is described in [journal.md](journal.md), and the findings shown on the Factory tab in [collect.md](collect.md).
