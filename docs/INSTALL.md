# Installation and building

## Installation (Binary)

Releases: [Canary MCP releases](https://github.com/neo4j-labs/neo4j-mcp-canary/releases)

1. Download the archive for your OS/arch.
2. Extract and place `neo4j-mcp-canary` on your `PATH`.

Mac / Linux:

> On Mac, you may be warned the first time you try to run the binary. If so, approve it via **System Settings → Privacy & Security**.

```bash
chmod +x neo4j-mcp-canary
sudo mv neo4j-mcp-canary /usr/local/bin/
```

Windows (PowerShell / cmd):

```powershell
move neo4j-mcp-canary.exe C:\Windows\System32
```

Verify the installation:

```bash
neo4j-mcp-canary -v
```

Should print the installed version.

## Building from Source

Requires Go 1.26+ (see `go.mod`).

Build for your current platform with [Task](https://taskfile.dev):

```bash
task build
```

This produces `bin/neo4j-mcp-canary`. Without Task, the equivalent is:

```bash
go build -C cmd/neo4j-mcp -o ../../bin/
```

### Cross-compiling for macOS / Linux

Cross-compile by setting `GOOS`/`GOARCH` and disabling cgo (the codebase is
pure Go, so `CGO_ENABLED=0` produces a fully static binary with no runtime
dependencies on the target machine):

```bash
CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -C cmd/neo4j-mcp -o ../../dist/neo4j-mcp-canary_darwin_amd64
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -C cmd/neo4j-mcp -o ../../dist/neo4j-mcp-canary_darwin_arm64
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -C cmd/neo4j-mcp -o ../../dist/neo4j-mcp-canary_linux_amd64
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -C cmd/neo4j-mcp -o ../../dist/neo4j-mcp-canary_linux_arm64
```

To stamp a version into the binary (`-v` / `--version`), pass an `ldflags`
override — this is what the release pipeline does for tagged builds:

```bash
go build -C cmd/neo4j-mcp -o ../../dist/neo4j-mcp-canary \
  -ldflags "-X 'main.Version=$(git rev-parse --short HEAD)'"
```

Without it, `Version` defaults to `"development"`, which also disables
telemetry regardless of `NEO4J_TELEMETRY` (see [Telemetry](../README.md#telemetry)).

Official multi-platform release archives (including Windows) are built by
[GoReleaser](https://goreleaser.com/) per `.goreleaser.yaml` — see
[Installation (Binary)](#installation-binary) to download those instead of
building locally.
