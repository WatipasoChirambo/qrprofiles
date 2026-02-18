package models

import (
	"time"

	"github.com/google/uuid"
)

// Profile represents an individual or company profile
type Profile struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID
	Type           string
	Slug           string    `gorm:"uniqueIndex"`
	DisplayName    string
	Bio            string
	Phone          string
	Website        string
	AvatarURL      string
	CompanyLogoURL string
	CreatedAt      time.Time
}

// QRScan stores analytics about QR code scans
type QRScan struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProfileID uuid.UUID
	IPAddress string
	UserAgent string
	CreatedAt time.Time
}
