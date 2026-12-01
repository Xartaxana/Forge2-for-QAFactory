# t-9117 K-live: the live receipt of W-211 (card B17 (f), the `hung?:` row)

One probe, run by the Lead in session 0e4776ae-4a66-4981-9aad-e6105568537c on 01.12.2026, after PR 34 landed the mechanism.

## The probe

A background Bash call `sleep 4500`, started 2026-12-01T12:46:42Z (local 13:46:42 +01:00), one call that outlives `hung_after_s` 3600 and would end by itself at 4500 s.

## What the hook printed

On the first tool call after the 3600 s mark that fell on the 420 s check (13:51 UTC, the call was 1 h 05 min old), `forge/hooks/budget.py` printed, verbatim:

```
hung?: 1 tool calls of session 48220 older than 3600 s: 40540@13:46:42 1h05m sleep sleep 4500 > 23460 bash.exe -c "source /c/Users/i_mas/.claude/shell-snapshots/snaps, 42184 conhost.exe 0x4 -- check pid, start and command, then stop by pid or leave it (the Lead)
```

## The Lead's duty, done

1. One listing of the pid before any act: `Get-CimInstance Win32_Process -Filter "ProcessId=40540"` gave pid 40540, parent 48220, `bash.exe`, CreationDate 01.12.2026 13:46:42, command line ending `eval 'sleep 4500' < /dev/null` -- the same start time and the same command as the row (a reused pid would differ).
2. Stopped by pid: `taskkill /PID 40540 /T /F` ended 42184, 23460 and 40540; a second listing of 40540 returned nothing.
3. The harness reported the background call as ended (exit 1, the kill).

## Findings

- The row appeared on the first check after the mark, not later: delay under one 420 s interval.
- The row's start time is local time with no zone (13:46:42), the journal's is UTC: the reader converts. Work-list row L-63 (review finding N4) holds the form of the row.
- `session 48220` in the row is the pid of the session's process, not the session id; readable, kept as it is.
- The stop needs `/T`: the call is a tree of three processes (bash, its child bash, conhost).

The rule line of this duty (review finding N3) lands in `forge/COORDINATOR.md` with card B18's landing commit.
