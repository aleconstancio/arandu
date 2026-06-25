# vcr — HTTP Request/Response Recording and Replay

Package `vcr` (github.com/aleconstancio/talos/engine/providers/shared/vcr) records and
replays HTTP interactions as JSON cassettes for deterministic tests without
network access.

## Key Types

- `Recorder` — `http.RoundTripper` with Record/Replay/Passthrough modes
- `Cassette` / `CassetteRequest` / `CassetteResponse` — serialized HTTP pairs
- `SaveCassette(dir, key, c)` / `LoadCassette(dir, key)` — file I/O helpers

## Package Path

```
github.com/aleconstancio/talos/engine/providers/shared/vcr
```
