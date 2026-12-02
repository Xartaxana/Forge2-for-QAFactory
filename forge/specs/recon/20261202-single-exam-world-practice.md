# World practice for one shared exam set (scout t-9194, 02.12.2026; plan forge/specs/20261202-single-exam-one-set-plan.md)

The scout's final message, verbatim, then the Lead's second pass.

## The scout's hand-back

t-9194 scout hand-back. Nothing written; no account, login or install; only generic queries.

Reading note: every page came through the fetch tool, which returns an extract against my prompt, not raw page text. `full` = the whole article body was fetched; `by summary` = only an abstract, a catalogue card (short description + chapters, no transcript) or a search snippet. No talk transcript was read: catalogue cards carry none, and the video transcripts were not opened.

Sources
S1 https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents (full)
S2 https://www.anthropic.com/research/statistical-approach-to-model-evals (full)
S3 https://arxiv.org/abs/2211.09110 HELM (by summary)
S4 https://crfm.stanford.edu/2023/12/19/helm-lite.html (full)
S5 https://arxiv.org/abs/2406.12045 tau-bench (by summary)
S6 https://arxiv.org/abs/2509.11106 Fluid Benchmarking (by summary)
S7 https://arxiv.org/abs/2609.28090 clean-control benchmark (by summary)
S8 https://arxiv.org/abs/2603.11078 CR-Bench (by summary)
S9 https://arxiv.org/abs/2308.11696 Efficient Benchmarking (by summary, search snippet only)
Catalogue cards, all by summary, prefix https://giftsofprometheus.com/talks/
G1 don-t-ship-skills-without-evals
G2 your-agent-evolved-your-evals-didn-t
G3 agents-reported-thousands-of-bugs-how-many-were-real-ian-butler-and-nick-gregory
G4 the-art-science-of-benchmarking-agents
G5 your-llm-judge-is-a-confident-liar-building-better-verifiers

Q1. Shared pool vs per-system sets
1. S3: all models are run on the same scenarios under the same conditions so results are directly comparable; before that a typical model covered under a fifth of the core scenarios and some models shared none.
2. S2: when systems answer the same items, a paired-difference comparison removes item-difficulty variance; report the mean difference, its standard error, interval and the correlation. This is the direct argument for one pool in a with/without comparison.
3. S4: a plain average over unlike metrics is called semantically dubious; mean win rate is used instead and depends on which systems are in the comparison. S9 advises keeping scores of distinct phenomena disaggregated.
Nothing found that recommends a separate test set per system.

Q2. Repeated runs
1. S1: pass@k (at least one of k) rises with k and hides erratic behaviour; pass^k (all k) falls with k and fits consistency-critical agents; 75% per trial gives about 42% for three in a row. S5 reports pass^8 under 25% for a strong model in one domain.
2. S2: sample several answers per item, average per item and use those averages as item scores; this shrinks the standard error. No fixed run count given.
3. G1: 3-6 runs per case. G2: evaluate the distribution, not a single run. G2's card words pass^k as a share of k runs, which differs from S1/S5 (card or extract wording, not checked).
Majority vote: nothing relevant found.

Q3. Saturated items
1. S1: capability tasks should start at a low pass rate, regression tasks sit near 100%; high-pass capability tasks "graduate" into a regression suite run continuously, so they are kept as controls, not deleted. The criterion is the role (a drop signals breakage); no numeric threshold. Saturation makes real gains look small.
2. S6: an item's value depends on the system's ability level; items are selected dynamically per system with an item response model, not removed once for all.
3. G1: if the model passes without the skill, the skill is dropped but the eval is kept and the skill returns at the first regression. G4: a solved benchmark no longer shows weak spots; no pruning procedure described.

Q4. False positives
1. S7: each flawed item has a matched clean control; the false-flag rate on clean controls is reported beside recall. Recall alone ranked three of four models the same, the clean-control rate separated them by 79 points; one prompt flagged 20.8% of clean controls, a clean-aware one 0% with recall unchanged.
2. S1: test both where a behaviour should and should not occur, otherwise optimisation becomes one-sided. S8: agents tuned to find every issue show a low signal-to-noise ratio; a trade-off between issues resolved and spurious findings is named, no weighting formula in the abstract.
3. G3: on 100 real fixed bugs a basic agent loop gave about 97% false reports; the true share of reports ranged from 3-10% to 45% by tool, shown next to the count found; no clean controls mentioned. G5: a judge's own false-positive verdict rate (1% and 8%) and agreement with humans (kappa about 0.58) are reported.
No source gave one formula weighing false alarms against catches; the practice read is to report both side by side.

Trail
Catalogue queries (giftsofprometheus.com/?q=...): evals (594 results), false positives (15), benchmark saturation (7), pass^k (3).
Web queries: "pass^k metric reliability agent benchmark repeated trials tau-bench pass@k what it hides"; "benchmark saturation ceiling items pruning item response theory LLM evaluation easy items uninformative"; "code review benchmark LLM false positives clean code negative controls precision recall seeded bugs"; "benchmark aggregate score macro average per-task sub-scores same test set all models comparability HELM standardization same scenarios".
Pages opened: catalogue home; G1-G5; S1-S8; and with nothing relevant: catalogue cards building-an-agentic-eval-pipeline-battle-tested-lessons, five-hard-earned-lessons-about-evals, are-llm-performance-benchmarks-reliable; arxiv.org/abs/2505.15055; arxiv.org/abs/2509.01494.

snag: the 2,000-character final-message cap does not hold a four-question answer with URLs and a trail -> this hand-back is over the cap -> state a larger cap in a scout dispatch whose whole answer is the final message.

## The Lead's second pass (02.12.2026)

- S1 opened in the browser pane and read at the two spots the plan leans on. Both hold: the page says pass^k is the probability that all k trials succeed, with the example of a 75% per-trial rate giving about 42% over three trials; and that capability evals with high pass rates can become a regression suite that is run continuously.
- The plan leans on S1 (read by the Lead), on S2 and S4 (read in full by the scout, not re-read by the Lead) and on S7 only as `by summary`.
- Not checked: one trail line against the worker's transcript. The transcript file of the launch was empty (0 bytes) when read; a control search for the task id in it gave 0 too, so the empty search proves nothing.
