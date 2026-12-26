package metrics

import (
	"context"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Handler(gatherer prometheus.Gatherer) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(gatherer, promhttp.HandlerOpts{}))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return mux
}

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type InstrumentedMailer struct {
	next Mailer
	sent *prometheus.CounterVec
}

func NewInstrumentedMailer(next Mailer, registry prometheus.Registerer) *InstrumentedMailer {
	sent := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "notifications_sent_total",
		Help: "E-mails sent by result.",
	}, []string{"result"})
	registry.MustRegister(sent)
	return &InstrumentedMailer{next: next, sent: sent}
}

func (m *InstrumentedMailer) Send(ctx context.Context, to, subject, body string) error {
	err := m.next.Send(ctx, to, subject, body)
	result := "success"
	if err != nil {
		result = "error"
	}
	m.sent.WithLabelValues(result).Inc()
	return err
}
