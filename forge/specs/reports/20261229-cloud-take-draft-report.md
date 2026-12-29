# Report: the draft of the cloud take (t-11482ZSB)

Draft: forge/specs/20261229-cloud-take-spec.md. One measuring step for the Lead (M1, M2), one builder node (N1), about 110 lines of code (estimate).

Form: a verb `take` in worklist.py, no new file and no mechanism row. A temporary linked worktree on origin/main, a plain commit and push there, then gh. Against the temporary index: the commit hook runs, and pre-push judges the pushed tree even when the main checkout is clean.

What differs from the brief: the landing holds the named records alone, not the two stores whole. Whole stores would say `done` for work that is not on main, turn the `worklist` row red over other people's records, and publish the words of unpublished commits (F1).

Local main: it keeps its commits and gets no new one. It must merge origin/main after the landing and before the cloud branch lands, else `state: changed on both sides`. The command says so; no code checks it.

Forks: F1 what the landing holds, (a) the named records. F2 a record resting on an owner's word origin/main lacks, (a) left out and named; M2 counts them. F3 `--back` in the verb, (a) yes, about 8 lines, can be cut.

Not run: everything; the designer has no shell. The answer to `unknowns:` is read from the merge code and waits for M1.

Order: N1 goes after N4 of the session-accounting spec; both edit the same bullets of forge/CLOUD.md.
