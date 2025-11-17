package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// MTU value gauge
	MTUGauge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "network_mtu",
			Help: "Maximum Transmission Unit (MTU) for the path to target",
		},
		[]string{"source", "target", "target_name"},
	)

	// Probe success indicator (1 = success, 0 = failure)
	ProbeSuccessGauge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "network_mtu_probe_success",
			Help: "Whether the MTU probe was successful (1 = success, 0 = failure)",
		},
		[]string{"source", "target", "target_name"},
	)

	// Probe duration in milliseconds
	ProbeDurationGauge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "network_mtu_probe_duration_ms",
			Help: "Duration of the MTU probe in milliseconds",
		},
		[]string{"source", "target", "target_name"},
	)

	// Total probe count
	ProbeCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "network_mtu_probe_total",
			Help: "Total number of MTU probes performed",
		},
		[]string{"source", "target", "target_name", "result"},
	)
)

// RecordProbeResult records the result of an MTU probe
func RecordProbeResult(source, target, targetName string, mtu int, success bool, duration float64) {
	labels := prometheus.Labels{
		"source":      source,
		"target":      target,
		"target_name": targetName,
	}

	// Set duration first (uses 3 labels)
	ProbeDurationGauge.With(labels).Set(duration)

	if success {
		MTUGauge.With(labels).Set(float64(mtu))
		ProbeSuccessGauge.With(labels).Set(1)
		
		// Add result label for counter (now 4 labels)
		labels["result"] = "success"
		ProbeCounter.With(labels).Inc()
	} else {
		ProbeSuccessGauge.With(labels).Set(0)
		
		// Add result label for counter (now 4 labels)
		labels["result"] = "failure"
		ProbeCounter.With(labels).Inc()
	}
}

