package kafka

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
)

// DLQMessages counts records routed to dead-letter topics (§11, E08-F04).
var DLQMessages = prometheus.NewCounterVec(prometheus.CounterOpts{
	Name: "aes_kafka_dlq_messages_total",
	Help: "Records routed to a dead-letter topic after a handler failure.",
}, []string{"topic"})

// RegisterMetrics attaches package metrics to a service registry; safe to
// call from multiple consumers in one process.
func RegisterMetrics(reg prometheus.Registerer) {
	if err := reg.Register(DLQMessages); err != nil {
		var already prometheus.AlreadyRegisteredError
		if !errors.As(err, &already) {
			panic(err)
		}
	}
}
