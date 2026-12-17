# Machine View

`internal/machine` reads the computer's connection table and the process that owns each connection, with the tools the system already has, on an interval. It feeds the Machine view, `formnet snapshot`, the `machine_snapshot` MCP tool, and the Process column of Flows. It needs no administrator rights and no proxy.

## Layout

| Path | What lives there |
| --- | --- |
| `internal/machine/monitor.go` | The polling loop (`FORMNET_MACHINE_INTERVAL`, 2 seconds), the latest snapshot, the event to the stream |
| `internal/machine/take.go` | One snapshot: tools, parsing, assembling |
| `internal/machine/take_darwin.go`, `lsof.go`, `ps.go`, `nettop.go`, `nettop_darwin.go` | macOS: lsof for sockets, ps for processes, nettop for byte counts |
| `internal/machine/take_linux.go`, `procnet.go` | Linux (not Android): the socket tables under /proc/net and their owners |
| `internal/machine/take_windows.go`, `netstat.go` | Windows: `netstat -ano` and tasklist, run without console windows |
| `internal/machine/take_android.go` | Android: a snapshot that says the table cannot be read (`source: android`) |
| `internal/machine/take_other.go` | Any other system: unsupported |
| `internal/machine/assemble.go`, `types.go` | Snapshot shape: processes, connections, closed-since-last markers |
| `internal/machine/attribute.go`, `attribute_darwin.go`, `attribute_linux.go`, `attribute_other.go` | Naming the process behind a proxy client port, quickly enough for one short curl call on macOS and Linux |
| `internal/machine/resolve.go` | Reverse DNS, off unless `FORMNET_REVERSE_DNS=1`; a name is shown only when it resolves back to the address |
| `internal/machine/tools.go` | Finding the system tools and running them with a bound |

## How it works

`monitor.go` takes a snapshot every interval with the platform's `take_*.go`, assembles processes and their connections, marks those closed since the last sample, and publishes `machine.snapshot` on the event stream. The window keeps rows in place between samples until the person sorts again. Separately, when the proxy stores a flow, `attribute*.go` names the program behind its client port; on Windows this follows the 2-second netstat sample, so very short requests may get no name.

## The contract

1. Use only tools the system ships; never ask for root or administrator rights.
2. Never start a console window on Windows from a sample.
3. Reverse DNS stays off by default: it sends PTR queries that reveal what the person is looking at.
4. A platform that cannot read the table returns a snapshot that says so, and the window shows a translated sentence; it never fails silently.

## Gotchas

- Android has not let apps read `/proc/net` since Android 10, so the view is unavailable there (`take_linux.go` is built for `linux && !android`).
- One reading is bounded to 10 seconds (`tools.go`), so a hung tool cannot stop the monitor, and a reading that fails outright keeps the previous table and records the error.
- `netstat -ano` prints its TCP states in the system's language, so rows are read by column position; an unknown state word is read as listening or established from the foreign address.

## Related

[[Architecture]] · [[Manual-Flows-and-Hosts]] · [[Android]]
