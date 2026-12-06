// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway Service - Go pprof Performance Diagnostics (Day 39)
// FILE: services/gateway/pprof.go
// ==============================================================================
//
// 📚 BEGINNER CS PROFILING GUIDE — ISOLATED `net/http/pprof` SECURITY PATTERN:
//   Go's `net/http/pprof` exposes live runtime CPU sampling (`/debug/pprof/profile`),
//   heap allocation snapshots (`/debug/pprof/heap`), mutex contention, and goroutine
//   stack traces directly over HTTP.
//
//   CRITICAL PRODUCTION RULE:
//     NEVER mount `/debug/pprof/` on the public Internet API mux (`SetupServerMux`)
//     because attackers could read memory snapshots containing internal state!
//     Instead, `NewPprofMux()` wires explicit `pprof.*` handlers onto a strictly
//     isolated `http.ServeMux` bound ONLY to localhost (`NOVARIS_PPROF_ADDR`, e.g.
//     `127.0.0.1:6060`) inside the VPC/loopback namespace!
// ==============================================================================

package main

import (
	"log"
	"net/http"
	"net/http/pprof"
	"strings"
	"time"
)

// NewPprofMux builds a dedicated isolated HTTP router serving Go `net/http/pprof`
// runtime profiles (`index`, `cmdline`, `profile`, `symbol`, `trace`, `heap`, `goroutine`,
// `allocs`, `block`, `mutex`) without mutating Go's global `http.DefaultServeMux`.
func NewPprofMux() *http.ServeMux {
	mux := http.NewServeMux()
	// Core live profiling endpoints mapped explicitly onto isolated mux:
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

// StartPprofDebugServer boots an optional localhost-bound `net/http/pprof` listener
// when `addr` is non-empty (e.g., `NOVARIS_PPROF_ADDR=127.0.0.1:6060`), returning the
// `*http.Server` handle so `main()` can call `Shutdown(ctx)` cleanly on termination.
func StartPprofDebugServer(addr string) *http.Server {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return nil
	}

	srv := &http.Server{
		Addr:              trimmed,
		Handler:           NewPprofMux(),
		ReadHeaderTimeout: 5 * time.Second,
		// WriteTimeout left generous so 30s `/debug/pprof/profile?seconds=30` captures never truncate!
		WriteTimeout: 90 * time.Second,
	}

	go func() {
		log.Printf("[PPROF] Telemetry diagnostics listening cleanly on http://%s/debug/pprof/", trimmed)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[PPROF_WARN] Debug server stopped unexpectedly on %s: %v", trimmed, err)
		}
	}()
	return srv
}
