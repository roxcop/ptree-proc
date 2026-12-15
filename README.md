# ptree-proc

`ptree` reads `/proc`, builds a process forest, and prints a filtered tree. Match names case-insensitively and cap how far down each root goes.

## Run it

```sh
go install github.com/roxcop/ptree-proc@latest
ptree --name node --depth 3
```

Sample:

```text
$ ptree --name node --depth 2
1201 node
├─ 1202 node
│  └─ 1203 worker
└─ 1204 node
```

## Flags

| flag | default | meaning |
| --- | --- | --- |
| `--name` | empty | case-insensitive substring match |
| `--depth` | `3` | levels below each matching root |
| `--pid` | `0` | exact root pid; `0` means every match |
| `--json` | `false` | emit the same forest as JSON |

Exit codes: `0` success, `1` read or match failure, `2` bad flags.

## JSON output

`--json` writes an array of roots. Children are omitted when empty.

```json
[
  {
    "pid": 1201,
    "ppid": 1,
    "name": "node",
    "children": [
      {"pid": 1202, "ppid": 1201, "name": "node"}
    ]
  }
]
```

## How it works

- Scans numeric entries under `/proc`.
- Reads `Name` and `PPid` from each `status` file.
- Groups processes by parent and sorts siblings by pid.
- Picks roots with `--pid` or by name filter.
- Walks descendants until the depth limit is reached.

Missing or unreadable status files are skipped. A pid with no matching name under `--name` is not a root.

## Build and test

```sh
go test ./...
go vet ./...
```

The package uses only the Go standard library and reads live process data. Linux is required because `/proc` is the source.

## Limits

- Process names are short kernel names, not full command lines.
- A depth of `0` prints roots only.
- Trees can contain cycles only in synthetic proc fixtures; the walk guards against them.
