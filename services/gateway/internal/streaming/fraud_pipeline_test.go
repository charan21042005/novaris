// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2 / DAY 52 TESTS: Kafka Fraud Scoring Pipeline & Topic Routing Suite
// FILE: services/gateway/internal/streaming/fraud_pipeline_test.go
// PURPOSE: Verify Enriched -> Resilient HTTP ONNX+SHAP -> Canonical Decision Topics
//          (`fraud_cleared`, `fraud_reviews`, `declined`), Murmur2 PayerID Affinity,
//          Poison Pill DLQ Isolation, and Live HTTP Bridge End-to-End Flow
// ==============================================================================

package streaming

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
)

// TestKafkaFraudPipeline_RoutesVerdictsAndPreservesPayerFIFO tests the full Day 52 Go pipeline
// against a live HTTP test double mimicking Python `services/fraud-ml`'s ONNX+TreeSHAP verdicts.
func TestKafkaFraudPipeline_RoutesVerdictsAndPreservesPayerFIFO(t *testing.T) {
	// 1. Verify Phase 4 Fraud topics co-exist safely without mutating Phase 2's 8-topic contract:
	if len(GetStandardTopics(3, 1)) != 8 {
		t.Fatalf("expected 8 Phase 2 topics unchanged, got %d", len(GetStandardTopics(3, 1)))
	}
	if len(GetFraudDecisionTopics(3, 1)) != 3 {
		t.Fatalf("expected 3 Day 52 fraud decision topics, got %d", len(GetFraudDecisionTopics(3, 1)))
	}
	if len(GetAllPlatformTopics(3, 1)) != 11 {
		t.Fatalf("expected 11 combined platform topics, got %d", len(GetAllPlatformTopics(3, 1)))
	}

	// 2. Stand up loopback HTTP ML endpoint returning CLEARED / REVIEW / DECLINED based on features:
	mlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req resilience.FraudScoreRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		var score float64
		var decision resilience.FraudDecision
		switch {
		case req.AmountCents >= 900000 || req.Velocity5M >= 12:
			score = 94.75
			decision = resilience.DecisionDeclined
		case req.AmountCents >= 300000 || req.DeviceTrust == "untrusted":
			score = 78.40
			decision = resilience.DecisionReview
		default:
			score = 6.20
			decision = resilience.DecisionCleared
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resilience.FraudScoreResponse{
			TransactionID:      req.TransactionID,
			RiskScore:          score,
			Decision:           decision,
			FallbackUsed:       false,
			Source:             "ml-onnx-model+shap",
			ModelVersion:       "0.2.5-day52",
			InferenceMs:        0.28,
			ShapBaseValue:      -7.85,
			ExplanationSummary: "baseline=0.04%; top drivers: Amount_log1p, V14",
			ExplanationFactors: []resilience.ShapFactor{
				{
					Feature:               "V14",
					HumanLabel:            "Behavioral Velocity Anomaly (V14 PCA)",
					FeatureValue:          -5.2,
					ShapLogOdds:           3.1,
					ProbabilityDeltaPct:   38.5,
					AbsImportanceSharePct: 51.0,
					Direction:             "risk_increasing",
				},
			},
			ExplanationMs: 0.45,
		})
	}))
	defer mlServer.Close()

	httpCfg := resilience.DefaultHTTPFraudScoringConfig()
	httpCfg.BaseURL = mlServer.URL
	httpCfg.Timeout = 200 * time.Millisecond
	httpClient, err := resilience.NewHTTPFraudScoringClient(httpCfg)
	if err != nil {
		t.Fatalf("NewHTTPFraudScoringClient failed: %v", err)
	}
	defer httpClient.Close()

	breaker, err := resilience.NewCircuitBreaker(resilience.DefaultConfig("day52-pipeline-test"))
	if err != nil {
		t.Fatalf("NewCircuitBreaker failed: %v", err)
	}
	scorer, err := resilience.NewResilientFraudScorer(httpClient, breaker, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("NewResilientFraudScorer failed: %v", err)
	}

	mockProd := NewMockProducer()
	mockDLQ := NewMockDLQRouter()
	pipeline, err := NewKafkaFraudPipeline(scorer, mockProd, mockDLQ)
	if err != nil {
		t.Fatalf("NewKafkaFraudPipeline failed: %v", err)
	}

	ctx := context.Background()
	partitioner := NewPartitioner(StrategyMurmur2)

	// 3. Emit 3 enriched Kafka transactions + 1 malformed poison pill:
	inputs := []EnrichedTransactionEvent{
		{
			TransactionID: "tx-d52-cleared-01",
			PayerID:       "acct-alice-001",
			PayeeID:       "acct-merchant-88",
			AmountCents:   2450,
			Currency:      "USD",
			MerchantID:    "m-coffee",
			AccountSeq:    1,
			Features: FeatureVector{
				PayerTxCount5m:        1,
				PayerDistinctPayees1h: 1,
				DeviceTrustScore:      0.95,
				DeviceMatch:           true,
				FeatureStoreVersion:   FeatureStoreVersion1,
			},
		},
		{
			TransactionID: "tx-d52-review-02",
			PayerID:       "acct-alice-001", // Same payer -> MUST land on exact same Murmur2 partition!
			PayeeID:       "acct-exchange-77",
			AmountCents:   350000,
			Currency:      "USD",
			MerchantID:    "m-electronics",
			AccountSeq:    2,
			Features: FeatureVector{
				PayerTxCount5m:        4,
				PayerDistinctPayees1h: 3,
				DeviceTrustScore:      0.55,
				DeviceMatch:           false,
				FeatureStoreVersion:   FeatureStoreVersion1,
			},
		},
		{
			TransactionID: "tx-d52-declined-03",
			PayerID:       "acct-fraudster-999",
			PayeeID:       "acct-mule-001",
			AmountCents:   1250000,
			Currency:      "USD",
			MerchantID:    "m-wire",
			AccountSeq:    1,
			Features: FeatureVector{
				PayerTxCount5m:        16,
				PayerDistinctPayees1h: 9,
				DeviceTrustScore:      0.12,
				DeviceMatch:           false,
				FeatureStoreVersion:   FeatureStoreVersion1,
			},
		},
	}

	expectedTopics := []string{TopicTxFraudCleared, TopicTxFraudReviews, TopicTxDeclined}
	alicePartitions := make([]int, 0, 2)

	for idx, evt := range inputs {
		raw, _ := evt.ToJSON()
		msg := kafka.Message{
			Topic:     TopicTxEnriched,
			Partition: partitioner.RouteAccountKey(evt.PayerID, DefaultPartitionCount),
			Offset:    int64(idx),
			Key:       []byte(evt.PayerID),
			Value:     raw,
			Time:      time.Now().UTC(),
		}
		out, procErr := pipeline.ProcessMessage(ctx, msg)
		if procErr != nil {
			t.Fatalf("ProcessMessage[%d] failed: %v", idx, procErr)
		}
		if out.RoutedToDLQ {
			t.Fatalf("unexpected DLQ routing for valid event[%d]", idx)
		}
		if out.OutputTopic != expectedTopics[idx] {
			t.Fatalf("tx %s: expected topic %s, got %s", evt.TransactionID, expectedTopics[idx], out.OutputTopic)
		}
		if evt.PayerID == "acct-alice-001" {
			alicePartitions = append(alicePartitions, out.OutputPartition)
		}
	}

	// Verify per-account Murmur2 FIFO partition affinity across different decision topics!
	if alicePartitions[0] != alicePartitions[1] {
		t.Fatalf("expected acct-alice-001 Murmur2 partition affinity across cleared & review topics, got %v", alicePartitions)
	}

	// 4. Send malformed Poison Pill -> must quarantine into DLQ cleanly without returning error!
	poisonMsg := kafka.Message{
		Topic:     TopicTxEnriched,
		Partition: 0,
		Offset:    99,
		Key:       []byte("acct-poison-000"),
		Value:     []byte(`{"transaction_id":"tx-poison","amount_cents": NOT_VALID_JSON`),
	}
	poisonOut, poisonErr := pipeline.ProcessMessage(ctx, poisonMsg)
	if poisonErr != nil {
		t.Fatalf("expected nil consumer error on quarantined poison pill, got: %v", poisonErr)
	}
	if !poisonOut.RoutedToDLQ || poisonOut.OutputTopic != TopicTxDLQ {
		t.Fatalf("expected poison pill quarantined to %s, got %+v", TopicTxDLQ, poisonOut)
	}

	// 5. Verify pipeline statistics & downstream serialized records:
	stats := pipeline.Stats()
	if stats.TotalConsumed != 4 || stats.TotalCleared != 1 || stats.TotalReview != 1 || stats.TotalDeclined != 1 || stats.TotalDLQ != 1 {
		t.Fatalf("unexpected pipeline stats: %+v", stats)
	}
	rawMsgs := mockProd.GetRawMessages()
	if len(rawMsgs) != 3 {
		t.Fatalf("expected 3 scored Kafka messages written to decision topics, got %d", len(rawMsgs))
	}
	lastScored, err := ParseFraudScoredEvent(rawMsgs[2].Value)
	if err != nil {
		t.Fatalf("ParseFraudScoredEvent failed: %v", err)
	}
	if lastScored.Decision != resilience.DecisionDeclined || len(lastScored.ExplanationFactors) == 0 {
		t.Fatalf("expected parsed DECLINED event with SHAP drivers, got %+v", lastScored)
	}
}
