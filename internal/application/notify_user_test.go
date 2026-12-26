package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"fiapx/notification-service/internal/application"
	"fiapx/notification-service/internal/domain"
	"fiapx/notification-service/internal/testdoubles"
)

type fixture struct {
	repo   *testdoubles.NotificationRepository
	mailer *testdoubles.Mailer
	uc     *application.NotifyUser
}

func newFixture() fixture {
	repo := &testdoubles.NotificationRepository{}
	mailer := &testdoubles.Mailer{}
	return fixture{
		repo:   repo,
		mailer: mailer,
		uc:     application.NewNotifyUser(repo, mailer, testdoubles.StaticIDs{}, testdoubles.FixedClock{At: time.Now()}),
	}
}

func event(t *testing.T, email string) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"event_id": "e1", "video_id": "v1", "user_email": email,
		"original_name": "ferias.mp4", "frame_count": 3, "reason": "arquivo corrompido",
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestNotifiesFailureByEmail(t *testing.T) {
	f := newFixture()

	if err := f.uc.Handle(context.Background(), application.RoutingVideoFailed, event(t, "ana@fiapx.local")); err != nil {
		t.Fatal(err)
	}

	if len(f.mailer.Sent) != 1 || f.mailer.Sent[0].To != "ana@fiapx.local" || !strings.Contains(f.mailer.Sent[0].Body, "arquivo corrompido") {
		t.Errorf("sent = %+v", f.mailer.Sent)
	}
	if len(f.repo.Saved) != 1 || f.repo.Saved[0].Kind != domain.KindVideoFailed || f.repo.Saved[0].SentAt.IsZero() {
		t.Errorf("saved = %+v", f.repo.Saved)
	}
}

func TestNotifiesSuccessByEmail(t *testing.T) {
	f := newFixture()

	if err := f.uc.Handle(context.Background(), application.RoutingVideoProcessed, event(t, "ana@fiapx.local")); err != nil {
		t.Fatal(err)
	}

	if len(f.repo.Saved) != 1 || f.repo.Saved[0].Kind != domain.KindVideoDone {
		t.Errorf("saved = %+v", f.repo.Saved)
	}
}

func TestDuplicateEventsSendOnlyOneEmail(t *testing.T) {
	f := newFixture()
	ctx := context.Background()

	_ = f.uc.Handle(ctx, application.RoutingVideoFailed, event(t, "ana@fiapx.local"))
	_ = f.uc.Handle(ctx, application.RoutingVideoFailed, event(t, "ana@fiapx.local"))

	if len(f.mailer.Sent) != 1 {
		t.Errorf("sent %d emails", len(f.mailer.Sent))
	}
}

func TestEventsWithoutRecipientAreIgnored(t *testing.T) {
	f := newFixture()

	if err := f.uc.Handle(context.Background(), application.RoutingVideoFailed, event(t, "")); err != nil {
		t.Errorf("err = %v", err)
	}
	if len(f.mailer.Sent) != 0 {
		t.Error("no email expected")
	}
}

func TestHandleErrors(t *testing.T) {
	ctx := context.Background()

	f := newFixture()
	if err := f.uc.Handle(ctx, application.RoutingVideoFailed, []byte("{")); err == nil {
		t.Error("invalid json should fail")
	}
	if err := f.uc.Handle(ctx, "video.unknown", event(t, "a@b.c")); err == nil {
		t.Error("unknown routing key should fail")
	}

	f = newFixture()
	f.repo.ExistsErr = testdoubles.ErrBoom
	if err := f.uc.Handle(ctx, application.RoutingVideoFailed, event(t, "a@b.c")); !errors.Is(err, testdoubles.ErrBoom) {
		t.Errorf("exists err = %v", err)
	}

	f = newFixture()
	f.mailer.Err = testdoubles.ErrBoom
	if err := f.uc.Handle(ctx, application.RoutingVideoFailed, event(t, "a@b.c")); !errors.Is(err, testdoubles.ErrBoom) || len(f.repo.Saved) != 0 {
		t.Errorf("mailer err = %v, saved = %d", err, len(f.repo.Saved))
	}

	f = newFixture()
	f.repo.SaveErr = testdoubles.ErrBoom
	if err := f.uc.Handle(ctx, application.RoutingVideoFailed, event(t, "a@b.c")); !errors.Is(err, testdoubles.ErrBoom) {
		t.Errorf("save err = %v", err)
	}
}
