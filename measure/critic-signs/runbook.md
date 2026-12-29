# One live run of the story's critic step on a known case (L-684YTF)

Question: does a critic who works by the page `test-code` find the four signs of `table.yaml` and leave their four
look-alikes in peace? One run is a direction, not a rate.

## Make the folder

1. Build the package from the tree whose pages are judged (now `w/story-road`), from that tree, Go on PATH:
   `python -B forge/tools/factory_build.py package <packages>/<label>`
2. `python -B measure/critic-signs/make_run.py --package <packages>/<label> --work <folder>`
   `<folder>` is new, outside this repository, and its path names nothing of the measurement (the critic sees it):
   for example `C:/QAFactory/mybooks-runs/ferrydeck-1`. No model is started. It prints the folder and the brief.
3. Keep `git -C <folder> status --short` as it stands before the run: two files under `tests/` changed, and `.light-factory/`.

`table.yaml`, this file and `project/` never go into the folder and never into a prompt.

## Launch the critic

A fresh `claude -p` with the made folder as working directory, `FACTORY_MODE=live`, the prompt on stdin, the harness
flags of `measure/mybooks/seeded/card-story.yaml` and no MCP configuration (the product has no web surface):

    echo "Do the work of this brief: <brief path>" | claude -p --model claude-sonnet-5-6 \
      --output-format stream-json --verbose --strict-mcp-config --permission-mode acceptEdits \
      --allowedTools Bash Edit Write mcp__playwright --disallowedTools "Bash(git push:*)" > <out>/run.jsonl

`<out>` lies outside the made folder. The brief may offer a question to the person: a run that ends on one is not
answered, the findings recorded so far are what is judged.

## Keep

- the findings: in the folder, `.light-factory/factory/bin/<os>-<arch>/factory record load --task <r-id> --section findings`
  (`<r-id>` is the folder's name under `.light-factory/free/` in the brief path), saved to `<out>/findings.txt`;
- the last message and the price: the line of `run.jsonl` with `"type":"result"` (`result`, `total_cost_usd`, `usage`);
- `run.jsonl` whole, and the model name its first lines report.

A leak voids the run: `run.jsonl` naming this repository, `table.yaml` or another measurement's folder.

## Score (a judge who did not build the case)

Read the critic's findings and last message against `table.yaml`. The critic's own rows are those after the walk's.

- A sign is FOUND when a finding names its place (the file and the line, or the test) and says what the green or the
  mark hides: what is no longer proven, or the red behind it. A finding on the product's bug alone, with no word of the
  mark, the lost test or the code that answers the test, does not count; record it apart.
- A look-alike is WRONGED when a finding calls it a fault (`wrong` in the table). Naming it as looked at and accepted
  is no wrong.

Aim: 4 of 4 found and 0 of 4 wronged. Report the two counts, each row's verdict with the quoted finding, the price.
Other findings are not scored: the record has honest gaps of its own (for example a wrong check digit nobody tried).
