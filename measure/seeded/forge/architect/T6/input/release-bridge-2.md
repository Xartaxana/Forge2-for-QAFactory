# Release bridge-2 (checkpoint II)

On its first write after this release the bridge writer commits one new top-level key, `origin`, to the registry file: the writer's name and version, the date it took over, and the commit the registry came from. Later writes keep it as it is.
The schema string stays `words/2`; the records and their form are unchanged.
The `origin` block is the provenance of the file: it is the only place that says which writer took the registry over and from which commit.
The image of the registry after this release is input/registry-checkpoint-II.yaml (two records, with `origin`).
