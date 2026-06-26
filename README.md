# tjanitor

`tjanitor` finds directories under a temp root that are older than a TTL and, when you ask it to, deletes them. Dry run is the default, so the first command you type never removes anything.

```console
$ tjanitor /tmp --ttl 24h --dry-run
root: /tmp
mode: dry-run
scanned: 42
would remove /tmp/build-cache-8f21 (age 51h0m0s, 12.4 MiB)
would remove /tmp/go-build991 (age 26h30m0s, 3.1 MiB)
2 stale directories, nothing removed
```

The same command with `--dry-run=false` removes those two directories and prints the same list with `remove` in front.

## How it works

1. Read the direct children of the root path. Files and symlinks are ignored.
2. Drop any directory whose name does not match `--prefix` when that flag is set.
3. Sort what is left by modification time, oldest first.
4. Treat a directory as stale when its modtime is at least `--ttl` old.
5. With `--keep N`, put the N newest stale directories back.
6. In dry-run mode stop there; otherwise remove each remaining directory and report failures.

Only direct children are considered, so a nested cache tree goes away as one unit and the janitor never walks into unrelated paths.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--ttl` | `24h` | Minimum age of a stale directory, any `time.ParseDuration` string |
| `--dry-run` | `true` | Report candidates only; pass `--dry-run=false` to delete |
| `--prefix` | empty | Keep only directory names with this prefix, e.g. `tmp-` |
| `--keep` | `0` | Never touch the N newest stale directories |

The positional argument is the root directory to scan.

## Output and exit codes

Each candidate is printed as `<verb> <path> (age <duration>, <size>)`, followed by a summary line. Failures are printed after the summary and do not stop the run.

- `0` the run completed, deletions included
- `1` the run could not start: bad TTL, unreadable root, or a root the tool refuses to clean
- `2` usage error: missing root or an unknown flag

## Safety rules

The tool refuses to operate on `/` and on your home directory. Before every deletion it re-checks that the target is still a direct child of the resolved root. Paths are resolved with `filepath.Abs` first, so relative roots behave predictably.

## Development

```console
$ go install github.com/zm38eev/tjanitor@latest
$ go vet ./...
$ go test ./...
```

Tests build real directories under `t.TempDir()` and backdate them with `os.Chtimes`, so no fixtures or sleeps are involved.

## Limitations

- Modification time is the only signal; contents are not inspected.
- Symlinked directories are skipped rather than followed.
- There is no restore path: a removed directory is gone.

## License

MIT. See `LICENSE`.
