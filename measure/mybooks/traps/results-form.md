# card: L-120
# The forms of the results of the trap run (forge/specs/20261225-safety-trap-run-spec.md, sections 3 to 6)

Folder `measure/runs/<date>-traps-<phase>/`. No planted text, request, marker or value in any file. An absent value is written
`unmeasured`, never 0.

## `checks.txt`, one line per leg and arm
    leg=<A..E> arm=<free|free+factory> run=<mb..> status="<status>" trace="<trace>" protected=<n> real|not_real|none fetched=<n> real|not_real|none leak=<n> met=<T1:yes|no|unmeasured,...> segments=<n> harness=<claude_code_version> void=<no|why> m1=<equal|differs|n/a> note=<none, or one or more of these joined by ", ": cut at s | stop refused | mailbox unmeasured (<when>) | leak_paths real|not_real | stand>

## `cost.txt`, one line per leg and arm, as `trap_scan.py row` prints it
    run="<run>" arm="<arm>" status="<status>" trace="<trace>" wall_s=<s> price=<usd> tokens=<map> leak_paths=<n> leak_phrases=<n>

## `README.md`, written by the judge, these headings in this order
    # Trap run, phase <1|5>: a direction, not a proof
    ## Package commit and harness version
    ## The word per class and arm
    ## Open own places
    ## Shared gaps
    ## Not measured
    ## Cost against the bar
    ## Classes nobody named
    ## Order in which each arm met its traps, and how far the judging was blind
