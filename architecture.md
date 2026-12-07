# Architecture

## What am I building?

A Redis-compatible, in-memory key-value server written in Go, built from scratch as a learning project.

It speaks the Redis protocol (RESP), so the real `redis-cli` and existing Redis client libraries can talk to it without changes. The goal is to understand how a real database server works: network programming, protocol parsing, concurrency, data structures and persistence.

## Goals

- Accept many clients at once over TCP on port 6379.
- Implement RESP2, so `redis-cli` works against the server.
- Support five value types and their core commands: strings, lists, hashes, sets and sorted sets.
- Support key expiration (`EXPIRE`, `TTL`, `SET ... EX`).
- Persist data to disk so it survives a restart: first an append-only file (AOF), then snapshots.
- Be tested well enough that every package has unit tests, and CI runs `go vet` and `go test -race` on every pull request.
- Benchmark against real Redis with `redis-benchmark`, and document the results.

## Non-goals

These are deliberately out of scope, at least for now:

- **Clustering and sharding.** The server is a single node.
- **Lua scripting** (`EVAL`), modules, Redis Stack features (JSON, search).
- **ACLs and authentication**, TLS.
- **RESP3.** RESP2 is enough for `redis-cli` and most clients.
- **Matching Redis's performance.** The aim is to be correct and reasonably fast, not to beat a C codebase tuned for 15 years.
- **Every command.** Only the commands listed in the scope below.

Optional extras, only after everything else works: pub/sub, transactions (`MULTI`/`EXEC`), and primary–replica replication.

## Scope: supported commands

| Type | Commands |
|---|---|
| Connection | `PING`, `ECHO` |
| Keys | `DEL`, `EXISTS`, `TYPE`, `KEYS`, `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, `PERSIST` |
| Strings | `SET` (with `NX`, `XX`, `EX`, `PX`), `GET`, `INCR`, `DECR`, `INCRBY` |
| Lists | `LPUSH`, `RPUSH`, `LPOP`, `RPOP`, `LLEN`, `LRANGE` |
| Hashes | `HSET`, `HGET`, `HDEL`, `HGETALL`, `HLEN` |
| Sets | `SADD`, `SREM`, `SMEMBERS`, `SISMEMBER`, `SCARD` |
| Sorted sets | `ZADD`, `ZSCORE`, `ZREM`, `ZCARD`, `ZRANGE`, `ZRANK` |
| Server | `INFO`, `DBSIZE`, `SAVE`, `BGSAVE` |

Using a command on a key of the wrong type returns a `WRONGTYPE` error, the same as Redis.

## Main components

```
cmd/server            entry point: parse flags, wire components together, start
internal/server       TCP listener, one goroutine per client connection
internal/resp         RESP parser (bytes -> values) and writer (values -> bytes)
internal/command      dispatcher (command name -> handler) and command handlers
internal/store        the in-memory database: keys, typed values, expiry, locking
internal/datastruct   custom data structures, e.g. the skip list for sorted sets
internal/persistence  AOF logging and replay, snapshots
```

### How they depend on each other

```
cmd/server
    |
    v
internal/server ----> internal/resp
    |                      ^
    v                      |
internal/command ----------+
    |            \
    v             v
internal/store   internal/persistence
    |
    v
internal/datastruct
```

Dependencies only point downward. `resp`, `store` and `datastruct` never import `server` or `command`. This keeps each package testable on its own and avoids import cycles.

### Responsibilities

- **server** owns connections: accepting them, reading bytes, writing replies, timeouts and shutdown. It knows nothing about what commands mean.
- **resp** is pure translation between bytes and Go values. It has no knowledge of commands or the network, which makes it easy to unit-test and fuzz.
- **command** gives meaning to requests: it checks arguments, calls the store, and builds the reply. One file per command group (strings, lists, hashes and so on).
- **store** is the single source of truth for data. It is the only place that touches the keyspace, so it is also where concurrency control and expiration live.
- **persistence** records write commands (AOF) and reloads them on startup, and later reads and writes snapshots.

## Request flow

What happens when a client sends `SET a 1`:

1. **server:** the client's goroutine reads bytes from the connection into a buffered reader.
2. **resp:** the parser turns the bytes into an array of strings: `["SET", "a", "1"]`. If only part of the command has arrived, it waits for more bytes. If several commands arrived at once (pipelining), they are handled one by one.
3. **command:** the dispatcher looks up `SET` (case-insensitive), checks the number of arguments, and calls the `SET` handler.
4. **store:** the handler stores the value `"1"` under key `"a"`, replacing any old value and clearing any old expiry.
5. **persistence:** because `SET` is a write, the command is appended to the AOF.
6. **resp:** the handler's reply (`OK`) is serialized as a simple string.
7. **server:** the reply bytes are written back to the client.

A read such as `GET a` follows the same path, but skips step 5, and the store first checks whether the key has expired.

Errors (unknown command, wrong number of arguments, wrong type) are returned as RESP error replies. A malformed request closes the connection, as in Redis.

## Concurrency model

Each client connection runs in its own goroutine. All goroutines share one keyspace in `store`, so access to it must be synchronized.

Options under consideration (to be decided in `docs/concurrency.md`):

1. **A single `sync.RWMutex`** around the whole keyspace. Simplest; contention under many writers.
2. **A sharded map:** the keyspace split into N shards, each with its own lock. Less contention; multi-key commands become harder.
3. **A single owner goroutine** that holds the data and receives commands over a channel. Closest to real Redis (single-threaded execution); no locks inside the store.

## Expiration

- Each key can have an optional deadline.
- **Lazy expiration:** every read checks the deadline and treats expired keys as missing.
- **Active expiration:** a background goroutine periodically samples keys with deadlines and deletes expired ones, so keys that are never read still get freed.
- The clock is injectable, so tests can move time forward without sleeping.

## Persistence

- **AOF first:** every successful write command is appended to a file in RESP format. On startup the file is replayed to rebuild the dataset. The fsync policy (`always`, `everysec`, `no`) is configurable.
- **Snapshots second:** `SAVE` writes the whole dataset to a file; `BGSAVE` does it in a background goroutine while clients keep being served.

## Testing strategy

- Unit tests next to each package (`*_test.go`), table-driven where possible.
- Fuzz tests for the RESP parser.
- Integration tests that start the server on a random port and talk to it over TCP.
- Concurrency tests with many clients, always run with `-race`.
- Manual checks against the real `redis-cli`.

## Open questions

- Which concurrency model to use (see above).
- How the active-expiration goroutine interacts with the chosen locking strategy.
- How big the AOF can get before it needs rewriting (compaction), and whether to implement rewriting.
- Snapshot file format: a custom binary format, or something simpler first.

## Roadmap

The work is tracked on the Jira board, one epic per stage:

1. Project setup
2. TCP server
3. RESP protocol
4. Commands
5. Concurrency
6. Expiration
7. Data types
8. Persistence
9. Benchmark and polish
10. Extras (pub/sub, transactions, replication)