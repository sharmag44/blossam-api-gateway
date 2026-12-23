package telemetry

import (
	"context"
	"net/http"
	"time"
)

// OTLPExporter defines a non-blocking HTTP exporter for OpenTelemetry spans.
type OTLPExporter struct {
	Endpoint string
	Client   *http.Client
}

// NewOTLPExporter creates an OTLP exporter targeting the given collector endpoint.
func NewOTLPExporter(endpoint string) *OTLPExporter {
	return &OTLPExporter{
		Endpoint: endpoint,
		Client:   &http.Client{Timeout: 5 * time.Second},
	}
}

// Enabled reports whether an OTLP endpoint is configured.
func (e *OTLPExporter) Enabled() bool {
	return e != nil && e.Endpoint != ""
}

// Shutdown cleanly closes the exporter.
func (e *OTLPExporter) Shutdown(ctx context.Context) error {
	return nil
}
