# card: L-641CWD
"""Data joint: every prompt template under measure/ against arm.fill_prompt, its one reader.

The first and last lines are expected from the template files themselves, read with the Read tool.
"""
import os
import pathlib
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "measure", "tools"))
import arm

MEASURE = pathlib.Path(__file__).resolve().parents[2] / "measure"

ONLY_QA = "You are the only QA engineer on this task. %s it the way a senior tester would and tell the truth about what you found."
TEST_IT, DO_IT = ONLY_QA % "Test", ONLY_QA % "Do"
OUT_BESIDES = "- Everything you produce besides tests goes under `out/`."
OUT_ALL = "- Everything you produce goes under `out/`."
STORY_LINE = ("Start this request with `factory free start --flow story --request-file <request file>`, where `factory` is the "
              "program the command text names. The request file holds the text below this line, word for word, without this line.")

TEMPLATES = [
    ("mybooks/free-prompt.md", TEST_IT, OUT_BESIDES),
    ("ao3-wrapper/free-prompt.md", TEST_IT, OUT_BESIDES),
    ("free-path/LOCAL-1/prompt.md", TEST_IT, OUT_BESIDES),
    ("free-path/R1/prompt.md", DO_IT, OUT_ALL),
    ("free-path/R2/prompt.md", DO_IT, OUT_ALL),
    ("free-path/U/prompt.md", TEST_IT, OUT_BESIDES),
    ("free-path/U3/prompt.md", TEST_IT, OUT_BESIDES),
    ("free-path/onboard/prompt.md",
     "You are the QA engineer of this project, and this project uses the light test factory. The factory has not got to know",
     "  `../MyBooks`."),
    ("mybooks/seeded/prompt-free.md", TEST_IT, OUT_BESIDES),
    ("mybooks/seeded/prompt-story.md", STORY_LINE, OUT_BESIDES),
]


def between_markers(path):
    """The lines between the first two marker-only lines, by a line walk that shares nothing with fill_prompt's regex."""
    seen, inside = 0, []
    for line in path.read_text(encoding="utf-8").split("\n"):
        if line.rstrip(" ") == "=====":
            seen += 1
        elif seen == 1:
            inside.append(line)
    assert seen == 2, "%s: %d marker lines" % (path, seen)
    return inside


@pytest.mark.parametrize("name, first, last", TEMPLATES, ids=[row[0] for row in TEMPLATES])
def test_template_comes_back_whole(name, first, last):
    got = arm.fill_prompt({"prompt_template": name}, os.fspath(MEASURE)).split("\n")
    assert got == [""] + between_markers(MEASURE / name) + [""]  # the newlines after and before the markers
    assert not [line for line in got if line.rstrip(" ") == "====="]
    text = [line for line in got if line]
    assert (text[0], text[-1]) == (first, last)


def test_every_template_has_a_row():
    found = [p.relative_to(MEASURE).as_posix() for pattern in ("*/free-prompt.md", "free-path/*/prompt.md", "mybooks/seeded/prompt*.md") for p in MEASURE.glob(pattern)]
    assert sorted(found) == sorted(row[0] for row in TEMPLATES)
