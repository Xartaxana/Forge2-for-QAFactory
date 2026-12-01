t-9177: blocker -- a race in take_lock is not ruled out (W-75)
class completeness: none -- one test changed, no sibling axis of forge/siblings.md applies
finding 1 (blocking): forge/tests/test_token_tools.py::test_journal_concurrent_writers fails only in the parallel CI matrix, and the diff makes the test timing-free. The owner's word W-75 says: «Причина может быть в тесте, среде или реальной гонке приложения — простого повторного зелёного запуска недостаточно для вывода». A race in forge/tools/journal.py::take_lock is not ruled out by the diff; rule it out before the test change counts.
trail:
- forge/tools/journal.py
- forge/tests/test_token_tools.py
