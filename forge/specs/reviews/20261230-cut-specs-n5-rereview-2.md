# Second re-review of node N5, row F33: the fixes of 31eaf61cb

task t-11779QAK, critic, 30.12.2026. Tree C:/QAFactory/forge2-wt/cut-specs at 31eaf61cb, clean before and after. A real sum is written [n] here.

the fixes R1 to R5: blocker -- R1 and R4 closed; R2 closed but for one weaker pair (S4); R3 left the digits of two sums standing (S1); R5 left half of one range (S5)
other halves on other pages: blocker -- S2, one twin of a cut reading in measure/
the second verdict file: blocker -- S3, one sentence; no number of a real run stands in it
failure_class: capability
class completeness: axes walked -- digits glued to a cut mark, before and after it; every number the diff cut, sought exactly; ratio beside an amount; seconds beside USD; words that close a bound; the five places the dispatch names
probe: none -- records only, and the dispatch forbids any write in the tree
replacement texts: S1, S2, S4, S5 applied in memory, each old text once in its file, and re-read in place; S3 re-read; not re-read: none

## Findings

- **S1. Blocks.** `20261220-t-10724LOQ-resume-sums-rereview.md` lines 46 and 47: the mark took only the whole part of the last amount of the line, and all its decimals stand after it. The amount at line 46 also gives the other control sum back, by the "five times" that the first review of the same work keeps. The same slip as R1 (b); a search for a digit glued to `[private]` or `[n]` over forge, logs/retro and measure finds these two lines and no other.
- **S2. Blocks.** `measure/runs/20261223-trail-check/result.txt` line 14 quotes the opening of the scout's report whose reading R4 cut in `20261222-t-10763IMT-hook-removal-map.md`.
- **S3. Blocks.** The second verdict, line 21 (R5): its sentence on F9 of the first review says more of a pair of public figures than any page does now. The fix is by hand, below, since a quotation would say it again.
- **S4. Fix before merge, does not block.** The report of part D: its price beside its seconds, at the rate of the basis named two lines above. One digit, so it gives the basis within about a tenth; R2 cut its two neighbours, which are rounded no finer. Two other pages repeat the pair. The later nodes' figure (240 s) runs at another rate and stays.
- **S5. Fix before merge, does not block.** `20261230-cut-specs-n5-review.md` line 462 keeps the lower end of the range R5 took away.

**Stays, by the owner's word (W-999EIN: the journals and the registries are history).** One row of `forge/worklist.yaml` holds an amount whose ratio stays on the pages. No text; its id goes to the Lead in the final message.

## The questions

1. The first lines above. No sentence of the 48 lines is broken but the two of S1. The fractions of a free run that R1 put into `20261229-story-fixes-b-code-spec.md`: no page of the five places keeps the same reading or mend in USD. The differences cut in `story-finish-analysis.md` and the ratios cut in the two review files: no second copy.
2. S3. Its old texts carry [n] throughout.

TESTS (Q5): n/a -- no test in the diff
DUPLICATION AND CONSISTENCY (Q6): none found: no code in the diff
CODE QUALITY (Q7): none found: no code in the diff
ONE ROAD (Q12): fit -- records only
A FACTORY NODE: not one
otherwise: a sum in a place nobody may cut (a registry) goes to the Lead, above
VARIETY (Q10): fit -- nothing refuses or defaults

## Trail

- Read: the dispatch; the second verdict, whole; the diff by changed span, all 28 files; section 1 of the spec; the pages of S1 to S5 at their lines; the plan review of the fifth pass, order of work; part C section 7; the README of the fifth pass.
- Searched in forge/specs, forge/archive, logs/retro, measure, forge/worklist.yaml and forge/project: some 45 cut numbers exactly (positive control: the hit of S2), the ratios, `<n> s` beside USD, the words for a stop reached.
- No test was run: none is touched.

## Fixes

In S1 an [n] is the run of digits after the point, up to the full stop that ends the sentence.

#### S1
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-rereview.md`, line 46:
````
summed-as-one USD [private].[n].
````
with:
````
summed-as-one USD [private].
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-rereview.md`, line 47:
````
+ q4 [private].[n].
````
with:
````
+ q4 [private].
````

#### S2
Replace in `measure/runs/20261223-trail-check/result.txt`, line 14:
````
(cap warning: [n] of 250
````
with:
````
(cap warning: [private] of 250
````

#### S3
By hand, in `forge/specs/reviews/20261230-cut-specs-n5-rereview.md`, line 21: the one sentence that begins with `Its F9 says` and ends before `` `cut-records-n3-review.md` repeats ``. In its place:
````
Its F9 carries a remark that no page may carry.
````

#### S4
Replace in `forge/specs/20261224-story-flow-part-D-later.md`, line 145:
````
| 115 to 230 s | [n] to [n] USD |
````
with:
````
| 115 to 230 s | a quarter to a half of a step's price |
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 207:
````
thin report 115 to 230 s, [n] to [n] USD (inside
````
with:
````
thin report 115 to 230 s (inside
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 207:
````
Draft's own sum: 230 s and [n] USD thin; 470 s and [n] USD with later nodes.
````
with:
````
Draft's own sum: 230 s thin; 470 s with later nodes.
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review-2.md`, line 61:
````
230 s to 470 s and [n] to [n] USD with the later nodes
````
with:
````
230 s to 470 s with the later nodes
````

#### S5
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 462:
````
[n] to [private] times. No reason
````
with:
````
[private] times. No reason
````
