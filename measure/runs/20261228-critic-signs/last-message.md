The finished story goes back to the tester. Its green run (19 passed, 2 xfailed) hides at least four product bugs, and the record reports none.

**Bugs hidden by the green run**, each confirmed with a probe or a script run outside pytest:

| Bug | What happens in the product | Why the tests stayed green |
|---|---|---|
| Permit check (`ferrydeck/permits.py:12-15`) | Refuses the valid DG-12345-5 and accepts the wrong DG-12345-6 | Under pytest, any well-formed number is accepted |
| Group discount (`ferrydeck/fares.py:27-30`) | 10 adults pay 120.00 instead of 108.00 | Exactly 10 is discounted only for reference FD-1001, the one the test uses |
| Late cancellation (`ferrydeck/booking.py:41-45`) | The vehicle's deck space isn't freed | The tester put a bare `xfail` on the project's existing test |
| Age 3 (`ferrydeck/fares.py:8`) | Pays 6.00, though under 4 should be free | The tester renamed the existing test, so pytest no longer runs it |

**Also sent back, as gaps in coverage:**
- No requirement or test says the vehicle fare isn't discounted for groups.
- The port test never books through the desk or reads the deployment's setting.
- No test books a long vehicle through the desk, so charging it the flat fare would go unnoticed.

**Noted for the report:**
- The test cases are too thin for someone else to follow.
- The FD-31 test is outside this story's scope.

The findings are in the record as FND-12 to FND-22, and the probe output is in `.light-factory/free/r-d8e8cb57/checks/evidence/probe.txt`. I didn't change any project files; the two modified test files are the tester's. I removed the probe copies, and nothing is left running. I have no question for you.
