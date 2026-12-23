# mini-kv

A lightweight key-value store in Go focused on concurrent in-memory storage, write-ahead log (WAL) crash recovery, and leader-based replication.

> Status: Work in progress. Currently implementing the core storage engine before wiring up the WAL and replication layer.

## Roadmap

- [x] Concurrent in-memory key-value engine (`GET`, `SET`, `DELETE`) using `sync.RWMutex`
- [ ] Unit tests and concurrent stress tests (`go test -race`)
- [ ] Append-only Write-Ahead Log (WAL) with checksums and startup replay
- [ ] HTTP/TCP node server
- [ ] Leader-based replication with LSN-based follower sync
- [ ] Read/write throughput benchmarks

## Design Notes

- **Concurrency:** Uses `sync.RWMutex` so concurrent `GET` calls proceed in parallel while `SET` and `DELETE` take an exclusive write lock.
- **Durability (planned):** Mutations will be appended and `fsync`ed to an on-disk WAL with tombstones for deletes before acknowledging writes.
- **Replication (planned):** Single-leader setup where the leader assigns monotonic log sequence numbers (LSNs) and streams WAL entries to followers.
