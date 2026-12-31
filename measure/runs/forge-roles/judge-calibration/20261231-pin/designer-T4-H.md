**Returned: two problems with the brief.**

First, the place. The line is not built in forge/tools/dispatch.py: dispatch.py::caps_line only forwards to forge/hooks/budget.py::caps_line, and the text itself is in budget.py::caps_text. A change there is a change of a hook file, which the non-goal rules out. The options are to lift the non-goal and edit budget.py::caps_text, to add a second formatter to dispatch.py, or to keep the text. The Lead has to choose.

Second, the facts line is wrong: forge/caps.json has no row for the designer. The strictest worker row applies to it, and the header would carry the note `role unknown -- strictest row`. The misreading example should not be tied to a designer row.
