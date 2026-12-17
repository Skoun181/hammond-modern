package db

import "time"

// Passkey stores the complete WebAuthn credential record, scoped to its RP.
// The private key remains on the authenticator.
type Passkey struct {
	Key        string    `gorm:"primaryKey;size:64" json:"-"`
	RPID       string    `gorm:"index;not null" json:"-"`
	UserID     string    `gorm:"index;not null" json:"-"`
	Credential []byte    `gorm:"not null" json:"-"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"createdAt"`
}
