package domain

import "time"

// User represents an authenticated CDI platform operator or clinician.
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	FullName     string    `json:"fullName"`
	Role         string    `json:"role"` // CDI_SPECIALIST, AUDITOR, CODING_LEAD, PROVIDER, ADMIN
	PasswordHash      string    `json:"-"`
	TOTPSecret        string    `json:"-"`
	TOTPEnabled       bool      `json:"totpEnabled"`
	RecoveryCodesJSON string    `json:"-"`
	IsSuperuser       bool      `json:"isSuperuser"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}
