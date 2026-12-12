# fwatch-cli

Polls a directory tree and prints debounced change events. Built for backup
jobs that want to know when a SQLite database and its WAL settle before the
copy starts.

## Quick start

    go install github.com/reyshooter-90/fwatch-cli@latest
    fwatch /var/lib/app --debounce 200ms

    write  db/app.sqlite
    write  db/app.sqlite-wal
    create db/app.sqlite-shm
    remove db/app.sqlite-shm

Paths are printed relative to the watched root, and a burst of writes on the
same file becomes a single event once the tree goes quiet.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--debounce` | `200ms` | Quiet period before a batch is released |
| `--interval` | `100ms` | Delay between directory walks |
| `--json` | `false` | Emit each batch as one JSON array |

Exit codes: `0` after an interrupt, `1` for flag or walk errors.

## Output format

Plain mode prints one sorted line per event:

    $ fwatch backup/ --debounce 500ms
    create backup/index.db
    write  backup/index.db

JSON mode emits the batch as an array of objects:

    $ fwatch backup/ --json
    [{"path":"backup/index.db","op":"create"}]

## How it works

Each tick walks the tree and fingerprints every regular file by size,
modification time and mode. Diffing that snapshot against the previous one
yields `create`, `write` and `remove` events, which enter a per-path
debouncer before printing.

Merging rules inside one quiet window:

- `create` followed by `write` stays `create`
- `create` followed by `remove` cancels out
- `remove` followed by `create` becomes `write`

## Project layout

    main.go             flag parsing, polling loop and output
    watch/snapshot.go   walk, fingerprint and diff
    watch/debounce.go   quiet-window batching and merge rules
    watch/watch_test.go

## Development

    go vet ./...
    go test ./...

The debouncer takes an injected clock, so the tests do not sleep.

## Limitations

Polling cannot see a change that is reverted inside one interval. Symbolic
links are fingerprinted by their own metadata rather than the target's.
