# Report: the board true by itself, draft 1 (t-11486ZSB, designer)

Spec: `forge/specs/20261229-board-true-by-itself-spec.md`. Drafted whole; nothing was run (no shell).

**The choice.** The state is computed when it is read, by one function shared by the page, the phone queue, the start text and
`worklist.py`. Nothing is written at the launch. A computed `done` is stored as a by-product of the next write of the list.

**How a launch finds its card.** `dispatch.py new` ties the task to a card (`--work L-n`) and refuses without it, printing ready flags. The
hook stays as it is: the task id is enough. A `node: N4` cannot be resolved afterwards: three phases of L-705ZSB and another session used it.

**How a card closes.** The accept of a builder must say `--card done` or `--left "<what is left>"`, and records the accepted commit; the
card is done when that commit is in main. The text of `--left` is what the owner reads as progress.

**Found on the way.** L-705ZSB is `in_work` since 28.12 23:57 and the page still shows it under "idea": `column_of` lets the stage `idea` win.
Two live cards stand so. This can be mended before the rest (fork F3).

**What goes.** `unclosed_cards`, G1 of the gate of 27.12, the `names it:` print. G2 stays, as a fork.

**Not reached.** A card made needless by other work that no record, commit or launch names (the two exam cards).

Size: four nodes, about 250 code lines added, 45 removed, 194 of tests (estimates). Seven forks, each with a recommendation; F3 and F4 change
what the owner sees. Four measurements for the Lead (section 9).

similar: `words.py` has the same unprotected `os.replace` as `worklist.save`; N1 mends both. `memory.py` and `budget.py` already retry.
friction: the readers list is mostly files of forge/archive, which nothing depends on; the role page says the designer writes
one file at `handoff:`, the dispatch named two (spec and report), and I followed the dispatch.
