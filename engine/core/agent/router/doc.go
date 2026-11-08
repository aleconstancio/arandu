// Package router maps a task to a model, thinking level and agent before
// execution.
//
// A Classifier returns a Category and a confidence for the task. The router
// accepts the verdict only when the confidence meets Config.Threshold and the
// category has a configured Route. Classifier errors, timeouts, low confidence,
// invalid verdicts and unconfigured categories all collapse to the configured
// fallback route. With a nil Classifier every call returns the fallback route,
// which makes routing fully deterministic.
//
// Product-supplied constraints may veto a route on budget or permission
// grounds. A vetoed route is never returned, including the fallback: when the
// fallback is also rejected the router fails closed with ErrNoRoute. Routing
// selects execution parameters only. It never grants permissions, approves side
// effects or bypasses policy gates; callers still evaluate their permission
// rules before executing tools.
//
// The package is in-memory and deterministic. It performs no network I/O and
// never calls a provider; classifiers own their transports.
package router
