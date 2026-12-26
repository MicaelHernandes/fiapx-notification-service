package metrics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

type stubMailer struct{ err error }

func (s stubMailer) Send(context.Context, string, string, string) error { return s.err }

func TestInstrumentedMailerCountsResults(t *testing.T) {
	registry := prometheus.NewRegistry()
	boom := errors.New("boom")
	ok := NewInstrumentedMailer(stubMailer{}, registry)
	_ = ok.Send(context.Background(), "a", "b", "c")
	failing := &InstrumentedMailer{next: stubMailer{err: boom}, sent: ok.sent}
	if err := failing.Send(context.Background(), "a", "b", "c"); !errors.Is(err, boom) {
		t.Errorf("err = %v", err)
	}

	rec := httptest.NewRecorder()
	Handler(registry).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	body := rec.Body.String()
	for _, want := range []string{`notifications_sent_total{result="success"} 1`, `notifications_sent_total{result="error"} 1`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in:\n%s", want, body)
		}
	}
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(prometheus.NewRegistry()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d", rec.Code)
	}
}
