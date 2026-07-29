package models

import (
	"time"

	"github.com/google/uuid"
)

type Communication struct {
	ID                uuid.UUID `json:"id"`
	ApplicationID     uuid.UUID `json:"application_id"`
	CommunicationDate time.Time `json:"communication_date"`
	Type              string    `json:"type"`      // Email, FollowUp, Call, LinkedIn, Referral, Other
	Direction         string    `json:"direction"` // Sent, Received
	Subject           *string   `json:"subject,omitempty"`
	Content           *string   `json:"content,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
