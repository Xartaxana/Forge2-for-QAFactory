# card: A27
# The repeated thin pass, operator script (run from the repository root): rows of a story record by section.
import glob
import json
import sys

for run in sys.argv[1:]:
    found = glob.glob("C:/QAFactory/mybooks-runs/%s/free+factory/test-automation-framework/.light-factory/free/*/record.yaml" % run)
    for path in found:
        doc = json.load(open(path, encoding="utf-8"))
        counts = {}
        for row in doc["rows"]:
            counts[row.get("section", "?")] = counts.get(row.get("section", "?"), 0) + 1
        print(run, "all rows", len(doc["rows"]), "|", ", ".join("%s %d" % item for item in sorted(counts.items(), key=lambda item: -item[1])))
