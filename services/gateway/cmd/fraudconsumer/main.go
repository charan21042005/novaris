// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 2 / PHASE 4 WORKER: Live Kafka Fraud Scoring Consumer Daemon (`Day 52`)
// FILE: services/gateway/cmd/fraudconsumer/main.go
// PURPOSE: Consume `novaris.tx.enriched` via `segmentio/kafka-go`, Score Live Against
//          Python `services/fraud-ml` Over Keep-Alive HTTP Behind Day 32 CircuitBreaker,
//          Publish Verdicts to `fraud_cleared` / `fraud_reviews` / `declined` (+ DLQ)
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE OVERVIEW ("HOW A KAFKA ML WORKER RUNS IN PRODUCTION"):
//
// Why does NOVARIS run `fraudconsumer` as a dedicated Go binary rather than embedding
// Kafka consumers inside Python Uvicorn workers?
//   1. Non-Blocking Consumer Group Protocol (`segmentio/kafka-go`):
//      Kafka continuously trades `JoinGroup` / `SyncGroup` / `Heartbeat` RPCs with the
//      broker coordinator. Go handles thousands of lightweight goroutines cleanly with
//      deterministic memory bounds and zero Python GIL pauses during partition rebalances.
//   2. Persistent Keep-Alive Connection Pooling + Socket Warmup:
//      Before polling partition 0 of `novaris.tx.enriched`, this daemon runs `/ready`
//      + `Warmup(3)` against `services/fraud-ml` so persistent TCP sockets stay warm in
//      `http.Transport.idleConn`, shrinking scoring RTT from >10ms cold down to ~1.5ms!
//   3. Strict Manual Offset Commits (`CommitInterval: 0`):
//      Offsets are ONLY committed back to Kafka AFTER downstream verdict emission
//      (`fraud_cleared` / `fraud_reviews` / `declined` or `dlq`) receives Leader ACK,
//      preventing silent payment drops even across `SIGKILL` process crashes.
// ==============================================================================

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/resilience"
	"github.com/charan21042005/novaris/services/gateway/internal/streaming"
)

func main() {
	defaultBrokers := strings.Join(streaming.LoadConfigFromEnv().Brokers, ",")
	brokersFlag := flag.String("brokers", defaultBrokers, "Comma-separated Kafka bootstrap brokers")
	groupFlag := flag.String("group", streaming.FraudConsumerGroupID, "Kafka consumer group ID")
	topicFlag := flag.String("topic", streaming.TopicTxEnriched, "Input enriched transactions topic")
	mlURLFlag := flag.String("ml-url", resilience.LoadHTTPFraudScoringConfigFromEnv().BaseURL, "Python FastAPI fraud-ml base URL")
	timeoutFlag := flag.Duration("sla-timeout", 15*time.Millisecond, "Per-call ML scoring timeout inside CircuitBreaker")
	flag.Parse()

	log.Printf("[NOVARIS FraudConsumer] Booting Day 52 Kafka Worker (brokers=%s group=%s topic=%s ml=%s)",
		*brokersFlag, *groupFlag, *topicFlag, *mlURLFlag)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	brokers := splitNonEmpty(*brokersFlag)

	// 1. Ensure canonical Kafka topics exist (non-fatal if auto-creation disabled / deferred):
	kafkaCfg := streaming.LoadConfigFromEnv()
	kafkaCfg.Brokers = brokers
	admin := streaming.NewAdminClient(kafkaCfg)
	ensureCtx, ensureCancel := context.WithTimeout(ctx, 5*time.Second)
	if report, err := admin.EnsureTopics(ensureCtx, streaming.GetAllPlatformTopics(kafkaCfg.DefaultPartitions, kafkaCfg.DefaultReplicationFactor)); err != nil {
		log.Printf("[NOVARIS FraudConsumer] WARN topic provisioning skipped/deferred: %v", err)
	} else {
		log.Printf("[NOVARIS FraudConsumer] Topics ready: requested=%d created=%d existing=%d",
			report.TotalRequested, report.CreatedCount, report.ExistingCount)
	}
	ensureCancel()

	// 2. Connect persistent HTTP keep-alive bridge to Python `services/fraud-ml` and warm TCP sockets:
	httpCfg := resilience.DefaultHTTPFraudScoringConfig()
	httpCfg.BaseURL = *mlURLFlag
	httpCfg.Timeout = *timeoutFlag + 10*time.Millisecond
	httpClient, err := resilience.NewHTTPFraudScoringClient(httpCfg)
	if err != nil {
		log.Fatalf("[NOVARIS FraudConsumer] fatal http client init: %v", err)
	}
	defer httpClient.Close()

	warmCtx, warmCancel := context.WithTimeout(ctx, 5*time.Second)
	if err := httpClient.CheckReady(warmCtx); err != nil {
		log.Printf("[NOVARIS FraudConsumer] WARN fraud-ml /ready probe failed (%v); CircuitBreaker fallback ready", err)
	} else if err := httpClient.Warmup(warmCtx, 3); err != nil {
		log.Printf("[NOVARIS FraudConsumer] WARN keep-alive warmup incomplete: %v", err)
	} else {
		log.Printf("[NOVARIS FraudConsumer] Python ONNX + TreeSHAP + Feast bridge warmed cleanly")
	}
	warmCancel()

	// 3. Wrap live ML HTTP client in Day 32 CircuitBreaker + SLA Timeout guard:
	breakerCfg := resilience.DefaultConfig("novaris-kafka-fraud-ml")
	breaker, err := resilience.NewCircuitBreaker(breakerCfg)
	if err != nil {
		log.Fatalf("[NOVARIS FraudConsumer] fatal circuit breaker init: %v", err)
	}
	scorer, err := resilience.NewResilientFraudScorer(httpClient, breaker, *timeoutFlag)
	if err != nil {
		log.Fatalf("[NOVARIS FraudConsumer] fatal fraud scorer init: %v", err)
	}

	// 4. Construct Kafka Producer & Dead Letter Queue Router:
	producer, err := streaming.NewProducer(&kafkaCfg)
	if err != nil {
		log.Fatalf("[NOVARIS FraudConsumer] fatal kafka producer init: %v", err)
	}
	defer producer.Close()

	dlqRouter, err := streaming.NewKafkaDLQRouter(brokers, streaming.TopicTxDLQ)
	if err != nil {
		log.Fatalf("[NOVARIS FraudConsumer] fatal dlq router init: %v", err)
	}
	defer dlqRouter.Close()

	pipeline, err := streaming.NewKafkaFraudPipeline(scorer, producer, dlqRouter)
	if err != nil {
		log.Fatalf("[NOVARIS FraudConsumer] fatal pipeline init: %v", err)
	}

	consumerCfg := streaming.DefaultConsumerConfig(*groupFlag, *topicFlag)
	consumerCfg.Brokers = brokers
	consumerCfg.ClientID = fmt.Sprintf("novaris-fraud-worker-%d", os.Getpid())

	log.Printf("[NOVARIS FraudConsumer] Listening on topic=%s -> routing verdicts to [%s, %s, %s]",
		consumerCfg.Topic, streaming.TopicTxFraudCleared, streaming.TopicTxFraudReviews, streaming.TopicTxDeclined)

	if err := streaming.RunKafkaFraudConsumerLoop(ctx, consumerCfg, pipeline); err != nil && ctx.Err() == nil {
		log.Fatalf("[NOVARIS FraudConsumer] consumer loop exited unexpectedly: %v", err)
	}

	stats := pipeline.Stats()
	log.Printf("[NOVARIS FraudConsumer] Graceful shutdown complete (consumed=%d cleared=%d review=%d declined=%d dlq=%d p99=%.3fms)",
		stats.TotalConsumed, stats.TotalCleared, stats.TotalReview, stats.TotalDeclined, stats.TotalDLQ, stats.P99E2EMs)
}

// splitNonEmpty parses comma-separated broker endpoints cleanly with safe local fallback.
func splitNonEmpty(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	// Guard against trailing commas or blank flags (`-brokers ""`) leaving empty slice.
	if len(out) == 0 {
		return []string{"localhost:9092"}
	}
	return out
}
