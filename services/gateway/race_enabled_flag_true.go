//go:build race

// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// FILE: services/gateway/race_enabled_flag_true.go
// ==============================================================================
// Beginner Note: Go automatically defines the `race` build constraint ONLY when
// invoked with `go test -race`. Wall-clock throughput SLA tests use this constant
// to account cleanly for ThreadSanitizer's 2x-5x instrumentation slowdown while
// keeping normal production-build SLAs (e.g. >= 5,000 msgs/sec) strictly enforced!
// ==============================================================================

package main

const isRaceDetectorEnabled = true
