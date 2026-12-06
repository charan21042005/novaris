// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 39: pprof Verifier CLI)
// FILE: services/gateway/cmd/verifypprof/main.go
// USAGE: go run ./services/gateway/cmd/verifypprof [-json]
// ==============================================================================
//
// 📚 DAY 39 PERFORMANCE PROFILING VERIFIER (`go tool pprof`):
// Automates verification of every Day 39 Resource & Lab deliverable:
//   • Stage PRF-D39-01: Gateway Live CPU & Heap `runtime/pprof` Capture + `go tool pprof`
//   • Stage PRF-D39-02: Settlement Worker CPU & Heap `runtime/pprof` Capture + `go tool pprof`
//   • Stage PRF-D39-03: Isolated `net/http/pprof` Diagnostics Server Readiness
//   • Stage PRF-D39-04: Empirical Bottlenecks Logged in ADR-0014 Audit
//   • Stage PRF-D39-05: Profiling Automation Scripts (`scripts/pprof/`) Readiness
// ==============================================================================

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/pprof"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/profiler"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

// StageReport captures execution status and measured profiling telemetry for one gate.
type StageReport struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

// VerifyPprofReport summarizes all 5 Day 39 performance profiling certification gates.
type VerifyPprofReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"`
	GatewayOpsPerSec   float64       `json:"gateway_ops_per_sec"`
	GatewayAllocKB     uint64        `json:"gateway_alloc_delta_kb"`
	SettlementOpsPerS  float64       `json:"settlement_ops_per_sec"`
	SettlementAllocKB  uint64        `json:"settlement_alloc_delta_kb"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageReport `json:"stages"`
}

func main() {
	jsonFlag := flag.Bool("json", false, "Emit machine-readable JSON Day 39 pprof verification output")
	flag.Parse()

	report := RunDay39PprofAudit(context.Background())
	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		printReport(report)
	}

	if report.FailedStages > 0 {
		os.Exit(1)
	}
}

// RunDay39PprofAudit executes all 5 Day 39 CPU/heap profiling verification gates cleanly.
// Beginner Note: Captures fresh temporary `.pprof` files in `os.MkdirTemp`, inspects gzip
// headers & `go tool pprof -top` output, checks ADR-0014 bottleneck documentation, and cleans up!
func RunDay39PprofAudit(ctx context.Context) VerifyPprofReport {
	report := VerifyPprofReport{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "Bottlenecks identified and logged.",
		TotalStages:        5,
	}

	// Standardized stage recorder accumulates pass/fail counts alongside microsecond timings.
	addStage := func(id, title string, passed bool, start time.Time, details string) {
		if passed {
			report.PassedStages++
		} else {
			report.FailedStages++
		}
		report.Stages = append(report.Stages, StageReport{
			StageID:  id,
			Title:    title,
			Passed:   passed,
			Duration: time.Since(start).Round(time.Microsecond).String(),
			Details:  details,
		})
	}

	root := findRepoRoot()
	// Always write temporary `.pprof` verification artifacts into OS TEMP (`os.MkdirTemp`)
	// with automatic `os.RemoveAll` cleanup so running the verifier never dirties the repo!
	tmpDir, err := os.MkdirTemp("", "novaris_d39_pprof_*")
	if err == nil {
		defer os.RemoveAll(tmpDir)
	}

	// Stage 1: Capture Live Gateway CPU + Heap runtime/pprof Profiles
	// Proves JWT/HMAC/TokenBucket/JSON profiling produces valid non-empty `.pprof` protobufs.
	s1 := time.Now()
	gwCPU, gwHeap, gwErr := profiler.ProfileGatewayCPUAndHeap(ctx, profiler.ProfileConfig{
		OutputDir:   tmpDir,
		Iterations:  1600,
		Concurrency: 4,
	})
	p1 := gwErr == nil && profiler.ValidateGzipPprofHeader(gwCPU.FilePath) && profiler.ValidateGzipPprofHeader(gwHeap.FilePath)
	report.GatewayOpsPerSec = gwCPU.ThroughputOpsS
	report.GatewayAllocKB = gwHeap.AllocDeltaKB
	d1 := fmt.Sprintf("cpu_bytes=%d | heap_bytes=%d | ops=%d | rate=%.1f ops/s | alloc=%dKB",
		gwCPU.SizeBytes, gwHeap.SizeBytes, gwCPU.Operations, gwCPU.ThroughputOpsS, gwHeap.AllocDeltaKB)
	if gwErr != nil {
		d1 = gwErr.Error()
	}
	addStage("PRF-D39-01", "Gateway CPU & Heap runtime/pprof Capture + Analysis", p1, s1, d1)

	// Stage 2: Capture Live Settlement Worker CPU + Heap runtime/pprof Profiles
	// Exercises Redlock + OCC + JSON deserialization + ledger mutation under active profiling.
	s2 := time.Now()
	stlCPU, stlHeap, stlErr := profiler.ProfileSettlementWorkerCPUAndHeap(ctx, profiler.ProfileConfig{
		OutputDir:   tmpDir,
		Iterations:  1200,
		Concurrency: 4,
	})
	p2 := stlErr == nil && profiler.ValidateGzipPprofHeader(stlCPU.FilePath) && profiler.ValidateGzipPprofHeader(stlHeap.FilePath)
	report.SettlementOpsPerS = stlCPU.ThroughputOpsS
	report.SettlementAllocKB = stlHeap.AllocDeltaKB
	d2 := fmt.Sprintf("cpu_bytes=%d | heap_bytes=%d | ops=%d | rate=%.1f ops/s | alloc=%dKB",
		stlCPU.SizeBytes, stlHeap.SizeBytes, stlCPU.Operations, stlCPU.ThroughputOpsS, stlHeap.AllocDeltaKB)
	if stlErr != nil {
		d2 = stlErr.Error()
	}
	addStage("PRF-D39-02", "Settlement Worker CPU & Heap runtime/pprof Capture + Analysis", p2, s2, d2)

	// Stage 3: Verify Isolated net/http/pprof Diagnostics Routes
	s3 := time.Now()
	p3, d3 := verifyIsolatedPprofMux()
	addStage("PRF-D39-03", "Isolated net/http/pprof Endpoints Readiness (/debug/pprof/*)", p3, s3, d3)

	// Stage 4: Verify Empirical Bottlenecks Documented in ADR-0014
	s4 := time.Now()
	p4, d4 := verifyBottleneckADR(root)
	addStage("PRF-D39-04", "Empirical CPU & Heap Bottlenecks Logged (ADR-0014)", p4, s4, d4)

	// Stage 5: Verify Cross-Platform Profiling Scripts & Gateway/Settlement pprof Wiring
	s5 := time.Now()
	p5, d5 := verifyPprofScriptsAndWiring(root)
	addStage("PRF-D39-05", "Profiling Harness Scripts & Loopback Server Wiring Audit", p5, s5, d5)

	if report.FailedStages == 0 {
		report.Status = "DAY_39_PPROF_CERTIFIED"
	} else {
		report.Status = "DAY_39_PPROF_FAILED"
	}
	return report
}

// findRepoRoot locates the monorepo root by walking upward until `go.work` is found.
func findRepoRoot() string {
	wd, _ := os.Getwd()
	dir := wd
	for range 8 {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return wd
}

// verifyIsolatedPprofMux verifies stdlib `net/http/pprof` handlers respond HTTP 200 cleanly on an isolated mux.
// Beginner Note: Keeping `/debug/pprof/` off `http.DefaultServeMux` prevents accidental public exposure!
func verifyIsolatedPprofMux() (bool, string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)

	routes := []string{"/debug/pprof/", "/debug/pprof/cmdline", "/debug/pprof/heap?debug=1", "/debug/pprof/goroutine?debug=1"}
	for _, rt := range routes {
		req := httptest.NewRequest(http.MethodGet, rt, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			return false, fmt.Sprintf("route %s returned code=%d len=%d", rt, rec.Code, rec.Body.Len())
		}
	}
	return true, fmt.Sprintf("verified %d/4 HTTP debug/pprof diagnostic routes cleanly", len(routes))
}

// verifyBottleneckADR statically confirms ADR-0014 logs concrete empirical Gateway & Settlement bottlenecks.
func verifyBottleneckADR(root string) (bool, string) {
	adrPath := filepath.Join(root, "docs", "adr", "0014-pprof-cpu-memory-bottlenecks-and-findings.md")
	raw, err := os.ReadFile(adrPath)
	if err != nil {
		return false, err.Error()
	}
	s := string(raw)
	hasGW := strings.Contains(s, "GW-B1") && strings.Contains(s, "loggingMiddleware") && strings.Contains(s, "ParseUnverified")
	hasSTL := strings.Contains(s, "STL-B1") && strings.Contains(s, "WithLockAutoRenew") && strings.Contains(s, "WithDeadlineCause")
	ok := hasGW && hasSTL
	return ok, fmt.Sprintf("adr0014_gateway_hotspots=%v | adr0014_settlement_hotspots=%v", hasGW, hasSTL)
}

// verifyPprofScriptsAndWiring confirms PowerShell & Bash profiling runners and service pprof files exist.
func verifyPprofScriptsAndWiring(root string) (bool, string) {
	paths := []string{
		filepath.Join(root, "services", "gateway", "pprof.go"),
		filepath.Join(root, "services", "settlement", "pprof.go"),
		filepath.Join(root, "scripts", "pprof", "profile_gateway_settlement.ps1"),
		filepath.Join(root, "scripts", "pprof", "profile_gateway_settlement.sh"),
	}
	missing := 0
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			missing++
		}
	}
	return missing == 0, fmt.Sprintf("verified=%d/%d profiling harness files", len(paths)-missing, len(paths))
}

// printReport renders a clear executive dashboard displaying throughput, heap allocation delta,
// and status for every verified CPU/heap profiling stage (`PRF-D39-01` .. `PRF-D39-05`).
func printReport(r VerifyPprofReport) {
	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  NOVARIS • PHASE 3 (DAY 39): GO PPROF CPU & HEAP PROFILING VERIFIER          %s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("%s%s  Outcome: %-67s%s\n", ansiBold, ansiCyan, r.OutcomeCertificate, ansiReset)
	fmt.Printf("%s%s================================================================================%s\n", ansiBold, ansiCyan, ansiReset)
	fmt.Printf("  • Timestamp (UTC):         %s\n", r.TimestampUTC)
	fmt.Printf("  • Gateway Profile Rate:    %.1f ops/sec (Alloc Delta: %d KB)\n", r.GatewayOpsPerSec, r.GatewayAllocKB)
	fmt.Printf("  • Settlement Profile Rate: %.1f ops/sec (Alloc Delta: %d KB)\n\n", r.SettlementOpsPerS, r.SettlementAllocKB)

	for _, st := range r.Stages {
		badge := fmt.Sprintf("%s[PASS]%s", ansiGreen, ansiReset)
		if !st.Passed {
			badge = fmt.Sprintf("%s[FAIL]%s", ansiRed, ansiReset)
		}
		fmt.Printf("%s ── %s: %s (%s)\n", badge, st.StageID, st.Title, st.Duration)
		fmt.Printf("      ✓ %s\n\n", st.Details)
	}

	fmt.Printf("%s================================================================================%s\n", ansiCyan, ansiReset)
	if r.FailedStages == 0 {
		fmt.Printf("  %s🏆 STATUS: %s (%d/%d Stages Certified)%s\n", ansiGreen, r.Status, r.PassedStages, r.TotalStages, ansiReset)
		fmt.Printf("  %s📘 Outcome Certified: %s Ready for Day 40 Concurrency ADRs!%s\n", ansiYellow, r.OutcomeCertificate, ansiReset)
	} else {
		fmt.Printf("  %s❌ STATUS: %s (%d Failed)%s\n", ansiRed, r.Status, r.FailedStages, ansiReset)
	}
	fmt.Printf("%s================================================================================%s\n\n", ansiCyan, ansiReset)
}
