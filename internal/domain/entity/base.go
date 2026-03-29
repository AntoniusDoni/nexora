package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// IDField contains UUID primary key - embed at top of struct.
type IDField struct {
	ID string `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
}

// BeforeCreate generates UUID if empty.
func (f *IDField) BeforeCreate(tx *gorm.DB) error {
	if f.ID == "" {
		f.ID = uuid.New().String()
	}
	return nil
}

// TimestampFields contains timestamp fields - embed at bottom of struct.
type TimestampFields struct {
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// AuditFields contains audit fields for tracking who created/updated.
type AuditFields struct {
	CreatedBy *string `json:"created_by,omitempty" gorm:"type:uuid"`
	UpdatedBy *string `json:"updated_by,omitempty" gorm:"type:uuid"`
}

// IsDeleted checks if the record is soft deleted.
func (t *TimestampFields) IsDeleted() bool {
	return t.DeletedAt.Valid
}
