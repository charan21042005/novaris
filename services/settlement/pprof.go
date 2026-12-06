// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2: Settlement Consumer Daemon - Go pprof Profiling Endpoint (Day 39)
// FILE: services/settlement/pprof.go
// ==============================================================================
//
// 📚 BEGINNER CS PROFILING GUIDE:
//   Long-running Kafka settlement workers perform continuous JSON deserialization,
//   UUID checks, idempotency map lookups, and double-entry ledger calculations.
//   Exposing an isolated loopback `net/http/pprof` endpoint (`127.0.0.1:6061`) lets
//   SREs run `go tool pprof http://127.0.0.1:6061/debug/pprof/heap` against a live
//   settlement worker without impacting Kafka consumer loop latency!
// ==============================================================================

package main

import (
	"log"
	"net/http"
	"net/http/pprof"
	"strings"
	"time"
)

// NewSettlementPprofMux constructs an isolated HTTP multiplexer exposing all Go
// runtime pprof diagnostic profiles for the Settlement Consumer daemon.
func NewSettlementPprofMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

// StartSettlementPprofServer optionally starts the Settlement worker pprof server
// when `addr` is non-empty (controlled via `-pprof` flag or `NOVARIS_SETTLEMENT_PPROF_ADDR`).
func StartSettlementPprofServer(addr string) *http.Server {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return nil
	}

	srv := &http.Server{
		Addr:              trimmed,
		Handler:           NewSettlementPprofMux(),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      90 * time.Second,
	}

	go func() {
		log.Printf("[SETTLEMENT_PPROF] Worker profiling listening on http://%s/debug/pprof/", trimmed)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[SETTLEMENT_PPROF_WARN] Server error on %s: %v", trimmed, err)
		}
	}()
	return srv
}
