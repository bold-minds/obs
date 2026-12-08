// Package obs wraps OpenTelemetry tracing with sampling and business-event helpers.
//
// Init or InitFromEnv configures a global client that exports spans to
// Honeycomb over OTLP/HTTP. The helpers start spans on the global
// OpenTelemetry tracer provider, so they also work with a provider set up
// elsewhere, and do nothing visible when none is set. The subpackages
// config, sampling, tracing, business and providers hold the
// implementation; this package re-exports what most callers need.
package obs
