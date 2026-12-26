package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var outcome = VideoOutcome{EventID: "e1", VideoID: "v1", Recipient: "ana@fiapx.local", OriginalName: "ferias.mp4", FrameCount: 7, Reason: "arquivo corrompido"}

func TestFailureNotification(t *testing.T) {
	n, err := NewFailureNotification("n1", outcome)
	if err != nil {
		t.Fatal(err)
	}
	if n.Kind != KindVideoFailed || !strings.Contains(n.Subject, "ferias.mp4") || !strings.Contains(n.Body, "arquivo corrompido") {
		t.Errorf("notification = %+v", n)
	}
}

func TestSuccessNotification(t *testing.T) {
	n, err := NewSuccessNotification("n1", outcome)
	if err != nil {
		t.Fatal(err)
	}
	if n.Kind != KindVideoDone || !strings.Contains(n.Body, "7 frames") {
		t.Errorf("notification = %+v", n)
	}
}

func TestNotificationRequiresRecipient(t *testing.T) {
	missing := outcome
	missing.Recipient = ""
	if _, err := NewFailureNotification("n1", missing); !errors.Is(err, ErrMissingRecipient) {
		t.Errorf("err = %v", err)
	}
}

func TestMarkSent(t *testing.T) {
	n, _ := NewSuccessNotification("n1", outcome)
	at := time.Now()
	n.MarkSent(at)
	if !n.SentAt.Equal(at) {
		t.Error("sent at not set")
	}
}
