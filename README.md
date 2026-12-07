# redis-clone

[![CI](https://github.com/aysunsuleymanii/redis-clone/actions/workflows/workflow.yml/badge.svg)](https://github.com/aysunsuleymanii/redis-clone/actions/workflows/workflow.yml)

A Redis-compatible, in-memory key-value server written from scratch in Go.

It speaks the Redis protocol (RESP), so the real `redis-cli` and existing Redis client libraries can talk to it. I'm building it to learn how a database server works from the inside: network programming, protocol parsing, concurrency, data structures and persistence.

> **Status:** early development. The project layout and CI are in place; the TCP server is next. See the [roadmap](#roadmap) for progress.

## Features

Planned, in the order they will be built:

- TCP server on port 6379 that handles many clients at once
- RESP2 protocol, compatible with `redis-cli`
- Strings, lists, hashes, sets and sorted sets, with their core commands
- Key expiration (`EXPIRE`, `TTL`, `SET ... EX`)
- Persistence with an append-only file (AOF) and snapshots
- Benchmarks against real Redis

Out of scope: clustering, Lua scripting, ACLs, TLS and RESP3. The full list of supported commands is in [docs/architecture.md](docs/architecture.md#scope-supported-commands).

## Getting started

### Requirements

- Go (the version is set in [`go.mod`](go.mod))
- Optional: `redis-cli`, to talk to the server (`brew install redis` on macOS)

### Run

```sh
git clone https://github.com/aysunsuleymanii/redis-clone.git
cd redis-clone
go run ./cmd/server
```

### Build

```sh
go build -o bin/redis-clone ./cmd/server
./bin/redis-clone
```

### Test

```sh
go vet ./...
go test -race ./...
```

CI runs the same checks on every pull request into `main`.

## Project layout

```
cmd/server/            entry point
internal/server/       TCP listener and client connections
internal/resp/         RESP parser and writer
internal/command/      command dispatcher and handlers
internal/store/        in-memory keyspace, expiration, locking
internal/datastruct/   custom data structures (skip list)
internal/persistence/  AOF and snapshots
docs/                  design notes
```

Packages under `internal/` are added as each stage is built. How they fit together, and how a request flows through them, is described in [docs/architecture.md](docs/architecture.md).

## Roadmap

- [x] Project setup: Go module, layout, CI
- [ ] TCP server
- [ ] RESP protocol
- [ ] First commands (`PING`, `ECHO`, `SET`, `GET`, `DEL`)
- [ ] Concurrency
- [ ] Expiration
- [ ] Data types: lists, hashes, sets, sorted sets
- [ ] Persistence: AOF, then snapshots
- [ ] Benchmarks and polish
- [ ] Extras: pub/sub, transactions, replication

## Documentation

- [Architecture](docs/architecture.md): goals, components, request flow and open questions

## Resources

- [Redis serialization protocol specification](https://redis.io/docs/latest/develop/reference/protocol-spec/)
- [Redis command reference](https://redis.io/docs/latest/commands/)
- [Build Your Own Redis](https://build-your-own.org/redis/) for concepts (this project uses none of its code)