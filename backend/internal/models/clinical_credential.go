package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProfessionType string

const (
	ProfDoctor     ProfessionType = "DOCTOR"
	ProfNurse      ProfessionType = "NURSE"
	ProfPharmacist ProfessionType = "PHARMACIST"
	ProfMidwife    ProfessionType = "MIDWIFE"
	ProfOther      ProfessionType = "OTHER"
)

type ClinicalScopeCategory string

const (
	ScopeCategoryMedical  ClinicalScopeCategory = "MEDICAL"
	ScopeCategoryDental   ClinicalScopeCategory = "DENTAL"
	ScopeCategoryNursing  ClinicalScopeCategory = "NURSING"
	ScopeCategoryPharmacy ClinicalScopeCategory = "PHARMACY"
)

type MasterClinicalScope struct {
	ID          uuid.UUID             `gorm:"type:uuid;primaryKey" json:"id"`
	Code        string                `gorm:"type:varchar(50);not null;uniqueIndex:idx_master_clinical_scopes_code,where:deleted_at IS NULL" json:"code"`
	Name        string                `gorm:"type:varchar(100);not null" json:"name"`
	Category    ClinicalScopeCategory `gorm:"type:varchar(30);not null;default:'MEDICAL';index" json:"category"`
	Description string                `gorm:"type:text;default:''" json:"description"`
	IsActive    bool                  `gorm:"type:boolean;default:true;index" json:"is_active"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type StaffClinicalCredential struct {
	ID                uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID            uuid.UUID      `gorm:"type:uuid;not null;index:idx_staff_cred" json:"user_id"`
	ProfessionType    ProfessionType `gorm:"type:varchar(30);not null;index:idx_staff_cred" json:"profession_type"`
	CredentialType    string         `gorm:"type:varchar(50);not null;index:idx_staff_cred" json:"credential_type"`
	ClinicalScopeID   uuid.UUID      `gorm:"type:uuid;not null;index:idx_staff_cred" json:"clinical_scope_id"`
	CertificateNumber string         `gorm:"type:varchar(100);not null;index" json:"certificate_number"`
	ValidFrom         time.Time      `gorm:"type:date;not null" json:"valid_from"`
	ValidUntil        time.Time      `gorm:"type:date;not null;index" json:"valid_until"`
	Issuer            string         `gorm:"type:varchar(100);not null" json:"issuer"`
	IsVerified        bool           `gorm:"type:boolean;default:false;not null;index" json:"is_verified"`
	VerifiedBy        *uuid.UUID     `gorm:"type:uuid;index" json:"verified_by,omitempty"`
	VerifiedAt        *time.Time     `gorm:"type:timestamptz" json:"verified_at,omitempty"`
	RevokeReason      string         `gorm:"type:varchar(255);default:''" json:"revoke_reason"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	User          *User                `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
	Verifier      *User                `gorm:"foreignKey:VerifiedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"verifier,omitempty"`
	ClinicalScope *MasterClinicalScope `gorm:"foreignKey:ClinicalScopeID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"clinical_scope,omitempty"`
}
