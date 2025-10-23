# rewind

Find your recently deleted files from VS Code timeline

## Installation

```bash
go install github.com/oosawy/rewind@latest
```

## Usage

```bash
# list recent timeline file versions (default: last 3 days, max 5 files, 30m dedupe)
rewind

# filter by resource name with glob
rewind ".go"

# show all entries even if the original file still exists (default: only deleted files)
rewind --all

# increase days to look back (e.g. last 7 days)
rewind --days 7

# show more files (e.g. latest 10 files) (0 to show all)
rewind --limit 10

# reduce the dedupe interval to 10 minutes (0 to show all)
rewind --interval 10

# ignore matching resources (substring or glob)
rewind --ignore ".md"

# combine options: show all `.js` history from last 14 days excluding `side_project`
rewind --all --limit 0 --interval 0 --days 14 --ignore "side_project" ".js"
```
