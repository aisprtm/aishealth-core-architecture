package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScopeHierarchy struct {
	ParentScopeID   uuid.UUID            `gorm:"type:uuid;primaryKey" json:"parent_scope_id"`
	EligibleScopeID uuid.UUID            `gorm:"type:uuid;primaryKey" json:"eligible_scope_id"`
	ParentScope     *MasterClinicalScope `gorm:"foreignKey:ParentScopeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"parent_scope,omitempty"`
	EligibleScope   *MasterClinicalScope `gorm:"foreignKey:EligibleScopeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"eligible_scope,omitempty"`
	CreatedAt       time.Time            `gorm:"not null" json:"created_at"`
	DeletedAt       gorm.DeletedAt       `gorm:"index" json:"-"`
}
