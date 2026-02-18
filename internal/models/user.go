// internal/models/user.go
package models

import (
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

type User struct {
    ID                uuid.UUID `gorm:"type:uuid;primaryKey"` // UUID primary key
    Email             string    `gorm:"uniqueIndex"`
    PasswordHash      string
	Username		  string
    Plan              string
    BillingCycle      string
    AmountPaid        int
    SubscriptionActive bool
    CreatedAt         time.Time
    UpdatedAt         time.Time
    DeletedAt         gorm.DeletedAt `gorm:"index"`
}

// BeforeCreate hook to auto-generate UUID
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
    if u.ID == uuid.Nil {
        u.ID = uuid.New()
    }
    return
}
