// Go-native projection latency check (E08-AC-1) usable without k6.
// Opt-in: points at a running projection service with seeded data.
//
//	AES_LOAD_PROJECTION_ADDR=localhost:9093 go test ./tests/load/ -run TestProjectionLatencyP99 -v
package load

import (
	"context"
	"fmt"
	"os"
	"sort"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	projectionv1 "github.com/aes-platform/aes/gen/projection/v1"
)

func TestProjectionLatencyP99(t *testing.T) {
	addr := os.Getenv("AES_LOAD_PROJECTION_ADDR")
	if addr == "" {
		t.Skip("set AES_LOAD_PROJECTION_ADDR to run the load test")
	}

	const (
		workers  = 20
		requests = 2000
		sloP99   = 50 * time.Millisecond
	)
	contexts := []string{
		"fetch orders for the eu region",
		"parse invoices and report to billing",
		"sync users from hr system",
		"index logs for ops troubleshooting",
		"extract metrics and notify support",
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	client := projectionv1.NewProjectionServiceClient(conn)

	// Warm-up (cold cache + connection establishment excluded from SLO).
	for i := 0; i < 20; i++ {
		_, _ = client.ProjectTools(context.Background(), &projectionv1.ProjectToolsRequest{
			AgentId: "warmup", Context: contexts[i%len(contexts)],
		})
	}

	latencies := make([]time.Duration, requests)
	errs := make([]error, requests)
	var wg sync.WaitGroup
	sem := make(chan struct{}, workers)
	for i := 0; i < requests; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			start := time.Now()
			_, err := client.ProjectTools(ctx, &projectionv1.ProjectToolsRequest{
				AgentId:   fmt.Sprintf("load-%d", i%workers),
				SessionId: fmt.Sprintf("sess-%d", i),
				Context:   contexts[i%len(contexts)],
			})
			latencies[i] = time.Since(start)
			errs[i] = err
		}(i)
	}
	wg.Wait()

	failed := 0
	for _, err := range errs {
		if err != nil {
			failed++
		}
	}
	if failed > requests/100 {
		t.Fatalf("%d/%d requests failed", failed, requests)
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p50 := latencies[requests/2]
	p95 := latencies[requests*95/100]
	p99 := latencies[requests*99/100]
	t.Logf("requests=%d failed=%d p50=%s p95=%s p99=%s", requests, failed, p50, p95, p99)

	if p99 > sloP99 {
		t.Errorf("p99 = %s exceeds SLO %s", p99, sloP99)
	}
}
