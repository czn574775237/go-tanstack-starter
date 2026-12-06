package observability

import (
	"sort"
	"sync"
	"time"
)

// Metrics is a bounded sample of completed requests. It measures real traffic
// rather than returning fixed example numbers.
//
// ponytail: last 4096 requests only; a histogram is the upgrade path if
// long-tail percentiles over the full lifetime become important.
const sampleLimit = 4096

type sample struct {
	status   int
	duration time.Duration
}

// Metrics records status and latency samples. It is safe for concurrent use.
type Metrics struct {
	mu      sync.Mutex
	samples []sample
	next    int
}

// Observe records one finished request.
func (m *Metrics) Observe(status int, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.samples) < sampleLimit {
		m.samples = append(m.samples, sample{status, duration})
		return
	}
	m.samples[m.next] = sample{status, duration}
	m.next = (m.next + 1) % sampleLimit
}

// Snapshot is the admin-facing view of the current window.
type Snapshot struct {
	Requests  int     `json:"requests"`
	ErrorRate float64 `json:"error_rate"`
	P95MS     float64 `json:"p95_ms"`
}

// Snapshot computes counts over the current sample window.
func (m *Metrics) Snapshot() Snapshot {
	m.mu.Lock()
	samples := append([]sample(nil), m.samples...)
	m.mu.Unlock()

	snap := Snapshot{Requests: len(samples)}
	if len(samples) == 0 {
		return snap
	}

	var errors int
	durations := make([]float64, len(samples))
	for i, s := range samples {
		if s.status >= 400 {
			errors++
		}
		durations[i] = float64(s.duration.Microseconds()) / 1000
	}
	snap.ErrorRate = float64(errors) / float64(len(samples))
	sort.Float64s(durations)
	index := (len(durations) * 95 / 100)
	if index >= len(durations) {
		index = len(durations) - 1
	}
	snap.P95MS = durations[index]

	return snap
}
