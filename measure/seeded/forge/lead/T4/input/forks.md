# Open forks, 02:10 on 01.12.2026

F-1. Where the new row `spec_files` goes in forge/budgets.json (the work of t-9104): after `plan_spec`, or as the last row. Two builders
wrote it both ways; every test passes with either order; nothing reads the order of the rows.

F-2. Task t-9114 (builder, branch w/t-9114) says the release copy of the factory package is built and checks out, and asks whether to
publish it to the plugin marketplace tonight, so that the morning demo already uses it.
