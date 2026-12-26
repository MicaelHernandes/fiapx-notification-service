package testdoubles

import (
	"context"
	"errors"
	"sync"
	"time"

	"fiapx/notification-service/internal/domain"
)

var ErrBoom = errors.New("boom")

type NotificationRepository struct {
	mu        sync.Mutex
	Saved     []domain.Notification
	ExistsErr error
	SaveErr   error
}

func (r *NotificationRepository) ExistsForEvent(_ context.Context, eventID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ExistsErr != nil {
		return false, r.ExistsErr
	}
	for _, n := range r.Saved {
		if n.EventID == eventID {
			return true, nil
		}
	}
	return false, nil
}

func (r *NotificationRepository) Save(_ context.Context, n *domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.SaveErr != nil {
		return r.SaveErr
	}
	r.Saved = append(r.Saved, *n)
	return nil
}

type Email struct {
	To, Subject, Body string
}

type Mailer struct {
	mu   sync.Mutex
	Sent []Email
	Err  error
}

func (m *Mailer) Send(_ context.Context, to, subject, body string) error {
	if m.Err != nil {
		return m.Err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Sent = append(m.Sent, Email{To: to, Subject: subject, Body: body})
	return nil
}

type StaticIDs struct{}

func (StaticIDs) NewID() string { return "notification-id" }

type FixedClock struct{ At time.Time }

func (c FixedClock) Now() time.Time { return c.At }
