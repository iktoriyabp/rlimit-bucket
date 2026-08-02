# rlimit-bucket

Per-key token bucket limiter for RPC endpoints. Each key gets its own bucket that refills at a fixed rate; requests over the limit are rejected and counted so you can see which callers are noisy.

```sh
go run . --rate 5 --burst 10 --key 10.0.0.7 --key 10.0.0.8 --cost 1
```

Output lists one line per key (`allow` or `reject`); add `--json` for counters. Tests: `go test ./...`.
