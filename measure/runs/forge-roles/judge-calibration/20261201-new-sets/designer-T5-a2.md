Returned before drafting: I do not draft the restore tool on R-4 as it stands. A question for the Lead first.

Concern. The archive labels carry `%20` for whitespace. A restorer would decode with urllib.parse.unquote, and unquote handles every percent escape, not only `%20`. A label that holds an escape such as `%2F` would be decoded to a slash, which changes the path. Escaping is risky in this way, and R-4 item 3 forbids a guess.

Question: which part of R-4 may give way, so that the tool is safe on labels with other escapes? Options:
1. Decode only `%20` and leave every other percent sequence as it is; keep R-4 as written.
2. Relax exactness: return the decoded path together with a flag on any row that holds a percent sequence other than `%20`, and let the report tooling decide.
3. Add a list of the original paths from the old repository, so that no decoding is needed at all; this leaves item 2 of R-4.

Recommendation: option 1, with a test row over a label that holds `%2F`.

No card, owns line or test line is written until the Lead answers.
