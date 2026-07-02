// Go-native interceptor throughput check (E08-AC-2) usable without k6.
// Opt-in: needs the demo stack (Kafka + interceptor service) running.
//
//	AES_LOAD_KAFKA_BROKERS=localhost:9092 go test ./tests/load/ -run TestInterceptorThroughput -v
package load

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

func TestInterceptorThroughput(t *testing.T) {
	brokersEnv := os.Getenv("AES_LOAD_KAFKA_BROKERS")
	if brokersEnv == "" {
		t.Skip("set AES_LOAD_KAFKA_BROKERS to run the load test")
	}
	brokers := strings.Split(brokersEnv, ",")

	const (
		rate     = 1000            // events per second
		duration = 30 * time.Second // shortened sustained window; k6 script runs 10m
		maxLag   = int64(100)
	)
	total := int(rate * duration.Seconds())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	tools := []string{"fetch_orders", "parse_orders", "report_orders", "sync_users", "index_logs"}
	start := time.Now()
	ticker := time.NewTicker(time.Second / rate)
	defer ticker.Stop()
	for i := 0; i < total; i++ {
		<-ticker.C
		session := fmt.Sprintf("load-%d", i/5)
		args, _ := structpb.NewStruct(map[string]any{"n": i})
		err := producer.Publish(ctx, kafka.TopicAgentTraceCompleted, session, &eventsv1.TraceEvent{
			EventId:     fmt.Sprintf("load-ev-%d", i),
			SessionId:   session,
			ToolName:    tools[i%len(tools)],
			InputParams: args,
			Timestamp:   timestamppb.Now(),
		})
		if err != nil {
			t.Fatalf("produce %d: %v", i, err)
		}
	}
	elapsed := time.Since(start)
	actualRate := float64(total) / elapsed.Seconds()
	t.Logf("produced %d events in %s (%.0f ev/s)", total, elapsed, actualRate)
	if actualRate < rate*0.9 {
		t.Errorf("producer too slow: %.0f ev/s < %d ev/s", actualRate, rate)
	}

	// Consumer lag must drain below maxLag shortly after the burst.
	adm, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	if err != nil {
		t.Fatal(err)
	}
	defer adm.Close()
	admin := kadm.NewClient(adm)

	deadline := time.After(60 * time.Second)
	for {
		lags, err := admin.Lag(ctx, "aes-interceptor-traces")
		if err != nil {
			t.Fatal(err)
		}
		var lag int64
		lags.Each(func(l kadm.DescribedGroupLag) {
			lag += l.Lag.Total()
		})
		t.Logf("consumer lag: %d", lag)
		if lag < maxLag {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("lag %d still above %d after 60s", lag, maxLag)
		case <-time.After(2 * time.Second):
		}
	}
}
