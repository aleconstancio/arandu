// Package sessionimport defines a provider-neutral contract for discovering and
// importing external agent sessions into Arandu.
//
// A Source adapts one provider's session catalog (ACP, a native SDK, a
// transcript directory) into ProviderSession values. An Importer scans those
// sources and persists sessions through an injected Sink, which owns the mapping
// into Arandu session and run provenance. Import bookkeeping is kept in a
// tenant-scoped Ledger keyed by provider and provider session ID.
//
// The package performs no network I/O. Provider adapters own their transports
// and must project provider payloads into the neutral ProviderSession shape
// before returning them, so orchestration never depends on provider internals.
package sessionimport
