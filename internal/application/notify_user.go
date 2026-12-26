package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"fiapx/notification-service/internal/domain"
)

const (
	RoutingVideoProcessed = "video.processed"
	RoutingVideoFailed    = "video.failed"
)

type NotificationRepository interface {
	ExistsForEvent(ctx context.Context, eventID string) (bool, error)
	Save(ctx context.Context, notification *domain.Notification) error
}

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type IDGenerator interface {
	NewID() string
}

type Clock interface {
	Now() time.Time
}

type videoEvent struct {
	EventID      string `json:"event_id"`
	VideoID      string `json:"video_id"`
	UserEmail    string `json:"user_email"`
	OriginalName string `json:"original_name"`
	FrameCount   int    `json:"frame_count"`
	Reason       string `json:"reason"`
}

type NotifyUser struct {
	repository NotificationRepository
	mailer     Mailer
	ids        IDGenerator
	clock      Clock
}

func NewNotifyUser(repository NotificationRepository, mailer Mailer, ids IDGenerator, clock Clock) *NotifyUser {
	return &NotifyUser{repository: repository, mailer: mailer, ids: ids, clock: clock}
}

func (uc *NotifyUser) Handle(ctx context.Context, routingKey string, payload []byte) error {
	var event videoEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("decode %s: %w", routingKey, err)
	}

	alreadySent, err := uc.repository.ExistsForEvent(ctx, event.EventID)
	if err != nil {
		return err
	}
	if alreadySent {
		slog.Info("duplicate event ignored", "event_id", event.EventID)
		return nil
	}

	notification, err := uc.build(routingKey, event)
	if errors.Is(err, domain.ErrMissingRecipient) {
		slog.Warn("event without recipient ignored", "video_id", event.VideoID)
		return nil
	}
	if err != nil {
		return err
	}

	if err := uc.mailer.Send(ctx, notification.Recipient, notification.Subject, notification.Body); err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	notification.MarkSent(uc.clock.Now())
	return uc.repository.Save(ctx, notification)
}

func (uc *NotifyUser) build(routingKey string, event videoEvent) (*domain.Notification, error) {
	outcome := domain.VideoOutcome{
		EventID:      event.EventID,
		VideoID:      event.VideoID,
		Recipient:    event.UserEmail,
		OriginalName: event.OriginalName,
		FrameCount:   event.FrameCount,
		Reason:       event.Reason,
	}
	switch routingKey {
	case RoutingVideoFailed:
		return domain.NewFailureNotification(uc.ids.NewID(), outcome)
	case RoutingVideoProcessed:
		return domain.NewSuccessNotification(uc.ids.NewID(), outcome)
	default:
		return nil, fmt.Errorf("unknown routing key %q", routingKey)
	}
}
