package model

import (
	"time"

	"github.com/google/uuid"
)

type NotificationEvent struct {
	EventID          uuid.UUID         `json:"event_id"`
	UserID           int               `json:"user_id"`
	NotificationType string            `json:"notification_type"`
	Title            string            `json:"title"`
	Message          string            `json:"message"`
	Target           string            `json:"target"`
	Metadata         map[string]string `json:"metadata"`

	CreatedAt time.Time `json:"created_at"`
}
