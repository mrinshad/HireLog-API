package models

import (
	"time"

	"github.com/google/uuid"
)

type Application struct {
	ID            uuid.UUID  `json:"id"`
	RoleID        uuid.UUID  `json:"role_id"`
	Status        string     `json:"status"`
	AppliedDate   *time.Time `json:"applied_date,omitempty"`
	ReplyReceived bool       `json:"reply_received"`
	LastReplyDate *time.Time `json:"last_reply_date,omitempty"`
	ContactPerson *string    `json:"contact_person,omitempty"`
	ContactInfo   *string    `json:"contact_info,omitempty"`
	Notes         *string    `json:"notes,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
