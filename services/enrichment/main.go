// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 3: STREAMING CORE (Phase 2, Day 25: Feature Enrichment Service)
// FILE: services/enrichment/main.go
// PURPOSE: Event-Driven Feature Enrichment Daemon & Feast Online Store Worker
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & STREAM ENRICHMENT THEORY FOR BEGINNERS:
//
// 1. WHAT IS THE FEATURE ENRICHMENT SERVICE?
//    This daemon is an autonomous, high-throughput stream processor.
//    It registers with Apache Kafka under consumer group `novaris-enrichment-workers`,
//    polls raw payment events from topic `novaris.tx.initiated`, executes a sub-millisecond
//    online feature store lookup against Redis (retrieving 5m velocity counters, 24h
//    baselines, device trust scores, and geo-hop metrics), attaches the unified
//    `FeatureVector`, and publishes the enriched payload onto `novaris.tx.enriched`.
//
// 2. SEPARATING "COMPUTE A SIGNAL" FROM "USE A SIGNAL":
//    - Classical Anti-Pattern: The Fraud AI Engine synchronously queries SQL databases
//      to calculate rolling velocity counts and device histories, stalling transactions
//      for 50ms - 200ms.
//    - Modern Feature Store Pattern: Background sliding-window aggregators keep Redis
//      fresh. This enrichment service attaches pre-computed vectors at the streaming edge.
//      Downstream XGBoost/ONNX models score transactions in < 12ms with ZERO database queries!
//
// 3. ZERO HEAD-OF-LINE BLOCKING & FAULT ISOLATION:
//    - If an incoming payload is corrupted (poison pill), it routes to `novaris.tx.dlq`
//      and the consumer offset commits immediately, protecting healthy transactions.
//    - If Redis is unreachable, the daemon does NOT drop payments — it gracefully falls
//      back to safe default signals (`fallback_used: true`), maintaining 100% platform availability.
// ==============================================================================

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
)

// ANSI color escape codes for clean terminal output:
const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
	colorRed    = "\033[31m"
)

func main() {
	// --------------------------------------------------------------------------
	// 1. CONFIGURATION & COMMAND-LINE FLAGS
	// --------------------------------------------------------------------------
	brokersFlag := flag.String("brokers", "localhost:9092", "Comma-separated list of Kafka broker endpoints")
	groupFlag := flag.String("group", "novaris-enrichment-workers", "Kafka consumer group identifier")
	inTopicFlag := flag.String("in-topic", TopicTxInitiated, "Kafka topic to consume raw events from")
	outTopicFlag := flag.String("out-topic", TopicTxEnriched, "Kafka topic to emit enriched events to")
	flag.Parse()

	// Environment variable overrides:
	brokers := getEnvOrDefault("KAFKA_BROKERS", *brokersFlag)
	groupID := getEnvOrDefault("KAFKA_CONSUMER_GROUP", *groupFlag)
	inTopic := getEnvOrDefault("KAFKA_IN_TOPIC", *inTopicFlag)
	outTopic := getEnvOrDefault("KAFKA_OUT_TOPIC", *outTopicFlag)

	fmt.Println()
	fmt.Printf("%s%s================================================================================%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s  NOVARIS • FEATURE ENRICHMENT SERVICE DAEMON (Day 25: Feast Online Store)      %s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s================================================================================%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("  • Brokers:        %s%s%s\n", colorGreen, brokers, colorReset)
	fmt.Printf("  • Consumer Group: %s%s%s\n", colorGreen, groupID, colorReset)
	fmt.Printf("  • Ingress Topic:  %s%s%s\n", colorGreen, inTopic, colorReset)
	fmt.Printf("  • Egress Topic:   %s%s%s\n", colorGreen, outTopic, colorReset)
	fmt.Printf("  • Process PID:    %d\n", os.Getpid())
	fmt.Println()

	// --------------------------------------------------------------------------
	// 2. LOW-LEVEL NETWORK PROBING (FAIL FAST DEFENSE)
	// --------------------------------------------------------------------------
	brokerList := strings.Split(brokers, ",")
	firstBroker := strings.TrimSpace(brokerList[0])
	fmt.Printf("[PROBE] Testing low-level TCP connectivity to primary broker (%s)... ", firstBroker)
	conn, err := net.DialTimeout("tcp", firstBroker, 3*time.Second)
	if err != nil {
		fmt.Printf("%sFAILED%s\n", colorYellow, colorReset)
		log.Printf("[WARN] Kafka broker %s unreachable: %v (running in mock / standby mode)", firstBroker, err)
	} else {
		_ = conn.Close()
		fmt.Printf("%sSUCCESS%s (connected)\n", colorGreen, colorReset)
	}

	// --------------------------------------------------------------------------
	// 3. INITIALIZE KAFKA WRITER & ENRICHMENT PROCESSOR
	// --------------------------------------------------------------------------
	var writer *kafka.Writer
	if conn == nil {
		writer = &kafka.Writer{
			Addr:         kafka.TCP(brokerList...),
			Topic:        outTopic,
			Balancer:     &kafka.Murmur2Balancer{},
			BatchSize:    100,
			BatchTimeout: 10 * time.Millisecond,
		}
		defer writer.Close()
	}

	processor := NewEnrichmentProcessor(writer)

	// --------------------------------------------------------------------------
	// 4. KAFKA CONSUMER GROUP READER INITIALIZATION
	// --------------------------------------------------------------------------
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokerList,
		GroupID:        groupID,
		Topic:          inTopic,
		MinBytes:       1,
		MaxBytes:       10e6, // 10MB
		CommitInterval: 0,    // Manual commits only!
		StartOffset:    kafka.FirstOffset,
	})
	defer reader.Close()

	// --------------------------------------------------------------------------
	// 5. GRACEFUL TERMINATION SIGNAL HANDLING (KUBERNETES SIGTERM)
	// --------------------------------------------------------------------------
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Printf("[SHUTDOWN] Intercepted signal %v. Initiating graceful drain...", sig)
		cancel()
		_ = reader.Close()
	}()

	log.Printf("[ENRICHMENT_DAEMON] 🚀 Ingestion pipeline active. Polling %s under group %s...\n", inTopic, groupID)

	// --------------------------------------------------------------------------
	// 6. CONTINUOUS STREAM ENRICHMENT EVENT LOOP
	// --------------------------------------------------------------------------
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Println("[ENRICHMENT_DAEMON] Event loop terminated cleanly. Exiting.")
				break
			}
			time.Sleep(500 * time.Millisecond)
			continue
		}

		// Enrich event and publish to novaris.tx.enriched:
		if _, err := processor.ProcessMessage(ctx, msg); err != nil {
			log.Printf("[ENRICH_WARN] Failed processing offset %d: %v", msg.Offset, err)
			continue
		}

		// Commit offset to Kafka only after successful enrichment & downstream publish:
		if err := reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("[ENRICH_WARN] Failed committing offset %d: %v", msg.Offset, err)
		}
	}

	telemetry := processor.Telemetry()
	fmt.Println()
	fmt.Printf("%s[ENRICHMENT_SUMMARY] Processed: %d | Enriched: %d | Fallback: %d | DLQ: %d%s\n",
		colorBold, telemetry.TotalProcessed, telemetry.TotalEnriched, telemetry.TotalFallback, telemetry.TotalDLQ, colorReset)
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}
