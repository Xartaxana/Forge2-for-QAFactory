"""card: L-467LOQ (task R1 of the free-request spike, W-604LOQ, W-605LOQ)
Create the tickets of task R1 in the tracker repository from tickets.txt, in file order, so that the issue numbers
are 1..n in an empty repository. Refuses a repository that already has issues: the texts mention each other by number.
    python3 -B create.py <owner/repo> [--dry-run]
"""
import json
import os
import subprocess
import sys


def parse(path):
    issues, cur = [], None
    for line in open(path, encoding="utf-8").read().splitlines():
        if line.startswith("=== issue | "):
            _, state, title = [x.strip() for x in line[4:].split("|", 2)]
            cur = {"title": title, "state": state, "body": [], "comments": []}
            issues.append(cur)
            target = cur["body"]
        elif line == "--- comment":
            target = []
            cur["comments"].append(target)
        else:
            target.append(line)
    for x in issues:
        x["body"] = "\n".join(x["body"]).strip()
        x["comments"] = ["\n".join(c).strip() for c in x["comments"]]
    return issues


def gh(*args):
    out = subprocess.run(["gh", "api", *args], capture_output=True, text=True)
    if out.returncode:
        sys.exit("gh api %s failed: %s" % (args[0], out.stderr.strip()[:300]))
    return json.loads(out.stdout) if out.stdout.strip() else None


def main():
    repo, dry = sys.argv[1], "--dry-run" in sys.argv
    issues = parse(os.path.join(os.path.dirname(os.path.abspath(__file__)), "tickets.txt"))
    if dry:
        for n, x in enumerate(issues, 1):
            print("#%d %s | %s | body %d bytes | %d comments" % (n, x["state"], x["title"], len(x["body"].encode()), len(x["comments"])))
        return
    if gh("repos/%s/issues?state=all&per_page=1" % repo):
        sys.exit("the repository already has issues: the numbers would not match the texts")
    for n, x in enumerate(issues, 1):
        made = gh("repos/%s/issues" % repo, "-f", "title=" + x["title"], "-f", "body=" + x["body"])
        if made["number"] != n:
            sys.exit("issue %r got number %d, expected %d" % (x["title"], made["number"], n))
        for c in x["comments"]:
            gh("repos/%s/issues/%d/comments" % (repo, n), "-f", "body=" + c)
        if x["state"] == "closed":
            gh("-X", "PATCH", "repos/%s/issues/%d" % (repo, n), "-f", "state=closed")
        print("#%d %s | %s | %d comments" % (n, x["state"], x["title"], len(x["comments"])))


if __name__ == "__main__":
    main()
