# evaldiff

Compares two evaluation runs and flags cases whose score dropped by at least
the configured threshold. Runs are JSON files with a `cases` array of
`{id, score, passed}` objects, paired by id.

    go run . base.json new.json --threshold 0.02

Exit status is 1 when any case regressed and 2 on invalid input. Pass
`--json` to print the full report instead of the text table.
