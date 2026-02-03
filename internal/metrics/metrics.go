package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
)

var defaultBuckets = []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type histogram struct {
	buckets []float64
	counts  []uint64
	sum     float64
	count   uint64
}

type Registry struct {
	mu       sync.Mutex
	probes   map[string]uint64
	failures map[string]uint64
	duration map[string]*histogram
}

func NewRegistry() *Registry {
	return &Registry{
		probes:   map[string]uint64{},
		failures: map[string]uint64{},
		duration: map[string]*histogram{},
	}
}

func (r *Registry) IncProbe(target string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.probes[target]++
}

func (r *Registry) IncFailure(target string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failures[target]++
}

func (r *Registry) ObserveDuration(target string, seconds float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	h, ok := r.duration[target]
	if !ok {
		h = &histogram{buckets: append([]float64{}, defaultBuckets...), counts: make([]uint64, len(defaultBuckets))}
		r.duration[target] = h
	}
	h.count++
	h.sum += seconds
	for i, b := range h.buckets {
		if seconds <= b {
			h.counts[i]++
			break
		}
	}
}

func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write([]byte(r.render()))
	})
}

func (r *Registry) render() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var b strings.Builder
	b.WriteString("# HELP smokeping_probe_total Total number of probe runs.\n")
	b.WriteString("# TYPE smokeping_probe_total counter\n")
	writeCounters(&b, "smokeping_probe_total", r.probes)

	b.WriteString("# HELP smokeping_probe_failures_total Total number of probe failures.\n")
	b.WriteString("# TYPE smokeping_probe_failures_total counter\n")
	writeCounters(&b, "smokeping_probe_failures_total", r.failures)

	b.WriteString("# HELP smokeping_probe_duration_seconds Duration of probe runs.\n")
	b.WriteString("# TYPE smokeping_probe_duration_seconds histogram\n")
	for _, target := range sortedKeys(r.duration) {
		h := r.duration[target]
		var cumulative uint64
		for i, bucket := range h.buckets {
			cumulative += h.counts[i]
			b.WriteString(fmt.Sprintf("smokeping_probe_duration_seconds_bucket{target=\"%s\",le=\"%g\"} %d\n", target, bucket, cumulative))
		}
		b.WriteString(fmt.Sprintf("smokeping_probe_duration_seconds_bucket{target=\"%s\",le=\"+Inf\"} %d\n", target, h.count))
		b.WriteString(fmt.Sprintf("smokeping_probe_duration_seconds_sum{target=\"%s\"} %g\n", target, h.sum))
		b.WriteString(fmt.Sprintf("smokeping_probe_duration_seconds_count{target=\"%s\"} %d\n", target, h.count))
	}
	return b.String()
}

func writeCounters(b *strings.Builder, metric string, values map[string]uint64) {
	for _, target := range sortedKeys(values) {
		b.WriteString(fmt.Sprintf("%s{target=\"%s\"} %d\n", metric, target, values[target]))
	}
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
