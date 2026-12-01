# Release bridge-1 (checkpoint I)

The bridge writer replaces the frozen writer for `add`.
It writes the registry in the layout of schema `words/2` and in no other: the same top-level keys, the same one-record-per-line form, the same field order. The file it leaves is the file the frozen writer would leave after the same append.
The image of the registry after this release is input/registry-checkpoint-I.yaml (two records).
