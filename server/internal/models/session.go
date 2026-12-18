package models

import "time"

// Session is an issued access token. Web cookie sessions and Jellyfin client
// tokens both live here; only the SHA-256 hash of the token is stored.
type Session struct {
	ID             string `gorm:"primaryKey;size:36"`
	TokenHash      string `gorm:"uniqueIndex;not null"`
	UserID         string `gorm:"index;not null;size:36"`
	User           User   `gorm:"constraint:OnDelete:CASCADE"`
	Client         string
	DeviceName     string
	DeviceID       string
	AppVersion     string
	CreatedAt      time.Time
	LastActivityAt time.Time
	// ExpiresAt is nil for sessions that never expire (Jellyfin tokens).
	ExpiresAt *time.Time
}
