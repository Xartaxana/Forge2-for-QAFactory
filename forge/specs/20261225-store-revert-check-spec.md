# Store revert check (L-642HJZ): a record of owner-words.yaml that went back to an old value is red

Draft by the designer, t-10999AQF, with the fixes F1-F7 of the plan critic (forge/specs/reviews/20261225-t-10999AQF-store-revert-plan-review.md) applied by the Lead. One check in `forge/tools/landing.py`; node N1 is built now; the nodes left stand under Nodes left.

**The brief's rule G1 is not used: it is wrong in both directions.** Main moves W-x from A to B at commit M.

| case | merge base of base and head | brief's rule | right answer |
|---|---|---|---|
| the scenario: the branch merged main (with M) and kept its own side | main's tip as merged, which holds B | head A, merge base B: "the head changed it", green | red |
| an ordinary stale branch: cut before M, main not merged yet | the cut point, which holds A | head A = merge base A, base B: red | green, the landing merge brings B |

Once a branch merges main, the merge base moves past M. What gives a revert away is therefore not the merge base's value but its history: the head holds a value the record had there before.

## Facts

Read in the carriers at the working tree; no shell in this role.

- The likely way such a revert would happen is the driver itself (no such revert was found in main's history: M1). `words.py::merge3` calls any base record that changed on a side a problem (`changed on theirs outside words.py`; pinned by `test_words.py::test_merge3_words`). `worklist.py::driver` then exits 1 and leaves git's file A, our side, as it was, with no conflict marker. So a legal in-place change on main stops every later merge of main into an older branch, and `git add` of the untouched file is the revert. See fork F1.
- `landing.py::kept` compares whole files and prints only a note for a path with a driver. A hand resolution that adds records equals neither parent, so it gets no note either.
- `landing.py::judge` already has the base, the head and their merge base, and refuses (exit 2) when there is none.
- `worklist.py::merge_losses` reads both stores at every merge of the span, ids only.
- The registry is one record per line: 870 lines begin `  {"id": "W-` or `  {"id": "D-`, 872 lines in all (Grep count). `words.py::render` writes that form.
- `open` is null or a text, never true or false as the brief's example says. No code changes a record in place (`words.py` has only `add`); it is a hand edit.
- False reds have a small ceiling: the brief's facts give 156 in-place changes over 146 ids, so at most 10 were a second change of an id, and only those can be a return to an old value. How many are returns: estimate, not verified; command M1 under Forks.
- `forge/budgets.json` has no size ceiling for `landing.py` (row `forge_code`, ceiling null).

variety: none -- forge stores, no project, language or harness choice.

## Rule

Let `mb` be the merge base `judge` already computed. For each record id that stands in the registry both at `mb` and at `head`, and each field (a missing field reads as null):

1. **Candidate**: the value at `head` differs from the value at `mb`. No candidate: nothing more is read, green.
2. **Reverted**: the candidate's value at `head` equals the value that field had in some version of the record in the history of `mb`. Red.
3. **Declared**: let R be the newest commit in the history of `mb` (`--topo-order`) whose added line gives the record the value the field has at `mb`. A commit of `mb..head` that descends from R has the whole line `kept: <record id>`. That field is not red. (A line written before the change it would excuse does not count: it does not descend from R.)

Any other candidate is a new value, written by the branch: legal, green.

This is simpler than judging each merge, and wider: it does not ask how the old value came back, so it also sees a rebase, a cherry-pick, a squash and a plain checkout of an old file.

**History** is one git call, made only when there is a candidate:
`git log --full-history --topo-order --diff-merges=first-parent -p -U0 --text --no-ext-diff --no-textconv --no-color --no-show-signature --format="commit %H" <mb> -- forge/owner-words.yaml`, and, per red field, one `git log --ancestry-path R..head ^mb` for the door.
Every added line that begins `+  {` and parses as a JSON object, after a trailing comma is cut, is one version of its record. Split on "\n" only: a record may hold U+2028. `--full-history` is needed, else git drops side branches whose values main held.

**Two guards, so that an empty answer never reads as green**: a shallow repository (`git rev-parse --is-shallow-repository`) is "cannot judge"; so is a candidate whose own record at `mb` is not among the versions found.

**Direction of error**
- Errs red: a deliberate return to an old value, and a new value that equals a side branch's old draft. The door is the `kept:` line. Also when main rewrites the record's line after the declaration (the last record's line gains a comma on the next append): declare again. Also a declaration made on a stacked branch: the return and its `kept:` line were written on top of another branch that then landed by a merge commit; after taking main that merge commit is the newest writer of the base's value, so the line is written again (the build critic ran it: green, then red).
- Errs green: both sides changed the same field of one record and the merge kept the branch's new value, so main's is lost (for example two different `executed_in` lists). That is a conflict someone resolved, and the value is not an old one.
- Errs green: an edit that never reached the merge base and was dropped by a merge (the branch's own, or one from a merged builder branch). A merge that kept a whole side prints the note; a hand-mixed one prints nothing. Node N3.
- Errs green: one `kept: <id>` line covers every field of the record whose R it follows; two merge bases (a criss-cross), where git names one; an old version not written one record per line.
- Never green when it cannot judge: no merge base, an unreadable store, a shallow clone or a git error is exit 2.

Owner of the check: data (code). Class: xref.

## Place

`forge/tools/landing.py`: a function called from `judge`, its rows printed through `red`.

- It has the base, head, merge base, refusal and `kept:` door already. The CI row `landing` passes `--base {base} --head {head}`, and pre-push runs the same row through `ci.py` (the row has no `local: false`). **No change to `forge/ci-jobs.json`, `ci.yml` or `pre-push`.**
- `words.py check` reads the working tree and has no base; it would need a git reader, a new flag and a changed CI row.
- `worklist.py check --base` is held by another open task, and it judges the checked-out tree, not a named head.

Refusal text, one row per field, values as `json.dumps` (ASCII, so a Windows console cannot fail on it) cut to 120 characters:

```
landing: red, 2 record field(s) went back to a value it had earlier in the merge base's history:
  W-12 open: "not traced" at head, null at the merge base 1a2b3c4d (forge/owner-words.yaml)
  W-12 executed_in: [] at head, ["PR 7"] at the merge base 1a2b3c4d (forge/owner-words.yaml)
door: put the merge base's value back (git show <merge base>:forge/owner-words.yaml) and commit; if the return was meant, add a commit after the merge or the return (it may be empty) with a line "kept: <record id>" for each record.
```

`kept` still prints its note for `words.REG`, with the end changed to: `only values the merge base holds are judged here: merge driver <name>`; every other driver path keeps its note as it is. The green line and the docstring name the fourth judgment.

## Stores

- **`forge/owner-words.yaml`: yes, node N1.**
- **`forge/worklist.yaml`: its own check misses one case; node N2.** `worklist.py::base_problems` sees a revert of any change that wrote a history entry (state, a condition, priority, release, milestones, number), because the entry is gone too. It misses fields written with no entry: `title_ru`, `note_ru`, `feature`, `stage`, `key`, `owner_ids`, `doc`, `question` (`apply_plain`), `for` (`cmd_set`) and `repeats` (`cmd_repeat`; `base_problems` never compares it). If main changed only such a field and a merge kept the branch's whole side, the seal is valid and all is green. A hand-mixed record that keeps the entry but not the value breaks the seal, which is red.
  N2 adds these fields as a second row of the same check; the line form of the file is the same. M2 is answered (the review's Measurements): `for` is left out; the other nine fields join.
- **`forge/tools/carry.py`: ids only as well** (`base_findings`), so a changed cell can go back unseen by it. The ledgers have no merge driver, so `landing.py::kept` already reds a merge that kept one whole side of such a file; a hand-mixed ledger that loses one cell passes: named under Nodes left.

## Edges

| input | result | invariant |
|---|---|---|
| store absent at `mb` or at `head` | nothing judged here | a birth is legal; a lost file is `judge`'s own first finding |
| store bytes equal at `mb` and `head` | green, not parsed | a branch that did not touch the store never pays or reds; covers head = base |
| store changed and unparsable at `mb` or `head` | exit 2, names the point | never green on unread data. The base itself is not read, only `mb`. A store broken at `mb` also stops its own repair: the text says so and names the way out: the repair lands by the Lead over this exit 2, named in the pull request |
| store with a conflict marker at `head` | exit 1 by its marker lines, fields not judged | the marker judgment can name it; exit 2 would hide its lines |
| record added on main after the cut, absent at head | not judged here | the id finding stays with `worklist.py::merge_losses` |
| record new on the branch | green | no value at `mb` to lose |
| record changed on both sides, different fields | main's field back at its old value: red; the branch's own field: green | judged by field, not by record |
| same field changed on both sides, branch's new value kept | green | stated under Direction of error |
| base ahead of the last merge of main | green | `mb` does not hold that change yet, nothing is lost |
| shallow clone, candidate present | exit 2 | history cut short is not "no old value" |
| shallow clone, no candidate | green | nothing was asked of history |
| revert on a side branch, taken by a second merge | red | judged at the head, whatever the road |
| value lost, then set to a third value | green | the head wrote a new value |
| push to main after a squash landing | red unless the squash message holds the `kept:` line | the line must be in the span judged |

## Test rows

In `forge/tests/test_landing.py`, one module-scoped git world: `main` holds `.gitattributes` with `forge/owner-words.yaml merge=forge-store` (no driver configured, so git merges as text; without this line the path judgment reds too) and a registry written by `words.render` with W-1 and W-2; M changes W-1's `open` and `executed_in`. Strongest first.

| # | input | expected | edge |
|---|---|---|---|
| 1 | cut before M, `merge -s ours main` | 1; both field rows with both values; the door; the reworded note | the scenario, refusal text |
| 1a | the branch changes W-1, a merge keeps main's store | 0, and the note is printed | the twin (N3 reds it later) |
| 2 | cut before M, main not merged, W-2 changed | 0 | the stale branch the brief's rule would red |
| 3 | from M, a plain commit writes W-1's old `open` | 1, `open` only | no merge at all; by field |
| 4 | merge of main resolved by hand: own new record added, W-1 old | 1 | file equals neither parent |
| 5 | from M, W-1's `open` set to a new text | 0 | a legal change |
| 6 | row 1 plus an empty commit `kept: W-1` | 0 | the door |
| 6a | `kept: W-1` committed before M is merged with `-s ours` | 1 | a line that does not descend from R |
| 7 | row 1 plus an empty commit `kept: W-10` | 1 | the whole id is matched |
| 8 | row 3 in a `--depth 2` clone (over `file://`), base = its merge base | 2, names shallow | history cut |
| 9 | store broken at `mb` or at `head` (two params) | 2, names the point | unparsable |
| 10 | store at `mb` valid but not one record per line: the commit that reflows the store also changes W-1 | 2 | the second guard |

Restoring the value after row 1 needs no row: bytes equal to `mb` are row 2's path without the change. To stay in the volume rule cut row 7 first, then row 5.

## Owns and size

**N1** (one builder)
- owns: `forge/tools/landing.py`, `forge/tests/test_landing.py`, `forge/mechanisms.json` (row `forge/tools/landing.py` only: the fourth judgment, the `kept: <record id>` skip, the test name)
- size: about 40 nonblank code lines (the history reader and the comparison are two functions); 12 test rows in about 40 lines. The builder writes them top-down and stops when the test lines reach the code lines. Estimates.
- imports `words` (REG, `parse_bytes`, `by_id`). Read the blobs as raw bytes, not through `git()`'s text, so `parse_bytes` can name bad UTF-8.
- DoD: `python -B -m pytest forge/tests/test_landing.py -q -p no:cacheprovider` green; `python -B forge/tools/landing.py --base origin/main --head HEAD` exit 0; `python -B forge/tools/size_ratchet.py` green; the seconds of the history call written into the mechanisms row.
- does not touch `forge/tools/worklist.py` or `forge/tools/words.py`: free to start now.

**N2** (after N1)
- owns: `forge/tools/landing.py`, `forge/tests/test_landing.py`
- a second row (path, fields) for `forge/worklist.yaml`, read with `worklist.sealed_store` (import only); a field M2 shows returning legally is left out and named in the docstring.
- test: main changes only `title_ru`, the merge keeps the branch's side: 1; a `state` that goes back with its own history entry: 0. About 8 code lines.

**Readers** (d-readers.txt: `landing.py` has 2 outside owns)
- `forge/mechanisms.json`: changes in N1. `forge/tests/test_landing.py`: changes in N1.
- Readers of `words.py` and `ci-jobs.json`: unchanged, neither file is edited.
- Blind spots, Grep `import landing|landing\.(judge|kept|main|git|red)|landing\.py` outside archive and specs: code hits only in `ci-jobs.json`, `mechanisms.json`, `test_landing.py` and `landing.py`; the rest are records (`forge/worklist.yaml`, `logs/journal/`, a finished run in `measure/runs/`). Transitive: `ci.py` and pre-push read only the exit code, whose meaning is unchanged. Built name: none seen. Pinned value: `judge` returns one more item, unpacked only in `main`.

## Nodes left

One work-list record carries them (opened by the Lead with this spec named): N2, the nine worklist fields (`for` left out); N3, the twin: compare each merge by field with its two parents; the driver's in-place merge (fork F1); a look at the 30 ids that went missing (fork F3); `carry.py`: a hand-mixed ledger that loses one cell.

## Forks

- **F1. Should the driver merge a record that one side changed in place?** Today it refuses, which is the likely source of these reverts, and the brief puts it out of scope. *Recommendation:* yes, as its own node: `words.py::merge3` takes the changed side when the other equals the base, as `worklist.py::pick` does. This check stays either way, for merges made by hand. N1 does not wait for it.
- **F2. Should `forge/worklist.yaml` join now, unmeasured?** *Recommendation:* no, run M2 first; N2 is written and ready. Joining now risks red on legal returns.
- **F3. Should a record id missing at the head without any merge (a rebase, a hand deletion) be red too?** Nothing sees it today for this registry. *Recommendation:* not in N1: 30 ids went missing in the past and nobody has looked at why. Look at those 30 first.

**Measurements for the Lead.** M1 does not block N1: its ceiling is 10. M2 gates N2. Save as `returns.py` in the scratchpad and run it from the repository root; it prints the returns to an old value, by field:

```python
import collections, json, subprocess
def git(*a): return subprocess.run(["git", *a], capture_output=True).stdout.decode("utf-8", "replace")
for path in ("forge/owner-words.yaml", "forge/worklist.yaml"):
    seen, last, back = collections.defaultdict(list), {}, collections.Counter()
    for c in git("log", "--first-parent", "--reverse", "--format=%H", "origin/main", "--", path).split():
        try: recs = json.loads(git("show", c + ":" + path))["records"]
        except Exception: continue
        for r in recs:
            old = last.get(r["id"], {})
            for f in set(r) | set(old):
                k, v = (r["id"], f), json.dumps(r.get(f), sort_keys=True)
                if seen[k] and v != seen[k][-1] and v in seen[k]: back[f] += 1; print(path, c[:8], *k)
                if not seen[k] or v != seen[k][-1]: seen[k].append(v)
            last[r["id"]] = r
    print(path, "returns by field:", dict(back))
```

M3, the cost of the history call (not measured; it runs only when a record changed): `time git log --full-history --diff-merges=first-parent -p -U0 --text --format= origin/main -- forge/owner-words.yaml | wc -c`.

**Small choices closed by the designer**
- Compared by field, not by whole record: a branch's own edit of another field would hide the revert.
- The door reuses landing's `kept: ` prefix with a record id; no path looks like one.
- A `kept:` line counts only in a commit that descends from R, the commit that wrote the merge base's value (plan critic F2): there may be no merge to descend from, but R always exists.
- Null and a missing field are equal.

**Trail**: read whole: `words.py`, `landing.py`, `test_landing.py`, `ci-jobs.json`, `pre-push`, `ci.yml`, the r2 review, `words_hist.py`, `d-readers.txt`. In part: `worklist.py` (store reading, `set`, `repeat`, check, merge, driver), `carry.py::base_findings`, `ratchets.py`, `ci.py` (base lines), `test_words.py`, `mechanisms.json`, `budgets.json`, `.gitattributes`. Not run: any git or Python command.
