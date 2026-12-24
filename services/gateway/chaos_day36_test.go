// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 36: Chaos Integration Suite)
// FILE: services/gateway/chaos_day36_test.go
// RUN: go test -v -count=1 -run TestDay36_ChaosEngineeringMasterSuite ./services/gateway
// ==============================================================================
//
// 📚 DAY 36 MASTER CHAOS SUITE ("System recovers without data loss."):
// Combines in-process chaos injection with a REAL OS process SIGKILL chaos test:
//   - Subtest 1: Outbox Relay SIGKILL mid-batch (#6/15) -> 0 dropped records
//   - Subtest 2: Settlement Worker pod kill (#4/8) + Kafka rebalance redelivery -> 0 duplicate debits
//   - Subtest 3: Redis 5-node Redlock majority crash -> CP safety -> container heal
//   - Subtest 4: REAL OS `novaris-gateway` Binary SIGKILL Mid-Traffic + Clean Reboot Verification!
//                Compiles `./services/gateway` into `t.TempDir()`, fires signed payments,
//                executes `cmd.Process.Kill()` right mid-flight, reboots container #2 on same
//                port, and verifies immediate `/healthz` + signed `POST /v1/payments` recovery!
//   - Benchmark: `BenchmarkDay36_ChaosOutboxRecoveryLatency` measuring post-kill drain speed.
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/chaos"
	"github.com/charan21042005/novaris/services/gateway/internal/outbox"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func pickFreeChaosPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to allocate free TCP port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func waitHealthyChaos(t *testing.T, baseURL string) {
	t.Helper()
	client := &http.Client{Timeout: 500 * time.Millisecond}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(baseURL + "/healthz")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("Gateway container %s failed to pass /healthz within 8s", baseURL)
}

func TestDay36_ChaosEngineeringMasterSuite(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// --------------------------------------------------------------------------
	// SUBTEST 1: Mid-Batch Outbox Relay Kill (Lab L2/L3)
	// --------------------------------------------------------------------------
	t.Run("Subtest1_MidBatchOutboxContainerKill_ZeroDroppedTransactions", func(t *testing.T) {
		res := chaos.ExperimentOutboxRelayMidBatchKill(ctx, 15, 6)
		if !res.ZeroDataLoss || !res.SteadyStateHeld {
			t.Fatalf("Chaos Subtest 1 failed: %+v", res)
		}
		t.Logf("✓ Subtest 1 PASS: %s", res.Summary)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 2: Settlement Worker Pod Kill + Kafka Redelivery Recovery
	// --------------------------------------------------------------------------
	t.Run("Subtest2_SettlementPodKill_AtLeastOnceRedelivery_ZeroDoubleSpend", func(t *testing.T) {
		res := chaos.ExperimentSettlementPodKillMidTransaction(ctx, 8, 4)
		if !res.ZeroDataLoss || !res.ZeroDoubleSpends || !res.SteadyStateHeld {
			t.Fatalf("Chaos Subtest 2 failed: %+v", res)
		}
		t.Logf("✓ Subtest 2 PASS: %s", res.Summary)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 3: Redis Quorum Cascade Kill + Post-Restart Heal
	// --------------------------------------------------------------------------
	t.Run("Subtest3_RedisQuorumContainerCrash_AndHeal", func(t *testing.T) {
		r3 := chaos.ExperimentRedisQuorumNodeKillsAndRecovery(ctx)
		r4 := chaos.ExperimentKafkaAndFeatureContainerBlackout(ctx)
		if !r3.SteadyStateHeld || !r4.SteadyStateHeld {
			t.Fatalf("Chaos Subtest 3 failed: r3=%+v r4=%+v", r3, r4)
		}
		t.Logf("✓ Subtest 3 PASS: Quorum(%s) & Blackout(%s)", r3.Summary, r4.Summary)
	})

	// --------------------------------------------------------------------------
	// SUBTEST 4: REAL Compiled Gateway OS Process SIGKILL Mid-Traffic + Reboot
	// --------------------------------------------------------------------------
	t.Run("Subtest4_RealGatewayProcessSIGKILL_MidTransaction_AndCleanReboot", func(t *testing.T) {
		binName := "novaris-gateway-chaos"
		if runtime.GOOS == "windows" {
			binName += ".exe"
		}
		binPath := filepath.Join(t.TempDir(), binName)

		buildCmd := exec.CommandContext(ctx, "go", "build", "-o", binPath, ".")
		if out, err := buildCmd.CombinedOutput(); err != nil {
			t.Fatalf("Failed building real gateway binary: %v\n%s", err, string(out))
		}

		port := pickFreeChaosPort(t)
		baseURL := fmt.Sprintf("http://127.0.0.1:%d", port)
		startProc := func() *exec.Cmd {
			c := exec.Command(binPath)
			c.Env = append(os.Environ(),
				fmt.Sprintf("PORT=%d", port),
				"NOVARIS_RATE_LIMIT_CAPACITY=1000",
				"NOVARIS_RATE_LIMIT_REFILL=500",
			)
			if err := c.Start(); err != nil {
				t.Fatalf("Failed booting gateway container process: %v", err)
			}
			var waitOnce sync.Once
			waitProc := func() {
				waitOnce.Do(func() {
					_ = c.Wait()
				})
			}
			t.Cleanup(func() {
				if c.Process != nil {
					_ = c.Process.Kill()
				}
				waitProc()
				// On Windows, NTFS & Defender briefly hold the unmapped .exe file handle
				// immediately after TerminateProcess; pause before t.TempDir() RemoveAll runs.
				if runtime.GOOS == "windows" {
					time.Sleep(250 * time.Millisecond)
				}
			})
			waitHealthyChaos(t, baseURL)
			return c
		}

		// Boot Container Instance #1:
		proc1 := startProc()
		client := &http.Client{Timeout: 2 * time.Second}
		merchant := "d3600000-0000-0000-0036-000000000001"
		tok, _ := auth.GenerateToken(merchant, "merchant_admin", time.Hour)
		hmacSecret := auth.GetHMACSecret()

		sendSigned := func(key string, amt int64) (*http.Response, error) {
			rawBody := fmt.Appendf(nil, `{"amount_cents":%d,"recipient":"d3600000-0000-0000-0000-000000000002","currency":"USD"}`, amt)
			ts := time.Now().Unix()
			sig := auth.ComputeHMACSignature(rawBody, ts, hmacSecret)
			req, _ := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/payments", bytes.NewReader(rawBody))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Idempotency-Key", key)
			req.Header.Set("X-Novaris-Timestamp", strconv.FormatInt(ts, 10))
			req.Header.Set("X-Novaris-Signature", sig)
			return client.Do(req)
		}

		// Step 1: Verify Steady State BEFORE failure injection:
		rPre, err := sendSigned("chaos-pre-kill-01", 2500)
		if err != nil || rPre.StatusCode != http.StatusOK {
			t.Fatalf("Pre-chaos payment failed: err=%v resp=%v", err, rPre)
		}
		_ = rPre.Body.Close()

		// Step 2: Launch mid-transaction load burst while EXECUTING REAL `Process.Kill()`!
		var inFlightOK, inFlightDropped atomic.Int64
		var wg sync.WaitGroup
		for i := range 10 {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				if idx == 4 {
					// Kill Container #1 literally right in the middle of active HTTP requests!
					_ = proc1.Process.Kill()
				}
				resp, reqErr := sendSigned(fmt.Sprintf("chaos-burst-%02d", idx), 1500)
				if reqErr == nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
					if resp.StatusCode == http.StatusOK {
						inFlightOK.Add(1)
						return
					}
				}
				inFlightDropped.Add(1)
			}(i)
		}
		wg.Wait()
		_, _ = proc1.Process.Wait()

		// Step 3: Reboot Container Instance #2 cleanly (`RestartPolicy: Always`) and prove immediate recovery!
		_ = startProc()
		rPost, err := sendSigned("chaos-post-heal-01", 3500)
		if err != nil || rPost.StatusCode != http.StatusOK {
			t.Fatalf("Post-chaos reboot recovery failed: err=%v resp=%v", err, rPost)
		}
		var out map[string]interface{}
		_ = json.NewDecoder(rPost.Body).Decode(&out)
		_ = rPost.Body.Close()

		t.Logf("✓ Subtest 4 PASS: Real Gateway SIGKILL mid-flight (ok=%d killed_inflight=%d) -> Container #2 rebooted cleanly & settled %v!",
			inFlightOK.Load(), inFlightDropped.Load(), out["transaction_id"])
	})
}

// BenchmarkDay36_ChaosOutboxRecoveryLatency measures how quickly OutboxRelay drains a 100-row
// surviving PENDING backlog immediately upon container restart after a crash.
func BenchmarkDay36_ChaosOutboxRecoveryLatency(b *testing.B) {
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		repo := outbox.NewMockRepository(5)
		pub := outbox.NewMockPublisher()
		for i := range 20 {
			_ = repo.InsertDirect(&outbox.OutboxRecord{
				ID:            fmt.Sprintf("b-obx-%d", i),
				AggregateType: outbox.AggregateTransaction,
				AggregateID:   "acct-bench-chaos",
				EventType:     streaming.TopicTxInitiated,
				Payload:       []byte(`{"tx_id":"bench","amount_cents":1000}`),
				Status:        outbox.StatusPending,
				CreatedAt:     time.Now().UTC(),
			})
		}
		relay, _ := outbox.NewOutboxRelay(repo, pub, outbox.RelayConfig{BatchSize: 50, MaxRetries: 5})
		_, _ = relay.ProcessBatch(ctx)
	}
}
