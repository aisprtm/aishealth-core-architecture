package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PrimaryBase enforces automatic UUIDv7 primary keys across entities.
type PrimaryBase struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
}

func (p *PrimaryBase) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		newID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("CRITICAL_UUIDV7_FAILURE: failed to generate UUIDv7: %w", err)
		}
		p.ID = newID
	}
	return nil
}

// AuditBase enforces non-repudiation audit columns on every write operation.
type AuditBase struct {
	CreatedBy uuid.UUID `gorm:"type:uuid;index" json:"created_by"`
	UpdatedBy uuid.UUID `gorm:"type:uuid;index" json:"updated_by"`
}

func getUserIDFromContext(tx *gorm.DB) uuid.UUID {
	if val, ok := tx.Get("userID"); ok {
		if uid, valid := val.(uuid.UUID); valid && uid != uuid.Nil {
			return uid
		}
		if str, valid := val.(string); valid {
			if uid, err := uuid.Parse(str); err == nil && uid != uuid.Nil {
				return uid
			}
		}
	}

	if ctx := tx.Statement.Context; ctx != nil {
		if val := ctx.Value("userID"); val != nil {
			if uid, valid := val.(uuid.UUID); valid && uid != uuid.Nil {
				return uid
			}
			if str, valid := val.(string); valid {
				if uid, err := uuid.Parse(str); err == nil && uid != uuid.Nil {
					return uid
				}
			}
		}
	}

	return uuid.Nil
}

func (b *AuditBase) BeforeCreate(tx *gorm.DB) error {
	actorID := getUserIDFromContext(tx)
	if actorID != uuid.Nil {
		b.CreatedBy = actorID
		b.UpdatedBy = actorID
		return nil
	}

	if isSystem, ok := tx.Get("system_operation"); ok && isSystem.(bool) {
		return nil
	}

	if b.CreatedBy != uuid.Nil {
		if b.UpdatedBy == uuid.Nil {
			b.UpdatedBy = b.CreatedBy
		}
		return nil
	}

	return fmt.Errorf("AUDIT_HARD_STOP: insert rejected because actorID is missing from GORM context/session")
}

func (b *AuditBase) BeforeUpdate(tx *gorm.DB) error {
	actorID := getUserIDFromContext(tx)
	if actorID != uuid.Nil {
		b.UpdatedBy = actorID
		return nil
	}

	if isSystem, ok := tx.Get("system_operation"); ok && isSystem.(bool) {
		return nil
	}

	return fmt.Errorf("AUDIT_HARD_STOP: update rejected because actorID is missing from GORM context/session")
}

type FullAuditModel struct {
	PrimaryBase
	AuditBase
	CreatedAt time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
