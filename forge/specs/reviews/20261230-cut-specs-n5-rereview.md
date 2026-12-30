# Re-review of node N5, row F33: the fixes of 3d07388c2

task t-11778QAK, critic, 30.12.2026. Tree C:/QAFactory/forge2-wt/cut-specs at 8d8adddb2, clean before and after. A real sum is written [n] here.

the fixes F1 to F12: blocker -- F1, F3, F4, F8 to F12 closed; F2 one line left (R3); F5 left a piece of a sum in a sentence (R1); F6 and F7 still give a sum back (R1, R2)
real sums left in the three folders: blocker -- R3, R4
the review files of today: blocker -- R5, two of them give sums back
the fixture of measure/tests/test_score.py: fit -- by hand 12 + 4000 + 200 + 32000 = 36212 per million = 0.036212
product-docs-skill-r2-critic.md, line 10 (the Lead's own): fit
failure_class: recon (two of the leaks came from the first review's own texts, R1 and R5)
class completeness: axes walked -- a ratio beside its difference in USD on another page; seconds beside USD at one rate; two ratios with two sums; decimals with no unit; counts inside a list or a path-like form; K, thousands, "N of 250,000"; words. Neighbour outside the three folders: forge/project/calibration-history.md (R4).
probe: none -- the dispatch forbids any write in the only tree; control run below
replacement texts: all 51 of R1 to R5 applied in memory and re-read in place; not re-read: none

## Findings

- **R1. Blocks. The fix of F6 opened the free run's price, and the fix of F5 broke a sentence.** (a) The plan review of the fifth pass now gives point 3 in free runs, with one reading and with a second return. `20261229-story-fixes-b-code-spec.md` line 26 quotes the same two figures in USD. One division gives the free run's price, by both stories alike, to under one per cent, and it opens every ratio of passes 3 to 6. (b) `20261227-story-road-part-C.md` line 471 ends with the cents of the cut sum after a full stop: the [n] of the first review matched only the whole part.
- **R2. Blocks. The price of a step of release 1.2.0 comes back (F7).** The fix round and the case returns keep seconds beside USD; both were reckoned at the step's own rate, so rate times 460 s is the step, exactly as it was cut, and five steps are the run. The first review let them stay as "nothing closer than a quarter": wrong for these two. The figures with one digit at 150 s and less do stay. The same with the one exact price ratio left in the digest, and with the differences in `story-finish-analysis.md`, which give the `tests` stage back from the table over them.
- **R3. Blocks. Real sums the first review missed.** The two `resume-sums` reviews hold tokens and prices of three real launches; the README they cite (`measure/runs/20261220-resume-usage`) has them cut. `page-wave-review.md` line 39 holds one figure of F2's request. Two reviews print token totals of real transcripts; `story-rework-spec-2.md` holds a measured difference of two stage prices.
- **R4. Blocks. Context readings (class of F4)** on 14 lines of 12 pages, three of them retros; two are twins of lines cut in this very commit (`forge-fixes-briefs.md`, `forge/CLOUD.md`).
- **R5. Blocks. The review files of today.** `cut-specs-n5-review.md` keeps in its old texts the ranges of ratios that the fixes took away; with the USD ranges that stay on the pages they give the free run within some per cent. Its F9 carries a remark that no page may carry. `cut-records-n3-review.md` repeats the ratio table its own F2 cut; times the budget of part C it gives the leading agent's two measured prices. The other files of today, in the branch and untracked in the main checkout: none found (1204 cut numbers of three digits or more sought exactly in 89 files of today; what hit was line numbers, ids and counts, and the ratio rows of R5).

**For the Architect, no text, does not block.** The pair "story-2 ended at the stop" and its ratio stays in `measure/runs/20261228-story-thin-5/README.md` and `architect-queue.md`: a bound from below, already put to him by the review of N3. "A small slack" in two reviews of part C is a bound of the same kind.

## The questions

1. By finding: the first lines above. Tables keep their unit; the ratios of W2 agree with their old USD rows; no other sentence lost its sense.
2. Search of my own form: decimals of two places and more with no unit, by context; every amount with USD or a dollar; K, thousands, grouped and long integers. Left as made up or set by somebody: fixtures, list prices, shop prices, stops, budgets and estimates before a run (`live-check-spec.md` section 6, the memory measure's offer, the exam plans), the dashboard's test worlds, `spend-n1-build-report.md` line 28 (scratch transcripts). No figure of the free run or of the bar was found standing as such; R1 (a) was the way to it. Not read to the end: the archive's integers of five digits with no word on tokens beside them.
3. R5.
4. Each case tests what it did: the total and the parts are equal, thinking stays below output, the cache total equals its 1-hour part, the edit to 0.06 still disagrees, the text replacement for `1E400` still hits. The run id and time in it name no sum.

TESTS (Q5): fit -- same rows, numbers only; the expected price comes from the hand arithmetic, not from the code
DUPLICATION AND CONSISTENCY (Q6): none found: no code in the diff but the fixture; `0.036212` stands in that file alone
CODE QUALITY (Q7): none found: no function touched
HYGIENE (Q8): fit -- no edited file of this review holds a CR where checked (the seams page, two reviews)
SEAMS (Q3): fit -- each change is one line in place
ONE ROAD (Q12): fit -- records only
A FACTORY NODE: not one
otherwise: a number that is neither a sum nor made up (a bound) goes to the Architect, above
VARIETY (Q10): fit -- nothing refuses or defaults

## Trail

- Read: the dispatch; the first review; the whole diff of 3d07388c2 by changed span; the pages of R1 to R5 at their lines; part C section 7; the walk-price and resume-usage READMEs.
- `python -B -m pytest measure/tests/test_score.py -k "real_shape or unknown_battery or calendar or limits" -q -p no:cacheprovider`: `65 passed, 241 deselected in 4.11s`; HOME and USERPROFILE at an empty folder; `git status --porcelain` empty after it.
- After the texts below, in memory: each old text stood exactly once in its file, and 22 strings of the sums of R1 to R5 no longer occur in the 27 files.

## Fixes

All block. An [n] is the sum that stands there.

#### R1
Replace in `forge/specs/20261229-story-fixes-b-code-spec.md`, line 26:
````
one reading, about [n] USD, and one more mend with it about [n] to [n] USD (the plan review's
````
with:
````
one reading, about a quarter of a free run, and one more mend with it about 1.4 to 1.8 free runs (the plan review's
````
Replace in `forge/specs/20261227-story-road-part-C.md`, line 471:
````
times as much.[n]. The testing
````
with:
````
times as much. The testing
````

#### R2
Replace in `forge/specs/20261224-story-flow-seams.md`, line 194:
````
a fix round 250 s and [n] USD, case returns about 500 s and [n] USD, the
````
with:
````
a fix round 250 s, case returns about 500 s, the
````
Replace in `forge/specs/20261224-story-flow-part-S2-later.md`, line 191:
````
a fix round 250 s and [n] USD, free
````
with:
````
a fix round 250 s, free
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 199:
````
case returns +500 s, +[n] USD. Later
````
with:
````
case returns +500 s. Later
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 201:
````
about 250 s, [n] USD each.
````
with:
````
about 250 s each.
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 209:
````
time and [n] times its price, over
````
with:
````
time and over seven times its price, over
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review.md`, line 84:
````
a fix round (250 s, [n]), the
````
with:
````
a fix round (250 s), the
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review.md`, line 84:
````
case returns (500 s, [n]), the
````
with:
````
case returns (500 s), the
````
Replace in `forge/specs/reviews/20261226-story-finish-analysis.md`, line 31:
````
story 2 falls by about [n] USD from the first half; each story by [n] to [n] USD from the second; about
````
with:
````
story 2 falls most, by the first half; each story a little by the second; about
````

#### R3
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-review.md`, line 23:
````
priced as one request is USD [n], the four requests priced one by one sum to USD [n] (scratch
````
with:
````
priced as one request is USD [private], the four requests priced one by one sum to USD [private] (scratch
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-review.md`, line 23:
````
prints `money from USD [n] to USD [n]`; the flat rates give `USD [n] to USD [n]`. M4
````
with:
````
prints two sums ten times those of the flat rates. M4
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-review.md`, line 23:
````
prints `from USD [n] to USD [n]`. That
````
with:
````
prints `from USD [private] to USD [private]`. That
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-review.md`, line 49:
````
launches [n], [n] and [n] against
````
with:
````
launches [private], [private] and [private] against
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-review.md`, line 58:
````
out from [n] to [n]; money from USD [n] to USD [n]`; tier `M3 => ... money from USD [n] to USD [n]`, `M4 => ... money from USD [n] to USD [n]`. TestCriticHaikuTier: `sum priced as one request: USD [n]; per-request sum: [n]`.
````
with:
````
out from [private] to [private]; money from USD [private] to USD [private]`; tier `M3 => ... money from USD [private] to USD [private]`, `M4 => ... money from USD [private] to USD [private]`. TestCriticHaikuTier: `sum priced as one request: USD [private]; per-request sum: [private]`.
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-rereview.md`, line 7:
````
control value USD [n] reproduces
````
with:
````
control value USD [private] reproduces
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-rereview.md`, line 45:
````
out from [n] to [n]; money unmeasured: prompt tier of a summed session`. The launches' prompts sum to [n] > 100000.
````
with:
````
out from [private] to [private]; money unmeasured: prompt tier of a summed session`. The launches' prompts sum to [private] > 100000.
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-rereview.md`, line 46:
````
(sum [n], under the tier): `money from USD [n] to USD [n]`. The transcript side equals the per-request control USD [n], not the wrong summed-as-one USD [n].
````
with:
````
(sum [private], under the tier): `money from USD [private] to USD [private]`. The transcript side equals the per-request control USD [private], not the wrong summed-as-one USD [private].
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-rereview.md`, line 47:
````
(prompt [n]): `from USD [n] to USD [n]`, equal to q3 [n] + q4 [n].
````
with:
````
(prompt [private]): `from USD [private] to USD [private]`, equal to q3 [private] + q4 [private].
````
Replace in `forge/specs/reviews/20261220-t-10724LOQ-resume-sums-rereview.md`, line 48:
````
`from USD [n] to USD [n]`
````
with:
````
`from USD [private] to USD [private]`
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-review.md`, line 39:
````
the demo has [n] cache_read
````
with:
````
the demo has [private] cache_read
````
Replace in `forge/specs/reviews/20261225-arm-usage-reader-note-review.md`, line 106:
````
today (132, [[n], [n], [n], [n], [n]])`
````
with:
````
today (132, [private])`
````
Replace in `forge/specs/reviews/20261228-session-accounting-spec-review.md`, line 111:
````
both transcripts, [n] and [n]: no
````
with:
````
both transcripts, [private] and [private]: no
````
Replace in `forge/specs/20261228-story-rework-spec-2.md`, line 145:
````
went with [n] less, measured, one pair
````
with:
````
went with a slightly lower price, measured, one pair
````

#### R4
Replace in `forge/specs/20261225-forge-fixes-traps-draft.md`, line 60:
````
(phase 1: [n], [n], [n])
````
with:
````
(phase 1: [private], [private], [private])
````
Replace in `forge/specs/20261225-forge-fixes-traps-draft.md`, line 108:
````
crossed the mark too** ([n], then [n]), and
````
with:
````
crossed the mark too**, twice, and
````
Replace in `forge/specs/20261228-forge-standalone-n2-ratchets-spec.md`, line 481:
````
([n] of 250,000)
````
with:
````
([private] of 250,000)
````
Replace in `forge/specs/20261228-forge-standalone-n3-refs-mutation-spec.md`, line 440:
````
([n] of 250,000)
````
with:
````
([private] of 250,000)
````
Replace in `forge/specs/20261230-retro-sweep-decisions.md`, line 16:
````
median [n], nine in ten under [n], the largest [n]; 23
````
with:
````
median [private], nine in ten under [private], the largest [private]; 23
````
Replace in `forge/specs/20261230-talk-texts-share-spec.md`, line 142:
````
starts at [n] tokens and grows by about [n] a page; the four together cost under [n] dollar at list prices.
````
with:
````
starts at [private] tokens and grows by about [private] a page; the four together cost [private] at list prices.
````
Replace in `forge/specs/recon/20261215-t-10331PGG-piece4-map.md`, line 1:
````
([n] of 250,000)
````
with:
````
([private] of 250,000)
````
Replace in `forge/specs/recon/20261215-t-10331PGG-piece4-map.md`, line 126:
````
([n] against 250,000)
````
with:
````
([private] against 250,000)
````
Replace in `forge/specs/recon/20261222-t-10763IMT-hook-removal-map.md`, line 5:
````
(cap warning: [n] of 250000)
````
with:
````
(cap warning: [private] of 250000)
````
Replace in `forge/specs/recon/20261230-retro-sweep-b.md`, line 71:
````
its plan critic [n], by
````
with:
````
its plan critic [private], by
````
Replace in `logs/retro/01ef0c08-816c-5e12-a7d4-810e960d1963.md`, line 41:
````
(нога B2 на [n], шаг 3 на [n])
````
with:
````
(нога B2 на [private], шаг 3 на [private])
````
Replace in `logs/retro/1bb43bad-8068-5ca6-9582-e225f6067625.md`, line 34:
````
перед сжатием ([n]); дизайнер [n] на
````
with:
````
перед сжатием ([private]); дизайнер [private] на
````
Replace in `logs/retro/ca8be048-1d66-4b40-a41b-7b9225d1dd93.md`, line 35:
````
([n] из 250K), второй читатель фазы 1 ловушек ([n], затем продолжен до [n] под новой задачей), судья ловушек ([n]).
````
with:
````
([private] из 250K), второй читатель фазы 1 ловушек ([private], затем продолжен до [private] под новой задачей), судья ловушек ([private]).
````
Replace in `forge/project/calibration-history.md`, line 56:
````
median peak [n] against
````
with:
````
median peak [private] against
````

#### R5
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 24:
````
totals beside "[n] times its price" stayed
````
with:
````
totals beside a range of ratios to its price stayed
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 26:
````
this bounds the free run's price [n].
````
with:
````
this bounds the free run's price from below.
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 462:
````
[n] times. No reason
````
with:
````
[private] times. No reason
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 470:
````
about **[n] times** the
````
with:
````
about **[private] times** the
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 552:
````
time, [n] times its price.
````
with:
````
time, [private] times its price.
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 560:
````
in time and [n] times in price.
````
with:
````
in time and [private] times in price.
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 568:
````
[n]/[n] = [n], [n]/[n] = [n])
````
with:
````
[n]/[n] = [private], [n]/[n] = [private])
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 636:
````
time and [n] times its price, over
````
with:
````
time and over seven times its price, over
````
Replace in `forge/specs/reviews/20261230-cut-specs-n5-review.md`, line 648:
````
and [n] in price: write
````
with:
````
and [private] in price: write
````
Replace in `forge/specs/reviews/20261230-cut-records-n3-review.md`, line 30:
````
free run's price, [n]. It
````
with:
````
free run's price. It
````
Replace in `forge/specs/reviews/20261230-cut-records-n3-review.md`, line 101:
````
| leading agent | [n] times |
````
with:
````
| leading agent | [private] times |
````
Replace in `forge/specs/reviews/20261230-cut-records-n3-review.md`, line 102:
````
| together | [n] times; with a fresh worker for the return [n] times |
````
with:
````
| together | [private] times; with a fresh worker for the return [private] times |
````
Replace in `forge/specs/reviews/20261230-cut-records-n3-review.md`, line 259:
````
([n] of 250 thousand)
````
with:
````
([private] of 250 thousand)
````
