package input

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

// Metrics are the Prometheus metrics of reading Event history, by region. The
// feed has its own, by drift source.
type Metrics struct {
	events  *prometheus.CounterVec
	pollAge *prometheus.Desc
	behind  *prometheus.Desc

	mu     sync.Mutex
	health func() []trail.Health
}

// Outcomes of an event, beside those of trail.Drop and service.Outcome.
const (
	outcomeDelivered = "delivered"
	outcomeKnown     = "known"
	outcomeUnmatched = "unmatched"
)

// NewMetrics creates the metrics and registers them with reg, unless reg is
// nil.
func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		events: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "turf_watcher_aws_events_total",
			Help: "CloudTrail write events read, by outcome: delivered (a signal was queued), known (it wrote only objects " +
				"that were signalled for it or a later one), unmatched (it wrote no watched object), ignored (a call that changes nothing a configuration holds), " +
				"not_mapped (a call that writes something no rule covers), " +
				"no_rule (a call of a mapped service that the rules do not have), unnamed (a call that does not name its object where the rule looks, or names an object of a kind that no rule reads there), " +
				"other_service (a service without rules), failed (a call that failed) or unreadable. An event that is read again counts again.",
		}, []string{"region", "outcome"}),
		pollAge: prometheus.NewDesc("turf_watcher_aws_region_poll_age_seconds",
			"Seconds since the region's last successful poll began, or since the region was first needed if there was none.",
			[]string{"region"}, nil),
		behind: prometheus.NewDesc("turf_watcher_aws_region_behind",
			"1 while some of the region's event history is still unread or is being read again, 0 otherwise.", []string{"region"}, nil),
	}
	if reg != nil {
		reg.MustRegister(m)
	}
	return m
}

// Describe implements prometheus.Collector.
func (m *Metrics) Describe(ch chan<- *prometheus.Desc) {
	m.events.Describe(ch)
	ch <- m.pollAge
	ch <- m.behind
}

// Collect implements prometheus.Collector.
func (m *Metrics) Collect(ch chan<- prometheus.Metric) {
	m.events.Collect(ch)
	m.mu.Lock()
	health := m.health
	m.mu.Unlock()
	if health == nil {
		return
	}
	for _, h := range health() {
		at, behind := h.LastPoll, 0.0
		if at.IsZero() {
			at = h.Added
		}
		if h.Behind {
			behind = 1
		}
		ch <- prometheus.MustNewConstMetric(m.pollAge, prometheus.GaugeValue, time.Since(at).Seconds(), h.Region)
		ch <- prometheus.MustNewConstMetric(m.behind, prometheus.GaugeValue, behind, h.Region)
	}
}

func (m *Metrics) event(region, outcome string) { m.events.WithLabelValues(region, outcome).Inc() }

func (m *Metrics) follow(health func() []trail.Health) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.health = health
}
