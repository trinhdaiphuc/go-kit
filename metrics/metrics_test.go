package metrics

import (
	"testing"

	prom "github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

// Every collector the Monitor writes to must reach the registry, otherwise the
// series silently never appears on /metrics.
func TestNewServerMonitor_RegistersEveryCollector(t *testing.T) {
	m := NewServerMonitor("test-service")

	collectors := map[string]prom.Collector{
		"requestRates":          m.requestRates,
		"durationSeconds":       m.durationSeconds,
		"clientRequestRates":    m.clientRequestRates,
		"clientDurationSeconds": m.clientDurationSeconds,
		"circuitBreakerState":   m.circuitBreakerState,
		"requestCounter":        m.requestCounter,
		"successCounter":        m.successCounter,
		"failureCounter":        m.failureCounter,
	}

	for name, c := range collectors {
		t.Run(name, func(t *testing.T) {
			// Registering an already-registered collector fails with
			// AlreadyRegisteredError; anything else means it was never registered.
			err := prom.Register(c)
			assert.ErrorAs(t, err, &prom.AlreadyRegisteredError{}, "%s is not registered", name)
		})
	}
}

func TestNewServerMonitor_SecondCallDoesNotPanic(t *testing.T) {
	first := NewServerMonitor("test-service")

	var second *Monitor
	assert.NotPanics(t, func() { second = NewServerMonitor("test-service") })
	assert.Same(t, first, second)
}

func TestDefaultBucketsResolution(t *testing.T) {
	for i := 1; i < len(defaultBuckets); i++ {
		if defaultBuckets[i] <= defaultBuckets[i-1] {
			t.Fatalf("buckets not strictly increasing at %d: %v", i, defaultBuckets)
		}
		lo, hi := defaultBuckets[i-1], defaultBuckets[i]
		if lo >= 0.05 && hi <= 3 && hi/lo > 1.5 {
			t.Errorf("gap %v→%v ratio %.2f > 1.5 in the API latency range", lo, hi, hi/lo)
		}
	}
	if defaultBuckets[0] != 0.001 || defaultBuckets[len(defaultBuckets)-1] != 60 {
		t.Errorf("range = [%v, %v], want [0.001, 60]", defaultBuckets[0], defaultBuckets[len(defaultBuckets)-1])
	}
}

func TestWithBuckets(t *testing.T) {
	tests := []struct {
		name string
		in   []float64
		want []float64
	}{
		{name: "custom", in: []float64{0.1, 1, 120}, want: []float64{0.1, 1, 120}},
		{name: "empty keeps default", in: nil, want: defaultBuckets},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config{Buckets: defaultBuckets}
			WithBuckets(tt.in...).apply(&cfg)
			assert.Equal(t, tt.want, cfg.Buckets)
		})
	}
}
