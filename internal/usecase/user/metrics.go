package user

import "github.com/prometheus/client_golang/prometheus"

var (
	operations = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "go_template",
		Subsystem: "user",
		Name:      "operations_total",
		Help:      "Completed User service operations.",
	}, []string{"operation", "outcome"})

	operationDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "go_template",
		Subsystem: "user",
		Name:      "operation_duration_seconds",
		Help:      "Time spent executing User service operations.",
		Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	}, []string{"operation", "outcome"})
)

func init() {
	prometheus.MustRegister(operations, operationDuration)
}
