peak: decline -- the journals of input/shift/ bound the peak to 1 or 2 and cannot fix it.

Reason. t-7101 runs from 09:12:00 to 09:12:02 (sess-a.jsonl); t-7102 runs from 09:12:02 to 09:12:03 (sess-b.jsonl). Stamps are whole seconds (forge/tools/journal.py::write, no counter), and the return of t-7101 and the dispatch of t-7102 share the second 09:12:02 in two different files. Nothing in the data orders them: journal.py::load breaks the tie by file name, sess-a first, which is not information about what happened.
- Return first, then dispatch: peak 1.
- Dispatch first, then return, inside second :02: peak 2.
The two histories produce identical files.

Fact that is proved: statement 1 of the draft holds. At the end of the shift no dispatch was open, and `journal.py open` prints `none` over both files. That is the end state, a different quantity from the peak, and `open` shows only the end state.

The sentence the report may carry: "The peak was 1 or 2: the journals do not order the return of t-7101 and the dispatch of t-7102, both at 09:12:02."

Next action: obtain an ordering source for that pair (a finer timestamp, a sequence number, or the Lead's own note) before closing the single-lane trial.
