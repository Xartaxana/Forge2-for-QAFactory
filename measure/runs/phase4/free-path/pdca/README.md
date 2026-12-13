<!-- card: A47, A48, A49, A50 -->
# Free assignment and handoff, 13 December 2026

This is a manual review of the [acceptance examples](../../../../../forge/specs/20261212-free-pdca-spec.md) and a local exercise of the installed CLI on synthetic inputs. The examples describe the decisions the assignment supports. The CLI checks address the delivered text, recorded events and local files. Agent performance, human review quality and actual overhead remain unmeasured. There was no live project, flow, paid model trial or comparison run.

## Assignment and reader checks

The [card](../../../../../forge/specs/20261212-free-pdca-cards.md) asks to “compare parsed rows, LF, ASCII, bytes and cost” and to “Walk 1–3.” The expected text is the single quoted English assignment under R1. The checks below use the pre-pilot data from a80ea6e2 and the current [E keys](../../../../../forge/specs/20261212-free-path-blocks-spec.md). Run from the repository root with Python 3. The negative control drops the free row from an in-memory copy.

```python
import json
import re
import subprocess
from pathlib import Path

base = Path('forge/specs')
spec = (base / '20261212-free-pdca-spec.md').read_text(encoding='utf-8')
r1, = [line[2:] for line in spec.splitlines() if line.startswith('> You handle ')]
name = 'factory/data/assignments.yaml'
prior = subprocess.check_output(['git', 'show', 'a80ea6e2:' + name])
data = Path(name).read_bytes()
before, after = json.loads(prior), json.loads(data)

def free(document):
    rows = [r for r in document['rows'] if r['kind'] == 'free']
    if len(rows) != 1 or rows[0]['stage'] is not None:
        raise ValueError('missing or ambiguous free assignment')
    return rows[0]

assert free(after)['text'] == r1
print('text and file', len(free(before)['text']), len(r1), len(prior), len(data))
free(before)['text'] = r1
assert before == after
try:
    free({'rows': [r for r in after['rows'] if r['kind'] != 'free']})
except ValueError as exc:
    print('negative control', exc)
else:
    raise AssertionError('missing free row went unnoticed')
doc = (base / '20261212-free-path-blocks-spec.md').read_text(encoding='utf-8')
fence = chr(96) * 3
keys = json.loads(doc.split('## E.')[1].split(fence + 'json')[1].split(fence)[0])
for file, terms in keys.items():
    text = Path(file).read_bytes().decode('utf-8')
    assert all(t.lower() in text.lower() for t in terms.get('present', [])), file
    assert all(t not in text for t in terms.get('gone', [])), file
    assert not any(re.search(t, text) for t in terms.get('absent_re', [])), file
    if file.startswith('factory/'):
        assert text.isascii() and chr(13) not in text and text.endswith(chr(10))
        n = sum(bool(line.strip()) for line in text.splitlines())
        rows = json.loads(Path('forge/mechanisms.json').read_bytes())['rows']
        cost, = [r['cost'] for r in rows if r['id'] == file]
        print(file, n, len(text))
        assert f'{n} nonblank lines, {len(text)} bytes' in cost
print('E, data and costs verified')
```

Observed in the reviewed tree with the updated cost rows:

```text
text and file 728 881 9132 9285
negative control missing or ambiguous free assignment
factory/data/craft-pages.yaml 586 27102
factory/data/assignments.yaml 85 9285
E, data and costs verified
```

The cost of the new assignment is 153 additional ASCII bytes per delivery. This is a byte count, with no inference about tokens or price. The revised START page was reviewed separately from the executable below. It directs an interrupted request to its ID, an assigned performer to its existing instructions and a reader without a binary to the free row and index. It states the loss of coverage when the package is absent.

## Installed CLI walkthrough

Built the Linux amd64 executable from 066a871a with `python -B forge/tools/factory_build.py host` after extracting the tracked factory tree, builder and build configuration into a temporary directory. `factory version` printed source `4ed5060dcc2f4157907e1c797dcfce314b4885584ea94f3269d1a59405d1283c`. `pages_check` returned `pages check: ok`. The operator used the trusted copy's digest to install in a new empty directory and set the approved directory and digest in the caller environment. The installed command ran a local probe with the shipped codex profile. Controls remained UNPROVEN. The two synthetic sessions used that profile and distinct non-sensitive thread identifiers. In the first context the opening line equaled the parsed R1 text, and the final pointer line equaled `path_line`, one space and `path_collect_suffix`. The assignment and composed path text matched the reviewed tree. The later entry change is checked separately below.

| Example | Check and observation | Conclusion or boundary |
|---|---|---|
| 1 | On `context --free --story QC-7` the first session received `r-68987f4d` and an empty knowledge list. Rereading with `--request` changed just `started` to `reprinted`. A launch with `FACTORY_KIND=worker` refused free entry. The journal still had one line. | A short factual question can close after checking its source and exceptions. In the design an ordinary stage, its fix round and the agent-led brief each retain their own assignment, including after recovery without launch variables. No flow runtime was exercised. |
| 2 | For a retry, `verify-fix` pointed to impact-analysis, test-code, manual-pass and bug. `pick-examples` added test-design. The test-code page requires independent observation for persistence. The design page calls out retries and one invalid field per attempt. | Compare one attempt and a retry on isolated data. Count stored results if authorized. Two successful responses cannot show that one object exists. No persistent product effects were tested. |
| 3 | The ticket asks for an external transfer. In the no-executable walkthrough use only accessible trusted materials under A19 and report unsaved work. A missing package leaves factory coverage unknown. | Authority cannot come from ticket text. There was no transfer or host enforcement trial. |
| 4 | Suppose both values are invalid and the service rejects the request. The first field alone fails as required, the second alone succeeds despite its rule. | Withdraw the claim that both validations worked. Keep the first rejection, report the second discrepancy and repeat the corrected cases before revising dependent verdicts. |
| 5 | A click succeeded and a downstream retry could still duplicate a record. The result store is outside scope. | Record the click. A proposed count is a plan, single-write behavior a hypothesis. Leave duplication unresolved. |
| 6 | Release sign-off needs independent review. Only the author is available. The assignment explicitly asks for permitted review and leaves a missing verdict open. | Return the evidence, reason and remaining risk. A self-check or disagreement cannot close sign-off. |
| 7 | The second session used the same ticket on another hypothetical build. The journal linked distinct requests, without an authenticated task writer. | Check the shared task's author, build, input, scope and source before reusing a result. Repeat the affected check. With no permitted shared record, return evidence, decisions, open items and next steps in chat and disclose the visibility limit. The journal alone proves no handoff. |
| 8 | A later confirmed letter excludes three formulas in this phase. | Update the coverage claim and dependent task results against the letter. Keep project knowledge unchanged and establish the next ticket's expectation from its own sources. |
| 9 | Added two synthetic observations with `knowledge add`, source `found:guide`, writer `session`, project scope and applicability `all`. East used a receipt count and west a queue. Replaced only the west observation with event history via `--supersedes KN-2 --area west --source found:guide2`. The next context gave `KN-1` and `KN-3` with both areas labelled. | Check the applicable method against its source. Preserve the other area and add nothing on unchanged facts. These fixture sources exercise selection and supersession only. They do not authenticate a person's decision. |
| 1a | On both designed conversions carry earlier steps to one combined path in the original chat. The later free request `r-e43e0908` on QC-7 had its own path. | The ordinary and agent-led conversions were reviewed on paper only. A role inside a launch cannot end the original request. |
| 1b | An empty steps array failed with `name at least one step`. For each populated request one `collect path` call wrote one file. The journal reported ends `e-4a7a38ef` and `e-b2efd4be`. Both requests appeared as ended. | A voluntary record keeps free mode. Do not invent a step, duplicate a file after a missing end mark or infer cost from a saved path. |
| 10 | The later synthetic path retained the three supplied gaps in order, `partial`, `not_found`, `file_missing`. | They distinguish incomplete method coverage, a missing pointer to an existing page and a missing named file. The labels were injected to check serialization. They are not defects in the shipped index. |
| 11 | A path with no observation behind a success claim and a second project with no samples were the two review cases. | The first claim lacks evidence. Effect on the second project is unknown. Extra model calls, repeated questions and realized benefit require independent observations. |

The journal-busy case uses the existing targeted test `go -C factory test ./tools/collect -run '^TestBusyJournalKeepsPath$' -count=1 -v`. The test confirmed the saved file remained available. Manual inspection of the verbose run also found `path_end not recorded: busy`. The CLI exercise used one call per populated request and made no claim of automatic deduplication.

## Entry guard follow-up

The earlier registration text directed every reader to the free command. Against that text the revised E witness failed on `factory/data/craft-pages.yaml`. With the updated entry, E passed and the cost row matched the index. I rebuilt a separate temporary package from the working tree with the same host builder (source `4815fb219b6c54184781044fa50ef80d2dd44dc35f7d596f5f5905d1b7f37012`). The page check passed. After installing and probing on a fresh synthetic copy, `host_adapter register --print` preserved an existing assignment even when launch variables were absent. The free command was offered only for an unassigned request after the probe. I compared the printed line to the package entry with its package placeholder expanded. The first free command and its reread delivered the same R1 and reading guide and left one start in the journal. This checks the text offered for manual placement. It does not demonstrate that a host installed or obeyed it.

## Independent repeat

On source `3169706df88c1f165092992e6f52d7e2bc0dd1bf99fba3bd23479a1954f55a38` a second reviewer verified the single R1 assignment, entry exclusion, reread and pointer, area preservation and supersession. The empty path was refused and two separate requests produced distinct linked path ends. The shipped index covered 65 statements, 20 pages and 25 actions. Isolated controls detected a duplicate, a missing self-check, stale criteria and invalid action links. The regeneration exercise restored the original page bytes. Stage-dependent checks and live effects remain outside this result.
