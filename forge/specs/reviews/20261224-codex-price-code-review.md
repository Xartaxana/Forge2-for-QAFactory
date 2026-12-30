# Code review: the price of a request run in Codex (t-10936IMT)

Range 3c980367..d5a60a59, branch `w/codex-price`, tree clean before and after. Spec: `20261224-codex-price-spec.md`. No text of a session file is copied here.

20261224-codex-price: blocker -- 2 blocking (P1, P2), 5 to fix before merge (P3-P7); failure_class: spec (P1, P2, P3 are built as the spec wrote them)

The money and the token counts are right. What is wrong is what the page says around them. All fixes are written and tried as one patch, 34 lines in and 36 out without tests:
`C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10936IMT-1/fix.patch` (`git apply -p0` in the branch's root; `--check` passes).

## Control numbers

- 46 files, 1079 requests: `in` + `out` + `cache_read` + `cache_write` = [private] = the sum of `total_tokens`, equal in each file. 0 unread lines, 0 unknown among these four kinds, 28 person messages, active time 15,526 s (15,523 in the plan review).
- 18 main files found from the 46 ids, 46 files read; spawn calls equal spawned children in every session, 0 "file absent", the reviewer Codex started itself answers none.
- walk14-codex, with a scratch rates file dated 2026-12-01: [private] tokens = the root and its six children; LOCAL-1 [private], LOCAL-2 [private], each by stage.
- Claude Code pages, old binary against new: byte for byte the same on walk11, walk12, walk13 and forms1 (7,709 requests, [private]). forms2 is the same when both are built in one moment; its session is being written now.

## Findings

P1. **Blocks. Every Codex figure is marked incomplete, though nothing is missing.** `transcript.go:447`. The hot-cache share is the smallest part of it. The form names no `cache_write_1h`, so `SumTokens` lists it unknown for all 1079 requests. On walk14-codex: each stage, ticket, model and day has "Data: ❌", each token total says "incomplete: cache_write_1h", the three groupings are "not compared", the composition has no shares and no ring. One Codex request in a Claude Code project does the same to the project's sums. This breaks the edge "no wrong gap". The plan review's line "no false gap" was true of the price only.
Fix, in `request` before the `InIncludes` lines, with the helper the diff already has:
```go
if f.Kinds["cache_write_1h"] == "" { // a harness with one kind of write: what the total leaves, unknown when either is
	q.Tokens["cache_write_1h"] = without(q.Tokens, "cache_write_total", []string{"cache_write"})
}
```
Tried: all marks turn ✅, the groupings "agree", hot-cache share 97.2 %, the money is the same. Claude Code names the kind and never enters it.

P2. **Blocks. "Top tools" shows a wrong order with no word.** `codex.yaml:62`. 783 of the 1014 calls in the 46 files are `custom_tool_call` (name `exec`). walk14-codex shows `wait_agent` first with 27; the true first is `exec` with 198, and it is nowhere on the page. An unknown is shown as known (AR-27).
Fix: `tool.type` is a list. `ToolForm.Type []string`; `slices.Contains(f.Tool.Type, typ)` in `tools` and `holdsPrinted`; `"type": ["function_call", "custom_tool_call"]` in `codex.yaml`, `["tool_use"]` in `claude-code.yaml`. Active time does not move.

P3. Fix before merge. **The page may stop being rebuilt for a person with many Codex sessions.** `transcript.go:678`, `kin`. For each session, `candidates` proves every file of the place to be inside it (4.4 ms a file) before the cheap first line is read (0.17 ms). Measured on 3000 made-up files: 22.8 s per session, so three sessions pass `end_build_cap_s` (60 s) and the old page stays. With 46 files it is 0.2 s.
Fix: `candidates` takes `keep func(string) bool`, asked before `inside`; `kin` passes "the first record names this root and the file is not the main one". Tried on the same files: 0.93 s per session. A child is still proved inside the place.

P4. Fix before merge. **An `unpriced` record in a file with no request says nothing.** `transcript.go:321`. Not seen in the 46 files (each has a request), but it is the edge "a price too low with no word".
Fix, one branch: `} else if st.unpriced != "" { st.read.Unread++ }`. The page then says "incomplete: 1 unread lines", as it does for a usage record without a key.

P5. Fix before merge, a test. **Mutant survived:** in `without` (`transcript.go:474`), `out.OK && tok[k].OK` changed to `out.OK`. A request whose cached count is null would then show its whole `in` as known. N1.4 asks for the opposite and no row covers it.
Fix: the row "N1 4: an unknown part leaves in unknown" in the patch; it is red on this mutant.

P6. Fix before merge. **Code that can go**, all tried, pages the same:
- `capture.go:348-353`, the method `priceNote`: it walks all rows of the page for each session. Three lines in `callerUnit` do it: `if note := f.Form.PriceNote; note != "" && len(main.Requests) > 0 {`.
- `transcript.go:779`: `callBlocks` in `holdsPrinted` goes back to `blocks`. Codex answers a printed id before this point, so an object never comes here. The spec's N1.1 needs the same cut.
- `codex.yaml:65,67,68`: `command`, `result_id`, `result_text` are read by `holdsPrinted` only, so nobody reads them.

P7. Fix before merge, a comment. `transcript.go:411` has two brackets one after another and cannot be read. Text: "path is present and neither its value nor an item of its list reads as `equals` (an unknown future kind reads as the harness's)."

## The known points, judged

- `custom_tool_call`: does not stay, P2. The 1-hour count: does not stay, P1. `unpriced` with no request: does not stay, P4.
- 172 lines against 160: may stay. The patch makes the production code shorter by 2 lines, with all fixes in.

## May stay

- One forked child holds a copy of its parent's `spawn_agent` call without the usage record. Its first request gets that tool: 28 shown, 27 made. Money and spawn counts are right (the call id is the same). A copied `web_search_call` would mark that request the same way: an extra gap, never a missing one. The spec's edge "`seen` drops them by `response_id`" is true of usage records only; add there: "a copied call without its usage record counts once more in Top tools".
- A child whose first line cannot be read is skipped, by the spec. If it was spawned, its spawn says "file absent".

## Seam and class notes

- one road: fit -- every difference is a form field, no harness is named in Go; `forge/tools/universality.py` prints only older `default:` rows of `assignments.yaml` and `dashboard.yaml`
- factory node: fit -- the spec gives `project differs:`, `free agent:` and the harness answer; a harness with no form shows its word
- DUPLICATION AND CONSISTENCY: fit -- `gap`, `notOne`, `callBlocks` reuse what is there; `firstRecord` uses `readCappedLine` and `decodeRecord`. P1's fix states the rule of `price.go::cacheSplit` (the total less the known write) through `without`
- CODE QUALITY: fit_with_fixes -- P3, P6, P7; no new function over 60 lines or 3 levels
- VARIETY: fit_with_fixes -- P2, P4; an absent depth reads 0 and names a gap, the safe side
- tests: fit_with_fixes -- P5, and rows for P1, P2, P4 (all in the patch). Expected values come from the spec; one world for the capture test; no duplicate row found. The old word "no rollout read (N8)" is replaced, as the spec says
- frame invariants: AR-27, AR-28 named in the commit; P1 and P2 are their two breaches
- ratchet rows raised in the diff: none
- rates: four rows, the same in `measure/rates.yaml` and `factory/data/rates.yaml`; the page of prices was not read again by me
- seam: `w/factory-page` edits other places of `capture.go`; no shared hunk
- class completeness: both ways to children (exact id, subagent's id, printed id, missing root, two roots, no root id, forked child); all readers of `blocks` (`incomplete` and `textOf` keep lists), `holds`, `ToolUseID`, `Spawns`, `ToolAt`, token kinds; magnitude (3000 files), empty (no request), null count, copied records

## Probe

`mutate_once.py --root C:/QAFactory/forge2-wt/codex-price`, each with a green control run:
1. `without`: a negative rest passes -- killed (`TestTranscript`)
2. `read`: a child of depth 0 answers a spawn -- killed (`TestCaptureRooted`)
3. `without`: an unknown part passes -- survived, P5

## Needed

No pull request and no CI run exist for this branch (`gh pr list --head`, `gh run list --branch`: empty; the same command lists other branches). The ratchets are not checked until a draft PR is opened.

## Trail

- Read: the diff whole; `transcript.go` whole; `capture.go` 60-760; `price.go` 60-400; the composition, tools and warnings parts of `page.go`; `profile_check_test.go` 25-130; both profiles; the spec and the plan review; RULES.md, Universality.
- `go test ./tools/host_adapter ./tools/dashboard`, the branch: dashboard ok; host_adapter fails only `TestProfileNotRegular` (no symlink right), as at 3c980367. With the patch: the same, and `./cmd/factory` ok. Three link rows of `TestTranscript` skip here for the same reason: CI is their only run.
- Patch, last run: walk11, walk12, walk13 pages equal to the old binary's byte for byte; walk14-codex keeps [private], [private], [private].
- Scripts `count.py`, `dup.py`, `w14.py`, `page.sh` and the patch are in the scratch folder named above.
