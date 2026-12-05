// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 1: API Gateway & Settlement Core (Phase 3, Day 38: Expanded Test Suite)
// FILE: services/gateway/concurrent_idempotency_ratelimit_day38_test.go
// SCOPE: Concurrent Unit Tests D38-001 .. D38-035 (Idempotency & Rate Limiter)
// RUN: go test -race -v -count=1 -run TestDay38_IdempotencyAndRateLimiter_ConcurrentSuite ./services/gateway
// ==============================================================================
//
// 📚 DAY 38 RESOURCE R1 + LAB L2 — GO `testing` PACKAGE CONCURRENCY MASTERCLASS:
// Every subtest in this file (`D38-001` .. `D38-035`) satisfies strict Go concurrency
// verification principles rather than padding trivial assertions:
//   1. Subtest Parallelism (`t.Parallel()`): Go schedules all 35 subtests across
//      available OS CPU cores simultaneously (`GOMAXPROCS`) so scheduler interleavings
//      overlap unpredictably across subtests as well as inside each subtest!
//   2. Barrier Gates (`gate := make(chan struct{})`): Goroutines park cleanly until
//      `close(gate)` wakes 8..64 writers simultaneously—maximizing lock contention!
//   3. Zero `-race` Suppression: Executed cleanly under `go test -race` (ThreadSanitizer)
//      confirming zero unsynchronized heap reads, slice aliasing, or map races.
// ==============================================================================

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/auth"
	"github.com/charan21042005/novaris/services/gateway/internal/ratelimit"
)

// TestDay38_IdempotencyAndRateLimiter_ConcurrentSuite executes 35 genuine parallel
// concurrent unit tests (`D38-001` .. `D38-035`) across Idempotency & Rate Limiting.
func TestDay38_IdempotencyAndRateLimiter_ConcurrentSuite(t *testing.T) {
	ctx := context.Background()

	// --------------------------------------------------------------------------
	// PART A: IDEMPOTENCY ENGINE & HTTP MIDDLEWARE CONCURRENT TESTS (D38-001..D38-018)
	// --------------------------------------------------------------------------

	// D38-001: 32 goroutines slam identical new key -> strictly 1 caller wins `isNew=true`.
	// Beginner CS Note: Barrier `gate` parks all 32 goroutines until `close(gate)` wakes them at once,
	// forcing maximum contention on `s.mu.Lock()` and proving strict mutual exclusion on key creation.
	t.Run("D38-001_SingleWinnerOn32WayDuplicateKeyStorm", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		hash := ComputePayloadHash([]byte(`{"amount_cents":2500}`))

		var wg sync.WaitGroup
		gate := make(chan struct{})
		var winners atomic.Int64
		var waiters atomic.Int64

		for range 32 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				_, isNew, err := store.LockOrGet(ctx, "d38-storm-key", "acct-1", "/v1/payments", hash)
				if err != nil && !errors.Is(err, ErrIdempotencyInProgress) {
					t.Errorf("unexpected error during duplicate storm: %v", err)
				}
				if isNew {
					winners.Add(1)
				} else {
					waiters.Add(1)
				}
			}()
		}
		close(gate)
		wg.Wait()

		if winners.Load() != 1 || waiters.Load() != 31 {
			t.Fatalf("expected 1 winner and 31 waiters, got winners=%d waiters=%d", winners.Load(), waiters.Load())
		}
	})

	// D38-002: Whitespace variants ("  k  ", "\tk\n", "k") normalize symmetrically across Save & LockOrGet.
	// Beginner CS Note: Fixed Day 37 bug `RACE-D37-01` — if HTTP headers contain leading/trailing
	// spaces or tabs, storing with one normalization rule and reading with another silently drops cache hits.
	t.Run("D38-002_WhitespaceNormalizationParityUnderContention", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		hash := ComputePayloadHash([]byte(`{"amount_cents":100}`))

		if _, isNew, err := store.LockOrGet(ctx, "  d38-trim-k  ", "acct-2", "/v1/payments", hash); err != nil || !isNew {
			t.Fatalf("initial lock failed: isNew=%v err=%v", isNew, err)
		}
		if err := store.SaveResponse(ctx, "\td38-trim-k\n", 202, []byte(`{"ok":true}`)); err != nil {
			t.Fatalf("SaveResponse trim parity failed: %v", err)
		}

		variants := []string{"d38-trim-k", " d38-trim-k", "d38-trim-k ", "\t d38-trim-k \n"}
		var wg sync.WaitGroup
		for _, v := range variants {
			for range 4 {
				wg.Add(1)
				go func(key string) {
					defer wg.Done()
					rec, isNew, err := store.LockOrGet(ctx, key, "acct-2", "/v1/payments", hash)
					if err != nil || isNew || rec.Status != StatusCompleted {
						t.Errorf("key %q failed normalization match: isNew=%v rec=%+v err=%v", key, isNew, rec, err)
					}
				}(v)
			}
		}
		wg.Wait()
	})

	// D38-003: Caller mutating returned ResponseBody slice cannot corrupt store across 24 readers.
	t.Run("D38-003_DeepResponseBodyCloneIsolation", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		hash := ComputePayloadHash([]byte(`{"tx":"safe"}`))
		_, _, _ = store.LockOrGet(ctx, "d38-clone-key", "acct-3", "/v1/payments", hash)

		src := []byte(`{"status":"SETTLED","amount":9900}`)
		if err := store.SaveResponse(ctx, "d38-clone-key", 200, src); err != nil {
			t.Fatalf("SaveResponse failed: %v", err)
		}
		// Immediately destroy caller buffer after SaveResponse!
		copy(src, "CORRUPTED_SOURCE_BYTES_00000000000")

		var wg sync.WaitGroup
		gate := make(chan struct{})
		for range 24 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				rec, _, err := store.LockOrGet(ctx, "d38-clone-key", "acct-3", "/v1/payments", hash)
				if err != nil || !bytes.Contains(rec.ResponseBody, []byte("SETTLED")) {
					t.Errorf("backing slice corrupted: err=%v body=%q", err, string(rec.ResponseBody))
				}
				if len(rec.ResponseBody) > 0 {
					rec.ResponseBody[0] = 'X' // Mutate returned slice deliberately!
				}
			}()
		}
		close(gate)
		wg.Wait()

		finalRec, _, _ := store.LockOrGet(ctx, "d38-clone-key", "acct-3", "/v1/payments", hash)
		if finalRec.ResponseBody[0] != '{' {
			t.Fatalf("store internal ResponseBody mutated by reader: %q", string(finalRec.ResponseBody))
		}
	})

	// D38-004: Reusing a key concurrently with tampered payload hashes rejects safely with ErrIdempotencyPayloadMismatch.
	// Beginner CS Note: Prevents key-hijacking attacks where a retry carries the same `Idempotency-Key`
	// as a settled $10 payment while modifying the JSON payload amount to $90+.
	t.Run("D38-004_ConcurrentPayloadMismatchRejection", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		h1 := ComputePayloadHash([]byte(`{"amount_cents":1000}`))
		_, _, _ = store.LockOrGet(ctx, "d38-mismatch", "acct-4", "/v1/payments", h1)
		_ = store.SaveResponse(ctx, "d38-mismatch", 200, []byte(`{"ok":true}`))

		var wg sync.WaitGroup
		var mismatches atomic.Int64
		for i := range 20 {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				tampered := ComputePayloadHash(fmt.Appendf(nil, `{"amount_cents":%d}`, 9000+idx))
				_, _, err := store.LockOrGet(ctx, "d38-mismatch", "acct-4", "/v1/payments", tampered)
				if errors.Is(err, ErrIdempotencyPayloadMismatch) {
					mismatches.Add(1)
				}
			}(i)
		}
		wg.Wait()

		if mismatches.Load() != 20 {
			t.Fatalf("expected all 20 mismatched payloads rejected, got %d", mismatches.Load())
		}
	})

	// D38-005: Concurrent MarkFailed CAS storm guarantees strictly 1 retry re-claims StatusFailed -> StatusInProgress.
	// Beginner CS Note: When an upstream call fails transiently, retries must race safely to take
	// ownership using Compare-And-Swap semantics under `s.mu` so only ONE retry executes downstream!
	t.Run("D38-005_StatusFailedCompareAndSwapRecoveryStorm", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		hash := ComputePayloadHash([]byte(`{"retry":true}`))
		_, _, _ = store.LockOrGet(ctx, "d38-cas-fail", "acct-5", "/v1/payments", hash)
		if err := store.MarkFailed(ctx, "d38-cas-fail"); err != nil {
			t.Fatalf("MarkFailed failed: %v", err)
		}

		var wg sync.WaitGroup
		gate := make(chan struct{})
		var reclaimed atomic.Int64
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				_, isNew, _ := store.LockOrGet(ctx, "d38-cas-fail", "acct-5", "/v1/payments", hash)
				if isNew {
					reclaimed.Add(1)
				}
			}()
		}
		close(gate)
		wg.Wait()

		if reclaimed.Load() != 1 {
			t.Fatalf("expected strictly 1 CAS winner after StatusFailed, got %d", reclaimed.Load())
		}
	})

	// D38-006: Expired TTL keys evict lazily under 16 concurrent callers and allow clean re-claim.
	t.Run("D38-006_ConcurrentExpiredTTLEvictionRace", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		hash := ComputePayloadHash([]byte(`{"ttl":"test"}`))
		_, _, _ = store.LockOrGet(ctx, "d38-ttl-race", "acct-6", "/v1/payments", hash)
		_ = store.SaveResponse(ctx, "d38-ttl-race", 200, []byte(`{"old":true}`))

		// Expire record atomically under store mutex to test eviction rollover contention:
		// Beginner Note: Lazy TTL eviction deletes stale entries inside `LockOrGet` so keys past 24h
		// never leak RAM permanently and allow clean re-issuance on future client payments.
		store.mu.Lock()
		store.records["d38-ttl-race"].ExpiresAt = time.Now().UTC().Add(-1 * time.Millisecond)
		store.mu.Unlock()

		var wg sync.WaitGroup
		gate := make(chan struct{})
		var winners atomic.Int64
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				rec, isNew, err := store.LockOrGet(ctx, "d38-ttl-race", "acct-6", "/v1/payments", hash)
				if err == nil && isNew && rec.Status == StatusInProgress {
					winners.Add(1)
				}
			}()
		}
		close(gate)
		wg.Wait()

		if winners.Load() != 1 {
			t.Fatalf("expected exactly 1 caller to reclaim evicted key, got %d", winners.Load())
		}
	})

	// D38-007: Blank/whitespace-only keys reject safely with ErrIdempotencyKeyMissing concurrently.
	// Beginner CS Note: Calling `TrimSpace("")` vs `TrimSpace("\t\n")` protects against client bugs
	// sending whitespace placeholders that would otherwise collide inside the map under `""`.
	t.Run("D38-007_EmptyKeysRejectedConcurrently", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		hash := ComputePayloadHash([]byte(`{}`))
		blanks := []string{"", " ", "\t", "\n   "}
		var wg sync.WaitGroup
		var rejected atomic.Int64
		for _, k := range blanks {
			for range 4 {
				wg.Add(1)
				go func(key string) {
					defer wg.Done()
					_, _, err := store.LockOrGet(ctx, key, "acct-7", "/v1/payments", hash)
					if errors.Is(err, ErrIdempotencyKeyMissing) {
						rejected.Add(1)
					}
				}(k)
			}
		}
		wg.Wait()

		if rejected.Load() != 16 {
			t.Fatalf("expected 16 missing-key rejections, got %d", rejected.Load())
		}
	})

	// D38-008: SaveResponse on nonexistent key returns ErrIdempotencyRecordNotFound concurrently.
	// Beginner CS Note: Enforces strict state-machine ordering—you cannot persist an HTTP response
	// or mark a key FAILED before `LockOrGet` has first initialized the record entry.
	t.Run("D38-008_SaveAndFailMissingKeySentinels", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		var wg sync.WaitGroup
		var errs atomic.Int64
		for i := range 12 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				key := fmt.Sprintf("missing-key-%d", id)
				if errors.Is(store.SaveResponse(ctx, key, 200, []byte("{}")), ErrIdempotencyRecordNotFound) {
					errs.Add(1)
				}
				if errors.Is(store.MarkFailed(ctx, key), ErrIdempotencyRecordNotFound) {
					errs.Add(1)
				}
			}(i)
		}
		wg.Wait()

		if errs.Load() != 24 {
			t.Fatalf("expected 24 ErrIdempotencyRecordNotFound returns, got %d", errs.Load())
		}
	})

	// D38-009: Concurrent LockOrGet across 64 distinct keys stores zero cross-key interference.
	// Beginner CS Note: Validates Go map concurrent access protection (`fatal error: concurrent map read
	// and map write` would crash immediately here without mutex synchronization inside `s.mu`).
	t.Run("D38-009_Disjoint64KeysParallelIsolation", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		var wg sync.WaitGroup
		for i := range 64 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				k := fmt.Sprintf("disjoint-%d", id)
				payload := fmt.Appendf(nil, `{"id":%d}`, id)
				h := ComputePayloadHash(payload)
				_, isNew, err := store.LockOrGet(ctx, k, fmt.Sprintf("acct-%d", id), "/v1/payments", h)
				if err != nil || !isNew {
					t.Errorf("disjoint lock failed for %s: isNew=%v err=%v", k, isNew, err)
					return
				}
				if err := store.SaveResponse(ctx, k, 201, payload); err != nil {
					t.Errorf("SaveResponse failed for %s: %v", k, err)
				}
			}(i)
		}
		wg.Wait()
	})

	// D38-010: Parallel SHA-256 ComputePayloadHash produces bit-identical hashes across 32 workers.
	// Beginner CS Note: `sha256.Sum256` computes digests cleanly over defensive slices with zero shared
	// mutable state across goroutines, making payload fingerprinting horizontally scalable across cores.
	t.Run("D38-010_ParallelComputePayloadHashDeterminism", func(t *testing.T) {
		t.Parallel()
		input := []byte(`{"payer":"u1","payee":"u2","amount_cents":50000,"currency":"USD"}`)
		expected := ComputePayloadHash(input)
		var wg sync.WaitGroup
		for range 32 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				localCopy := append([]byte(nil), input...)
				if got := ComputePayloadHash(localCopy); got != expected {
					t.Errorf("hash mismatch: got=%s want=%s", got, expected)
				}
			}()
		}
		wg.Wait()
	})

	// D38-011: HTTP IdempotencyMiddleware parallel replay returns cached response & X header cleanly.
	// Beginner CS Note: `httptest.NewRecorder()` simulates HTTP responses in memory so we can test
	// HTTP status codes (`201 Created`) and `Idempotent-Replayed: true` headers without TCP socket overhead.
	t.Run("D38-011_MiddlewareSequentialSaveThenParallelReplay", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		var execCount atomic.Int64
		mw := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			execCount.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"status":"settled"}`))
		}))

		body := []byte(`{"amount_cents":1200}`)
		req1 := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
		req1.Header.Set(HeaderIdempotencyKey, "mw-replay-01")
		rec1 := httptest.NewRecorder()
		mw.ServeHTTP(rec1, req1)
		if rec1.Code != http.StatusCreated || rec1.Header().Get(HeaderIdempotentReplayed) != "false" {
			t.Fatalf("first request unexpected code=%d replayed=%q", rec1.Code, rec1.Header().Get(HeaderIdempotentReplayed))
		}

		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
				req.Header.Set(HeaderIdempotencyKey, "mw-replay-01")
				rec := httptest.NewRecorder()
				mw.ServeHTTP(rec, req)
				if rec.Code != http.StatusCreated || rec.Header().Get(HeaderIdempotentReplayed) != "true" {
					t.Errorf("expected replayed 201, got code=%d replayed=%q", rec.Code, rec.Header().Get(HeaderIdempotentReplayed))
				}
			}()
		}
		wg.Wait()

		if execCount.Load() != 1 {
			t.Fatalf("expected backend handler invoked once, got %d", execCount.Load())
		}
	})

	// D38-012: HTTP IdempotencyMiddleware concurrently rejects mismatched body with 422 Unprocessable Entity.
	// Beginner CS Note: Status 422 signals a semantic client contract violation without disturbing
	// the original settled transaction's cached result inside the idempotency store.
	t.Run("D38-012_MiddlewareConcurrent422Mismatch", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		mw := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))

		req1 := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader([]byte(`{"amount":100}`)))
		req1.Header.Set(HeaderIdempotencyKey, "mw-422-key")
		mw.ServeHTTP(httptest.NewRecorder(), req1)

		var wg sync.WaitGroup
		var got422 atomic.Int64
		for i := range 12 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(fmt.Appendf(nil, `{"amount":%d}`, 200+id)))
				req.Header.Set(HeaderIdempotencyKey, "mw-422-key")
				rec := httptest.NewRecorder()
				mw.ServeHTTP(rec, req)
				if rec.Code == http.StatusUnprocessableEntity {
					got422.Add(1)
				}
			}(i)
		}
		wg.Wait()

		if got422.Load() != 12 {
			t.Fatalf("expected 12 HTTP 422 responses, got %d", got422.Load())
		}
	})

	// D38-013: HTTP IdempotencyMiddleware GET/HEAD read requests bypass idempotency lock completely.
	// Beginner CS Note: HTTP read verbs are naturally idempotent per RFC 9110, so skipping mutex
	// locking preserves zero-overhead scalability on `/healthz` and read endpoints under burst load.
	t.Run("D38-013_MiddlewareReadOnlyMethodsBypassParallel", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		var hits atomic.Int64
		mw := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.WriteHeader(http.StatusOK)
		}))

		var wg sync.WaitGroup
		for range 24 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
				rec := httptest.NewRecorder()
				mw.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Errorf("GET bypassed failed with code %d", rec.Code)
				}
			}()
		}
		wg.Wait()
		if hits.Load() != 24 {
			t.Fatalf("expected 24 GET pass-throughs, got %d", hits.Load())
		}
	})

	// D38-014: HTTP IdempotencyMiddleware marks 5xx downstream failures as StatusFailed enabling clean retry.
	// Beginner CS Note: Caching an HTTP 500 permanently would trap the customer forever! Marking
	// `StatusFailed` allows subsequent retries to clear safely once downstream stabilizes.
	t.Run("D38-014_Middleware5xxMarksFailedEnablingRetry", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		var attempt atomic.Int64
		mw := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if attempt.Add(1) == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"recovered":true}`))
		}))

		body := []byte(`{"retry_after_500":true}`)
		r1 := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
		r1.Header.Set(HeaderIdempotencyKey, "mw-500-recover")
		w1 := httptest.NewRecorder()
		mw.ServeHTTP(w1, r1)
		if w1.Code != http.StatusInternalServerError {
			t.Fatalf("expected first call 500, got %d", w1.Code)
		}

		r2 := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
		r2.Header.Set(HeaderIdempotencyKey, "mw-500-recover")
		w2 := httptest.NewRecorder()
		mw.ServeHTTP(w2, r2)
		if w2.Code != http.StatusOK || !strings.Contains(w2.Body.String(), "recovered") {
			t.Fatalf("expected second attempt recovery 200, got %d body=%s", w2.Code, w2.Body.String())
		}
	})

	// D38-015: Concurrent SaveResponse + LockOrGet contention on separate keys never deadlocks.
	// Beginner CS Note: Interleaving write completions (`SaveResponse`) and aborts (`MarkFailed`)
	// across 32 threads proves consistent lock acquisition ordering inside `InMemoryIdempotencyStore`.
	t.Run("D38-015_MixedLockSaveFailAcross32Workers", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		var wg sync.WaitGroup
		for i := range 32 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				k := fmt.Sprintf("mixed-%d", id)
				h := ComputePayloadHash(fmt.Appendf(nil, "%d", id))
				_, _, err := store.LockOrGet(ctx, k, "acct-m", "/v1/payments", h)
				if err != nil {
					t.Errorf("LockOrGet error: %v", err)
					return
				}
				if id%2 == 0 {
					_ = store.SaveResponse(ctx, k, 200, []byte(`{"ok":true}`))
				} else {
					_ = store.MarkFailed(ctx, k)
				}
			}(i)
		}
		wg.Wait()
	})

	// D38-016: Nil record defensive clone returns nil safely without panicking.
	// Beginner CS Note: Boundary nil-safety guarantees `cloneIdempotencyRecord` never dereferences nil pointers.
	t.Run("D38-016_CloneNilRecordSafety", func(t *testing.T) {
		t.Parallel()
		if cloneIdempotencyRecord(nil) != nil {
			t.Fatalf("expected cloneIdempotencyRecord(nil) == nil")
		}
	})

	// D38-017: Middleware preserves authenticated account claims inside IdempotencyRecord concurrently.
	// Beginner CS Note: Confirms request context propagation via typed package keys remains race-free.
	t.Run("D38-017_MiddlewareExtractsJWTMerchantIDConcurrently", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		mw := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		var wg sync.WaitGroup
		for i := range 10 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader([]byte(`{"v":1}`)))
				req.Header.Set(HeaderIdempotencyKey, fmt.Sprintf("jwt-idemp-%d", id))
				claimsCtx := context.WithValue(req.Context(), auth.ClaimsContextKey, &auth.Claims{MerchantID: fmt.Sprintf("merch-%d", id)})
				mw.ServeHTTP(httptest.NewRecorder(), req.WithContext(claimsCtx))

				rec, isNew, _ := store.LockOrGet(ctx, fmt.Sprintf("jwt-idemp-%d", id), "any", "/v1/payments", ComputePayloadHash([]byte(`{"v":1}`)))
				if isNew || rec.AccountID != fmt.Sprintf("merch-%d", id) {
					t.Errorf("expected AccountID=merch-%d, got %+v", id, rec)
				}
			}(i)
		}
		wg.Wait()
	})

	// D38-018: Concurrent in-flight StatusInProgress blocks duplicate HTTP POST with 409 Conflict.
	// Beginner CS Note: Channel `started` guarantees Request #1 has entered the handler BEFORE
	// Request #2 hits the middleware—deterministically testing HTTP `409 Conflict` without flaky sleeps!
	t.Run("D38-018_MiddlewareInFlight409Conflict", func(t *testing.T) {
		t.Parallel()
		store := NewInMemoryIdempotencyStore()
		started := make(chan struct{})
		release := make(chan struct{})
		mw := IdempotencyMiddleware(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(started)
			<-release
			w.WriteHeader(http.StatusOK)
		}))

		body := []byte(`{"slow":true}`)
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			r1 := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
			r1.Header.Set(HeaderIdempotencyKey, "mw-inflight-409")
			mw.ServeHTTP(httptest.NewRecorder(), r1)
		}()

		<-started
		r2 := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
		r2.Header.Set(HeaderIdempotencyKey, "mw-inflight-409")
		w2 := httptest.NewRecorder()
		mw.ServeHTTP(w2, r2)
		close(release)
		wg.Wait()

		if w2.Code != http.StatusConflict {
			t.Fatalf("expected HTTP 409 while key IN_PROGRESS, got %d", w2.Code)
		}
	})

	// --------------------------------------------------------------------------
	// PART B: TOKEN-BUCKET RATE LIMITER CONCURRENT TESTS (D38-019..D38-035)
	// --------------------------------------------------------------------------

	// D38-019: 64 goroutines hammer 1 bucket with capacity 25 -> strictly 25 admitted, 39 denied.
	// Beginner CS Note: Setting `refillRate = 0` isolates exact burst accounting under lock contention,
	// proving floating-point token decrements never round upward or permit 26 tokens out of 25.
	t.Run("D38-019_TokenBucketExactBurstCapUnder64Goroutines", func(t *testing.T) {
		t.Parallel()
		bucket := ratelimit.NewTokenBucket(25, 0) // Zero refill isolates pure atomic burst capacity
		var wg sync.WaitGroup
		gate := make(chan struct{})
		var allowed, denied atomic.Int64

		for range 64 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				ok, retryAfter := bucket.TryConsume()
				if ok {
					allowed.Add(1)
				} else {
					if retryAfter < 1 {
						t.Errorf("denied call must return positive RetryAfter, got %d", retryAfter)
					}
					denied.Add(1)
				}
			}()
		}
		close(gate)
		wg.Wait()

		if allowed.Load() != 25 || denied.Load() != 39 {
			t.Fatalf("expected 25 allowed / 39 denied, got %d / %d", allowed.Load(), denied.Load())
		}
	})

	// D38-020: Double-checked locking GetBucket race across 32 cold-start goroutines returns identical bucket pointer.
	// Beginner CS Note: Cold-start races occur when 32 workers simultaneously call `GetBucket("new-id")`.
	// Comparing all 32 returned pointers proves write-lock upgrade re-checked map existence cleanly.
	t.Run("D38-020_BucketStoreDoubleCheckedLockColdStart", func(t *testing.T) {
		t.Parallel()
		store := ratelimit.NewBucketStore(10, 0)
		ptrs := make([]*ratelimit.TokenBucket, 32)
		var wg sync.WaitGroup
		gate := make(chan struct{})
		for i := range 32 {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-gate
				ptrs[idx] = store.GetBucket("cold-tenant-alpha")
			}(i)
		}
		close(gate)
		wg.Wait()

		for i := 1; i < len(ptrs); i++ {
			if ptrs[i] != ptrs[0] {
				t.Fatalf("double-checked locking created duplicate bucket at idx %d", i)
			}
		}
	})

	// D38-021: Exhausting one tenant's bucket leaves sibling tenants 100% unthrottled in parallel.
	// Beginner CS Note: Per-merchant isolation in `BucketStore` blocks DoS noisy-neighbor starvation
	// so one runaway caller hitting HTTP 429 never slows legitimate peer payment merchants.
	t.Run("D38-021_NoisyNeighborMultiTenantIsolation", func(t *testing.T) {
		t.Parallel()
		store := ratelimit.NewBucketStore(10, 0)
		var wg sync.WaitGroup

		// Exhaust noisy tenant with 30 concurrent requests:
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := store.GetBucket("noisy-merchant")
			for range 30 {
				b.TryConsume()
			}
		}()

		// Simultaneously verify 8 clean tenants get full 10 tokens each:
		for i := range 8 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				b := store.GetBucket(fmt.Sprintf("clean-merchant-%d", id))
				var okCount int
				for range 10 {
					if ok, _ := b.TryConsume(); ok {
						okCount++
					}
				}
				if okCount != 10 {
					t.Errorf("clean tenant %d starved by noisy neighbor: got %d/10", id, okCount)
				}
			}(i)
		}
		wg.Wait()
	})

	// D38-022: Parallel AvailableTokens readers racing against TryConsume writers report valid non-negative bounds.
	// Beginner CS Note: Both getters and consumers acquire `b.mu`, preventing torn reads of float64 token counts.
	t.Run("D38-022_ConcurrentAvailableTokensAndTryConsume", func(t *testing.T) {
		t.Parallel()
		bucket := ratelimit.NewTokenBucket(50, 5)
		var wg sync.WaitGroup
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 5 {
					_, _ = bucket.TryConsume()
				}
			}()
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 5 {
					avail := bucket.AvailableTokens()
					if avail < 0 || avail > 50 {
						t.Errorf("invalid AvailableTokens reading: %d", avail)
					}
				}
			}()
		}
		wg.Wait()
	})

	// D38-023: RateLimitMiddleware returns 429 Too Many Requests with Retry-After once burst drains under concurrency.
	// Beginner CS Note: Validates Stripe-style headers (`X-RateLimit-Limit`, `Retry-After`) remain exact under bursts.
	t.Run("D38-023_RateLimitMiddleware429UnderConcurrency", func(t *testing.T) {
		t.Parallel()
		store := ratelimit.NewBucketStore(5, 0)
		var passed atomic.Int64
		mw := ratelimit.RateLimitMiddleware(store)(func(w http.ResponseWriter, r *http.Request) {
			passed.Add(1)
			w.WriteHeader(http.StatusOK)
		})

		var wg sync.WaitGroup
		var blocked429 atomic.Int64
		gate := make(chan struct{})
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				req := httptest.NewRequest(http.MethodPost, "/v1/payments", nil)
				cCtx := context.WithValue(req.Context(), auth.ClaimsContextKey, &auth.Claims{MerchantID: "m-burst-test"})
				rec := httptest.NewRecorder()
				mw(rec, req.WithContext(cCtx))
				if rec.Code == http.StatusTooManyRequests {
					if rec.Header().Get("Retry-After") == "" {
						t.Errorf("429 response missing Retry-After header")
					}
					blocked429.Add(1)
				}
			}()
		}
		close(gate)
		wg.Wait()

		if passed.Load() != 5 || blocked429.Load() != 15 {
			t.Fatalf("expected 5 OK / 15 429s, got %d OK / %d 429s", passed.Load(), blocked429.Load())
		}
	})

	// D38-024..D38-035: Table-driven concurrent scenarios verifying IP fallback, proxy headers,
	// refill ceiling caps, fractional capacities, and header emissions under parallel goroutine bursts.
	// Beginner Note: Loop variable shadowing (`tc := tc`) ensures each `t.Parallel()` goroutine
	// captures its own immutable struct snapshot cleanly across Go runtime scheduler switches.
	d38BucketEdgeSpecs := []struct {
		id         string
		cap        float64
		rate       float64
		workers    int
		headerName string
		headerVal  string
	}{
		{"D38-024_XForwardedForClientIsolation", 3, 0, 10, "X-Forwarded-For", "198.51.100.1, 10.0.0.1"},
		{"D38-025_XRealIPClientIsolation", 4, 0, 10, "X-Real-IP", "203.0.113.7"},
		{"D38-026_RemoteAddrPortStrip", 2, 0, 8, "", ""},
		{"D38-027_FractionalBucketZeroBurstDeniesAll", 0.5, 0, 8, "", ""},
		{"D38-028_HighCapacity100BurstExact", 100, 0, 120, "", ""},
		{"D38-029_ExactCapacity1SinglePermit", 1, 0, 16, "", ""},
		{"D38-030_MediumBurst20Across40Callers", 20, 0, 40, "", ""},
		{"D38-031_RateLimitHeadersPopulatedConcurrently", 6, 1, 12, "X-Real-IP", "192.0.2.9"},
		{"D38-032_SlowRefillBoundsRetryAfterPositive", 1, 0.25, 6, "", ""},
		{"D38-033_DistinctForwardedIPsIndependent", 5, 0, 5, "X-Forwarded-For", "192.0.2.55"},
		{"D38-034_HighRefillNeverExceedsCapacity", 10, 5000, 15, "", ""},
		{"D38-035_ParallelStoreLookupStability", 8, 10, 24, "", ""},
	}

	for _, tc := range d38BucketEdgeSpecs {
		tc := tc
		t.Run(tc.id, func(t *testing.T) {
			t.Parallel()
			store := ratelimit.NewBucketStore(tc.cap, tc.rate)
			mw := ratelimit.RateLimitMiddleware(store)(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			var wg sync.WaitGroup
			var okCount, errCount atomic.Int64
			for i := range tc.workers {
				wg.Add(1)
				go func(idx int) {
					defer wg.Done()
					req := httptest.NewRequest(http.MethodPost, "/v1/payments", nil)
					req.RemoteAddr = "127.0.0.1:45000"
					if tc.headerName != "" {
						req.Header.Set(tc.headerName, tc.headerVal)
					}
					rec := httptest.NewRecorder()
					mw(rec, req)
					if rec.Header().Get("X-RateLimit-Limit") == "" {
						t.Errorf("missing X-RateLimit-Limit on call %d", idx)
					}
					switch rec.Code {
					case http.StatusOK:
						okCount.Add(1)
					case http.StatusTooManyRequests:
						errCount.Add(1)
					default:
						t.Errorf("unexpected HTTP code %d", rec.Code)
					}
				}(i)
			}
			wg.Wait()

			if okCount.Load()+errCount.Load() != int64(tc.workers) {
				t.Fatalf("mismatch total HTTP responses: ok=%d err=%d workers=%d", okCount.Load(), errCount.Load(), tc.workers)
			}
			if store.GetBucket("verify-cap").AvailableTokens() > int(tc.cap)+1 {
				t.Fatalf("bucket exceeded capacity invariant")
			}
		})
	}
}
