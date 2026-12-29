# The token spend page as a forge tool: the Architect's decision (28.12.2026)

The owner asked whether the page that shows her token spend can become part of the forge, read what it needs and said to hand it to the forge's Lead together with L-724SKE (the record W-924SKE). This file is the frame the designer drafts the spec from; it decides the seams and leaves the file layout to the spec.

## What exists today

Five scripts and a page template in the folder `token-usage` of the owner's home folder on her computer, outside any repository:

- `detail.py`: one pass over every Claude Code transcript of the computer (subagents included) and the Codex sessions. It counts a reply once by its message id, prices it at the API's list prices from `measure/rates.yaml` (speed, prompt-size tier, 5-minute and 1-hour cache writes apart), shares its input side between the kinds of content that lay in the context, and tags it with a project group by its transcript folder.
- `build2.py`: builds the page from that pass and estimates the cloud sessions from the journals and the retro files.
- `page.html`: the template, two views: the overview (tokens, dollars, agents, models, days, projects) and where the tokens go (the context by kind, with a switch that removes Claude Code's own fixed part).
- `window.py` and `drill.py`: a time window against the plan-limit readings, and a drill-down by file and command.

What it showed on 28.12.2026 (30 days, this computer, carrier: `build2.py` output): forge 2 is 92.2% of the spend. The sums themselves are the owner's usage and stand only on the page, never in this repository.

## Decisions

1. Home. The page is a forge tool, not a project tool: it reads the transcripts of any project. What belongs to a project comes from `forge/project/project.json`: the rate table (`rates`), the price module (`price_module`), the journal folder, and the project groups as data (a list of folder patterns with a group name), never as code.
2. One reading road. `forge/tools/band.py` is the forge's one transcript road for cost and `measure/tools/price.py` the one price function. The collector uses both; the page's own reader and its own rate lookup in `detail.py` do not move in. Where the share by kind of content needs more than `band.py` gives, `band.py` grows, and no second reader appears. The designer measures first what `band.py` already returns per reply.
3. The output is private. The built page and its data are the owner's usage and the repository is public: the tool writes them outside the tree or into an ignored folder, never into a tracked path, and a test holds that.
4. Language. Tool text is English. The page's labels are data, chosen by `chat_language`, with English as the default; the Russian labels of today's template are the first set.
5. Cloud. The page's cloud part is an estimate until the journal records tokens by role and model (L-724SKE). L-724SKE lands first; the page then reads those lines, and what is still estimated says so on the page.
6. No hook and no CI job. The tool runs on request and takes several minutes over a few gigabytes of transcripts. Its mechanism row: protects the owner's and the Architect's view of where tokens go; origin: the analysis of 28.12.2026, which found Claude Code's fixed part at 39.5% of the main sessions' input and 68% one-call replies; cost: one run on request, paid by whoever asks; nothing owes its run, so no skip question.
7. No goal document. This is a carry of working scripts into the forge's tools, not a new idea; a spec by the designer is owed (more than three files).
8. Outside this task: the plan-limit readings (`window.py`) and the drill-down (`drill.py`), which L-723SKE and L-724SKE already name.

## Acceptance

- A reference run: on the owner's computer, on the same day, the tool's 30-day totals equal those of the scripts it replaces: tokens by kind exactly, dollars to the cent per model. A difference is explained in the hand-back or the work is returned.
- The page is a UI result: the witness is a screenshot of both views, and the switches are driven.
- A narrow test of the collector on a fixture transcript: a reply written twice is counted once; a reply with a 1-hour cache write is priced by its own rate; a model with no rate row is shown apart, never as zero dollars.

## What the builder needs

The scripts are not in the repository, so the work is for a local builder on the owner's computer, which reads them in that folder as the reference; a cloud session cannot. The Lead decides whether a copy travels with the spec.
