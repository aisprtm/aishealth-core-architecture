package models

import (
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Email          string     `gorm:"type:varchar(150);not null;uniqueIndex:idx_users_email_unique,where:deleted_at IS NULL" json:"email"`
	Password       string     `gorm:"type:varchar(255);not null" json:"-"`
	HashedPin      *string    `gorm:"type:varchar(255)" json:"-"`
	FullName       string     `gorm:"type:varchar(150);not null;index" json:"full_name"`
	IhsNumber      *string    `gorm:"type:varchar(50);index" json:"ihs_number,omitempty"`
	SipNumber      *string    `gorm:"type:varchar(50);index" json:"sip_number,omitempty"`
	RoleID         uuid.UUID  `gorm:"type:uuid;not null;index;index:idx_users_branch_role_avail,priority:2" json:"role_id"`
	Role           Role       `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"role"`
	BranchID       *uuid.UUID `gorm:"type:uuid;index;index:idx_users_branch_role_avail,priority:1" json:"branch_id,omitempty"`
	Specialization string     `gorm:"type:varchar(100)" json:"specialization"`
	IsAvailable    bool       `gorm:"default:false;index;index:idx_users_branch_role_avail,priority:3" json:"is_available"`
	FailedAttempts int        `gorm:"type:int;default:0" json:"failed_attempts"`
	LockedUntil    *time.Time `gorm:"index" json:"locked_until,omitempty"`
	AccountStatus  string     `gorm:"type:varchar(20);default:'ACTIVE';index" json:"account_status"`
	AvatarURL      string     `gorm:"type:varchar(255)" json:"avatar_url"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type UserSession struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;index;index:idx_sessions_user_active_exp,priority:1" json:"user_id"`
	SessionUUID string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"session_uuid"`
	IPAddress   string    `gorm:"type:varchar(50)" json:"ip_address"`
	UserAgent   string    `gorm:"type:varchar(255)" json:"user_agent"`
	IsActive    bool      `gorm:"default:true;index;index:idx_sessions_user_active_exp,priority:2" json:"is_active"`
	ExpiresAt   time.Time `gorm:"not null;index;index:idx_sessions_user_active_exp,priority:3" json:"expires_at"`

	CreatedAt time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
}

type WebAuthnCredential struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID          uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	CredentialID    string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"credential_id"`
	PublicKey       string    `gorm:"type:text;not null" json:"public_key"`
	AttestationType string    `gorm:"type:varchar(50)" json:"attestation_type"`
	SignCount       uint32    `gorm:"default:0" json:"sign_count"`

	CreatedAt time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
}

type WebAuthnUserAdapter struct {
	ID          uuid.UUID
	Name        string
	Email       string
	Credentials []webauthn.Credential
}

func (u *WebAuthnUserAdapter) WebAuthnID() []byte               { return u.ID[:] }
func (u *WebAuthnUserAdapter) WebAuthnName() string             { return u.Email }
func (u *WebAuthnUserAdapter) WebAuthnDisplayName() string      { return u.Name }
func (u *WebAuthnUserAdapter) WebAuthnIcon() string             { return "" }
func (u *WebAuthnUserAdapter) WebAuthnCredentials() []webauthn.Credential {
	if u.Credentials == nil {
		return make([]webauthn.Credential, 0)
	}
	return u.Credentials
}
