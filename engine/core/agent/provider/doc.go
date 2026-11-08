// Package provider defines Arandu's provider adapter protocol: driver kinds,
// configured instances, capability declarations, explicit authentication and
// the in-memory registry used by the runtime.
//
// A driver kind identifies an adapter implementation family (an OpenAI-compatible
// endpoint, an ACP process, a native SDK and so on). An instance ID identifies
// one configured provider inside a Registry. Many instances may share a kind;
// each instance owns its configuration, credentials and auth state.
//
// Capabilities are declared by the adapter. The zero value of a capability is
// unsupported, so callers must gate optional features through Capabilities or
// Registry.Resolve instead of assuming that a provider supports them.
//
// Authentication is always explicit. Registering an adapter, reading its
// descriptor, inspecting capabilities or reading auth status never starts a
// login flow. Only StartAuth begins setup. The package performs no network I/O;
// adapters own their transports.
package provider
