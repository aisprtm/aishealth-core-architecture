package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MasterDrugClass struct {
	ID                     uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Code                   string         `gorm:"type:varchar(50);not null;uniqueIndex" json:"code"`
	Name                   string         `gorm:"type:varchar(100);not null" json:"name"`
	Description            string         `gorm:"type:text" json:"description"`
	IsRetailAllowed        bool           `gorm:"not null;default:false;index" json:"is_retail_allowed"`
	RequiresPrescription   bool           `gorm:"not null;default:true" json:"requires_prescription"`
	IsNarcoticPsychotropic bool           `gorm:"not null;default:false" json:"is_narcotic_psychotropic"`
	IsSystemDefault        bool           `gorm:"not null;default:false" json:"is_system_default"`

	AuditBase
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
