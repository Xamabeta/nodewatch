package serializer

import (
	"encoding/json"

	"nodewatch/internal/collector"
)

func SerializeMetrics(metrics collector.Metrics) ([]byte, error) {
	return json.Marshal(metrics)
}

func SerializeMetricsDebug(metrics collector.Metrics) ([]byte, error) {
	return json.MarshalIndent(metrics, "", "  ")
}
