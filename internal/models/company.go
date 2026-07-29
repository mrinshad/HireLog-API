package models

import (
	"time"
	"github.com/google/uuid"
)

type Company struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Website        *string   `json:"website,omitempty"`
	CareerPageURL  *string   `json:"career_page_url,omitempty"`
	ContactPageURL *string   `json:"contact_page_url,omitempty"`
	Location       *string   `json:"location,omitempty"`
	RecruiterName  *string   `json:"recruiter_name,omitempty"`
	HREmail        *string   `json:"hr_email,omitempty"`
	OtherEmails    []string  `json:"other_emails,omitempty"`
	Notes          *string   `json:"notes,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}