package domain

import (
	"errors"
	"fmt"
	"time"
)

type Kind string

const (
	KindVideoDone   Kind = "VIDEO_DONE"
	KindVideoFailed Kind = "VIDEO_FAILED"
)

var ErrMissingRecipient = errors.New("notification recipient is required")

type Notification struct {
	ID        string
	EventID   string
	VideoID   string
	Recipient string
	Kind      Kind
	Subject   string
	Body      string
	SentAt    time.Time
}

type VideoOutcome struct {
	EventID      string
	VideoID      string
	Recipient    string
	OriginalName string
	FrameCount   int
	Reason       string
}

func NewFailureNotification(id string, outcome VideoOutcome) (*Notification, error) {
	return newNotification(id, outcome, KindVideoFailed,
		fmt.Sprintf("FIAP X: falha ao processar %s", outcome.OriginalName),
		fmt.Sprintf("Olá!\n\nNão conseguimos processar o vídeo \"%s\".\nMotivo: %s\n\nVerifique o arquivo e envie novamente pelo painel da FIAP X.\n",
			outcome.OriginalName, outcome.Reason))
}

func NewSuccessNotification(id string, outcome VideoOutcome) (*Notification, error) {
	return newNotification(id, outcome, KindVideoDone,
		fmt.Sprintf("FIAP X: %s está pronto", outcome.OriginalName),
		fmt.Sprintf("Olá!\n\nO vídeo \"%s\" foi processado e gerou %d frames.\nO arquivo .zip já está disponível para download no painel da FIAP X.\n",
			outcome.OriginalName, outcome.FrameCount))
}

func newNotification(id string, outcome VideoOutcome, kind Kind, subject, body string) (*Notification, error) {
	if outcome.Recipient == "" {
		return nil, ErrMissingRecipient
	}
	return &Notification{
		ID:        id,
		EventID:   outcome.EventID,
		VideoID:   outcome.VideoID,
		Recipient: outcome.Recipient,
		Kind:      kind,
		Subject:   subject,
		Body:      body,
	}, nil
}

func (n *Notification) MarkSent(at time.Time) {
	n.SentAt = at
}
