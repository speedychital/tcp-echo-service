# TCP Echo Service

A minimal TCP echo server written in Go. It listens for TCP connections and echoes back any data sent by connected clients.

## Defaults

- Host: `localhost`
- Port: `7` (RFC 862 echo)
- Protocol: `tcp`

These values are defined in the `CONN_HOST`, `CONN_PORT`, and `CONN_TYPE` constants in [index.go](index.go#L7-L13).

## Prerequisites

- Go (1.18+ recommended)

## Build

From the project root:

```bash
# build executable
go build -o tcp-echo
```

## Run

You can run directly with `go run` or the built binary:

```bash
# run with Go
go run index.go

# or run built binary (Windows)
.\tcp-echo.exe

# or run built binary (Unix)
./tcp-echo
```

If binding to port 7 fails on your OS, either run the process with elevated privileges or change `CONN_PORT` in [index.go](index.go#L7-L13) to a non-privileged port (e.g. `8007`).

## Test

- Using `nc` (netcat):

```bash
nc localhost 7
# type text, it should be echoed back
```

- Using `telnet`:

```bash
telnet localhost 7
```

- Quick connectivity check on PowerShell:

```powershell
Test-NetConnection -ComputerName localhost -Port 7
```

## Configure

To change the host, port, or protocol, edit the constants near the top of [index.go](index.go#L7-L13):

```go
const (
    CONN_HOST = "localhost"
    CONN_PORT = "7"
    CONN_TYPE = "tcp"
)
```

## Notes

- Port 7 is the well-known echo service; many systems block or reserve it. Use a different port for experimentation if necessary.
