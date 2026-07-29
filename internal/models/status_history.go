package models

import (
	"time"

	"github.com/google/uuid"
)

type ApplicationStatusHistory struct {
	ID            uuid.UUID `json:"id"`
	ApplicationID uuid.UUID `json:"application_id"`
	Status        string    `json:"status"`
	Notes         *string   `json:"notes,omitempty"`
	ChangedAt     time.Time `json:"changed_at"`
}
