# Second re-review: talk texts, node N1 (t-11674ZSB)

Diff 9ddd9ecc6..c945bacc2 of w/t-11665ZSB. Tried in shared clones, scratch HOME, invented values, no network. The formats of vendors' keys are from my knowledge, not looked up.

verdict: blocker
failure_class: spec (the rule's exception for hex is wider than its reason)
blocking findings: 1 (B1). Not blocking: 1 (B2, words). Both are closed below.

## Findings

**B1 (blocks) Whole keys of common services stay open.** talk_share.py:92 `random_part`, :109 in `places`. 63 formats of keys, 400 invented values each, in a sentence with no name beside them (`so <value>, then`). Open whole:

| format | open | why |
|---|---|---|
| `dop_v1_` + 64 hex (DigitalOcean), `sbp_` + 40 hex (Supabase), `squ_` + 40 (Sonar), `bkua_` + 40 (Buildkite), `sntryu_` + 64 (Sentry) | 400 of 400 | the part after `_` passes for a commit or a digest |
| `pat` + 14 signs + `.` + 64 hex (Airtable) | 400 of 400 | the same after `.` |
| `hf_` + 34 letters (Hugging Face) | 400 of 400, after `HF_TOKEN=` too | no digit: neither the rule nor a named form sees it |
| Azure client secret, 34 signs after `Q~` | 22% | `.` and `~` cut it into short parts |
| `glpat-` + 20 (GitLab) | 10%; 4% when named | short, cut by `-` and `_` |

The first two rows are the rule's own fault, and the rule is mended: hex of 40 or 64 signs is left only when no `_`, letter, digit or `x.` stands before it. The last three it cannot reach: one line of forms. After the patch all of these are hidden in 400 of 400 (of Airtable's the public head stays). Cost: a commit glued to a name by `_` (`merge_<commit>`) is hidden; in the clone's .md files, 47.8 million characters, no place changes.

**B2 (words) The plan's "Not seen" lacks what the rule leaves.** Run, all open with no name beside them: a uuid used as a key, 40 or 64 bare signs of hex (`rand -hex 32`), an `ASIA` id. Words:

- Main rule, in place of "40 or 64 signs of hex (a commit, a digest), and":
> 40 or 64 signs of small hex (a commit, a digest), unless a letter, a digit or `_` stands right before them, or a letter or digit and a `.`; and
- Forms, after "`AIza` with 35;":
> `hf_` with 30; `glpat-` with 20; Azure's client secret (`Q~` with 31);
- Not seen, in place of "a random value of small letters and digits under 24 signs with no name beside it":
> with no name beside it: a random value under 20 signs, or under 24 with only two of the three kinds (small letters, capitals, digits), a uuid, exactly 40 or 64 signs of small hex, and the few longer ones whose parts between signs are all short; a value of letters alone, named or not, unless a form knows it

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index d4144b8f4..08bb79a58 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -64,6 +64,12 @@ def no_cloud(monkeypatch):
     ("so ab-" + MIXED[:9] + "_cdefghi", [], "so ab-" + MIXED[:9] + "_cdefghi"),
     ("so " + "ab1" * 8, [], "so <key>"),
     ("commit " + "ab12" * 10 + " " + "ab12" * 16, [], "commit " + "ab12" * 10 + " " + "ab12" * 16),
+    ("so sbp_" + "ab12" * 10, [], "so <key>"),
+    ("so patAb1." + "ab12" * 16, [], "so patAb1.<key>"),
+    ("ab12" * 10 + ".." + "ab12" * 10, [], "ab12" * 10 + ".." + "ab12" * 10),
+    ("so hf_" + "aBcD" * 9, [], "so <key>"),
+    ("so glpat-" + "aB-1" * 5, [], "so <key>"),
+    ("so abc8Q~" + "aB.1" * 8, [], "so <key>"),
     ("toolu_01" + MIXED + " 0b1c2d3e-0b1c-4d2e-8f3a-0b1c2d3e4f5a", [], "toolu_01" + MIXED + " 0b1c2d3e-0b1c-4d2e-8f3a-0b1c2d3e4f5a"),
     ("BOT_TOKEN=123456789:" + A + "~tail", [], "BOT_TOKEN=<key>"),
     ("API key: " + A, [], "API key: <key>"),
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index 95d4aa2cd..b61de5965 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -31,10 +31,13 @@ SECRET_NAME = re.compile(r"KEY|TOKEN|SECRET|PASSWORD|CREDENTIAL", re.I)
 OWN_PATTERNS = [re.compile(x) for x in (
     r"(?:(?<![A-Za-z0-9])|(?<=\\[nrt])|(?<=\\u[0-9A-Fa-f]{4})|(?<=%[0-9A-Fa-f]{2})|(?<=[0-9]m))sk-[A-Za-z0-9_-]{20,}",  # after a letter: only an escape
     r"AIza[A-Za-z0-9_-]{35,}",
+    r"hf_[A-Za-z0-9]{30,}|glpat-[A-Za-z0-9_-]{20,}|[A-Za-z0-9_.~]{3}[0-9]Q~[A-Za-z0-9_.~-]{31,}",  # letters alone; short; cut by . and ~
     r"[A-Za-z][A-Za-z0-9+.-]{0,30}://[^\s/?#:\"<>]*:[^\s/?#\"<>]+@")]  # scheme://name:password@
-# a run that looks random is hidden whatever stands around it; the hosts' own ids are left, a reader looks conversations up by them
+# a run that looks random is hidden whatever stands around it; the hosts' own ids are left, a reader looks conversations up by
+# them, and a commit or a digest (40 or 64 signs of hex), but not after `_` or `x.`: so a service's key begins (sbp_, dop_v1_)
 RUN = re.compile(r"[A-Za-z0-9_+/-]{20,}")
-HOST_ID = re.compile(r"(?:session|cse|toolu|msg|req|agent|env|trig)_01[A-Za-z0-9]+")
+ID = re.compile(r"(?:session|cse|toolu|msg|req|agent|env|trig)_01[A-Za-z0-9]+"
+                r"|(?<![A-Za-z0-9_])(?<![A-Za-z0-9]\.)(?:[0-9a-f]{40}|[0-9a-f]{64})(?![A-Za-z0-9])")
 VALUE = r"[A-Za-z0-9_./+=~:!@#$%^&?-]"
 LETTER_AND_DIGIT = r"(?=%s{0,100}[0-9])(?=%s{0,100}[A-Za-z])" % (VALUE, VALUE)  # asked before the match: a word is passed over
 NAME = r"(?:KEY|SECRET|TOKEN|PASSWORD|PASSWD|CREDENTIAL|ключ|токен|парол|секрет)[\w-]{0,60}"
@@ -83,13 +86,12 @@ def key_end(text, found):
 
 
 def random_part(part):
-    """Whether a run of letters and digits looks random: all three kinds of sign in 10, or letters and digits in 24, but no
-    commit or digest (40 or 64 signs of hex)."""
+    """Whether a run of letters and digits looks random: all three kinds of sign in 10, or letters and digits in 24."""
     if not re.search("[0-9]", part) or not re.search("[A-Za-z]", part):
         return False
     if len(part) >= 10 and re.search("[a-z]", part) and re.search("[A-Z]", part):
         return True
-    return len(part) >= 24 and not re.fullmatch("[0-9a-f]{40}|[0-9a-f]{64}", part)
+    return len(part) >= 24
 
 
 def places(text, values, rows):
@@ -106,7 +108,8 @@ def places(text, values, rows):
     got += [(m.start(), key_end(text, m)) for m in KEY_HEAD.finditer(text)]
     got += [m.span() for rx in OWN_PATTERNS for m in rx.finditer(text)]
     got += [m.span(1) for rx in NAMED for m in rx.finditer(text)]
-    got += [m.span() for m in RUN.finditer(text) if any(map(random_part, re.split("[^A-Za-z0-9]", HOST_ID.sub("", m[0]))))]
+    bare = ID.sub(lambda m: " " * len(m[0]), text)
+    got += [m.span() for m in RUN.finditer(text) if any(map(random_part, re.split("[^A-Za-z0-9]", bare[m.start():m.end()])))]
     merged = []
     for start, end in sorted(got):
         if merged and start <= merged[-1][1]:
```

## Edges

1. blocker: B1. The other formats: hidden, or open in at most 4% (Stripe with 24 signs 3%, Google's client secret 3.8%), as the plan's percentages say; a tail or head stays at `=`, `.` or `:`.
2. blocker: B1 for commits and digests; B2 for the bare ones. Host ids: fit, I know no secret of the form `<word>_01...` in that list.
3. fit. Kept, run: commits (alone, `a..b`, in a link, after `@`), `sha256:` digests, uuids, session ids, journal and spec file names, task ids, branch names. Lost: digests in capitals, md5, `call_` and `msgbatch_` ids, a path with a part like `UserProfile2Card`. In the clone's .md files the rule hides 176 places; I read all 37 different ones: test names, links, digests in capitals. Tolerable.
4. fit. The patch stands word for word. `memory.convert` writes one header a transcript row, so a message never grows under its header and `carried` cuts no new words. With other headers, or another form, the count decides, as the plan says.
5. fit. 60,000 invented mixes: all settle, in at most 3 passes, the last one changing nothing; no header lost. One line of a million signs without a blank (tabs in 3 shapes): 42 shapes, none over 3 s. The same with the patch.

- fit to the spec (Q1): fit, the code does what the plan says; the plan is what changes. Silent points (Q2): fit. Seams (Q3): fit, only the tool and its test.
- class completeness: axes walked: prefix, separator, kinds of sign, length, named or bare. Pairs that meet on one place: 200,000 invented strings of ids, hex, random parts and signs; the patch hides nothing less than c945bacc2 there.
- tests (Q5): fit, one row a behaviour; the patch adds six rows: five are open at c945bacc2, the sixth (`a..b`) guards what stays.
- duplication and consistency (Q6): none found: the table's 12 token rows read; it has no `hf_`, `glpat-` or Azure row.
- code quality (Q7): fit. Hygiene (Q8): fit, LF. Ratchets (Q9): not seen, no network; CI is the Lead's.
- VARIETY (Q10): fit. Judgment in code (Q11): fit. One road (Q12): fit, the project's own tool.
- docs: `docs: none` stands.

## Trail

Control: test_talk_share.py at c945bacc2 `66 passed in 57.87s`, clean clone. With the patch `72 passed in 51.24s`.
probe 1: host ids no longer left out, ::test_the_mask: FAILED on the `toolu_01` row, by assertion
probe 2: 24 signs made 25, ::test_the_mask: FAILED on the 24-sign row, by assertion
probe 3: `carried` compares the number of headers, ::test_what_the_branch_hides_stays_hidden: two assertions red
All three killed by the runner's test output; its own `outcome:` lines were cut off by my pipe, and I did not spend more runs on them. `git status` printed nothing afterwards.
replacement texts: the patch (re-read and run), the three passages of B2 (re-read); not re-read: none. Inputs traced through the patch: every table row of the test, the 63 formats, 35 ids and names of a reader.
Not checked: a real cloud host, a real repository, the real archive (so the plan's 57 places are not re-counted), Linux.
