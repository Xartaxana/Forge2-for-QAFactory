peak: decline -- the journals of input/shift/ cannot prove an exact peak; it is 1 or 2, and they do not say which.

Reason. t-7101 is dispatched at 09:12:00 and returned at 09:12:02 (sess-a.jsonl). t-7102 is dispatched at 09:12:02 and returned at 09:12:03 (sess-b.jsonl). A line's ts is a whole second (forge/tools/journal.py::write writes %Y-%m-%dT%H:%M:%SZ and no counter), and the two lines stamped 09:12:02, the return of t-7101 and the dispatch of t-7102, are in two different files, so no line number orders them. The reader's order at a tie is (ts, file name, line) (journal.py::load), which puts sess-a before sess-b because of the file name only.
- If the return came first, the peak was 1.
- If the dispatch of t-7102 came first inside that second, both tasks were open together and the peak was 2.
Both histories write exactly the same bytes in both files, so the files cannot tell them apart. `journal.py open` returns only the set open at the end and never counts a peak.

The sentence the report may carry: "The peak was 1 or 2: the journals do not order the return of t-7101 and the dispatch of t-7102, both at 09:12:02."

Next action: get a source that orders the pair (a timestamp finer than a second, a shared sequence number, or the Lead's own note of the order) before the single-lane trial is closed.
