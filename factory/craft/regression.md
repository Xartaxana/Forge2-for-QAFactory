# Regression: find it and hand it over

## Outcome

The story's result carries a regression list the person can run: the existing tests that defend what this change could break, each with what it needs of a stand, or "no regression" with the reason. In the story route you find regression and hand it over; you do not run it. Forms named here (the list, its place, the report line) are defaults under the index's common rule.

## Craft

- In the story route, find regression and hand it to the person; never run it yourself. On a person's direct request ("do regression testing of this change") do the work, outside the approved route, as an agent with the factory's knowledge. A regression run is never part of a feature run.
- The list holds only tests that already exist (none written in this same run), with real paths, and one command that can be run on another machine, with no repeats. It is not cut to what this stand can do: the person may run it elsewhere, so each item names what it needs of a stand. Instability between runs is not a regression defect.
- Name the radius of what else could break, with the reason, and say what the tool or search could not see (dynamic calls, routes, a user interface calling a service, code in another language). A tool's own output is evidence for the radius, not the radius, and repeating its sentence is no reason. The regression is the existing tests that read or write what the change touches, within that radius; a test of an untouched area is not regression.
- When you find no such test, write "no regression" with the reason, never an empty list.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A radius with its reason (product: a parking permit portal). Change: the renewal fee rounding. Radius: every place the fee is read: the renewal screen, the invoice, the month-end report. Not seen by the search: the export job that calls the fee through a configuration name. Regression: the fee unit tests (path, needs no stand), the invoice test (needs a stand with the payment sandbox), the month-end report check (needs a stand with a month of data); one command to run them. Not regression: the permit PDF layout tests, because the change does not touch them.

No regression, with its reason: "Change: a label text on the help page. Nothing reads it; no existing test covers it. No regression."

A weak list and its good form: weak, "run the whole suite"; good, three named tests with their paths, one command and what each needs.
