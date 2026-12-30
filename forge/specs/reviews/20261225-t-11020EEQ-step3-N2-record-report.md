# t-11020EEQ, N2 in tools/record: the builder's hand-back (the Lead's digest; the full text stands in the session transcript)

Head 77dea95b on w/t-11020EEQ (cut from e2baf26b), not pushed, tree clean.

- Done: items 1 to 5 of the dispatch (AddTool, writerDoor on write and load, checkItem's two pairs, Stale and revision refuse a factory row, liveSet.admit keyed by stage, group and section). Not done: nothing in scope.
- Two edges the dispatch was silent on, decided by the builder: (a) `AddTool` refuses a draft carrying `from` (a stale or revised target would cascade and withdraw a question); the builder of `mirror` must not pass `from`. (b) the performer's empty marker beside factory rows is refused by `liveSet.admit`; its old advice "stale the existing rows" is impossible there, so the message now says why.
- Refusal text for Stale/Revise of a factory row: "a row the factory wrote stays as written; record a finding instead".
- Warning (estimate, not verified): `AddTool` has no production caller until `mirror` lands; CI's go-dead (`deadcode -test ./cmd/factory`) will name it if N2 lands alone.
- Tests: tool_rows_test.go (`TestEmptyOutcomePerGroup`, `TestToolRows`), three load-tamper rows in `TestRecordValidators`. Red before code: `tool_rows_test.go:17: refused: row 1: RUN-2: revise the empty outcome or stale the existing rows first`. Not covered: that `AddTool` leaves another group's marker live (another stage's marker is covered). No mutations run.
- DoD tail: `ok factory/tools/record 1.539s; ok factory/tools/exit_check 0.443s; ok factory/cmd/factory 0.833s; fmt: 0 findings; size_ratchet exit 0`; `ci.py --local --head HEAD` exit 0.
- Size: 54 nonblank code lines added, 17 removed, against estimate 60; tests 52 lines.
- Internal names: `localAuthor` became `author` with `performer` and `factoryTool`; new `add`, `staleEmpty`, `errFactoryRow`.
- similar: an empty marker keyed without group -- only record/history.go (changed); `exit_check/predicates.go::leavesFilled` already compares stage and group.
