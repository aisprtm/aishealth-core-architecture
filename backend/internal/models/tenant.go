package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TenantProfile struct {
	ID                      uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	Name                    string          `gorm:"type:varchar(255);not null" json:"name"`
	FaskesType              string          `gorm:"type:varchar(50);not null;default:'RS'" json:"faskes_type"`
	CurrencyCode            string          `gorm:"type:varchar(10);not null;default:'IDR'" json:"currency_code"`
	UseCentralizedLiveQueue bool            `gorm:"default:true;not null" json:"use_centralized_live_queue"`
	RequireExternalRxPhoto  bool            `gorm:"default:false;not null" json:"require_external_rx_photo"`
	IsTaxEnabled            bool            `gorm:"column:is_tax_enabled;not null;default:true" json:"is_tax_enabled"`
	TaxName                 string          `gorm:"column:tax_name;type:varchar(50);not null;default:'PPN'" json:"tax_name"`
	TaxRate                 decimal.Decimal `gorm:"column:tax_rate;type:numeric(7,4);not null;default:0.1100" json:"tax_rate"`
	TaxIDNumber             string          `gorm:"column:tax_id_number;type:varchar(50);default:''" json:"tax_id_number"`

	AuditBase
	CreatedAt          time.Time `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt          time.Time `gorm:"type:timestamptz;not null" json:"updated_at"`
	DefaultTariffClass string    `gorm:"type:varchar(30);not null;default:'Kelas 3'" json:"default_tariff_class"`
	DefaultPayerType   string    `gorm:"type:varchar(30);not null;default:'UMUM'" json:"default_payer_type"`
}

type ClinicBranch struct {
	PrimaryBase
	Code           string  `gorm:"type:varchar(20);not null" json:"code"`
	Name           string  `gorm:"type:varchar(100);not null" json:"name"`
	Timezone       string  `gorm:"type:varchar(50);not null;default:'Asia/Jakarta'" json:"timezone"`
	IsHeadquarters bool    `gorm:"default:false;not null" json:"is_headquarters"`
	IsActive       bool    `gorm:"default:true;not null" json:"is_active"`
	CountryCode    string  `gorm:"type:varchar(2);not null;default:'ID';index" json:"country_code"`
	Province       string  `gorm:"type:varchar(100);not null;default:'';index" json:"province"`
	City           string  `gorm:"type:varchar(100);not null;default:'';index" json:"city"`
	District       string  `gorm:"type:varchar(100);default:''" json:"district"`
	PostalCode     string  `gorm:"type:varchar(20);default:''" json:"postal_code"`
	Address        string  `gorm:"type:text;default:''" json:"address"`
	Latitude       float64 `gorm:"type:numeric(10,7);not null;default:0" json:"latitude"`
	Longitude      float64 `gorm:"type:numeric(10,7);not null;default:0" json:"longitude"`

	AuditBase
	CreatedAt time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type TenantIntegration struct {
	PrimaryBase
	TenantID                uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	AIProvider              string    `gorm:"type:varchar(30);not null;default:'GEMINI'" json:"ai_provider"`
	AIModel                 string    `gorm:"type:varchar(100);not null;default:'gemini-2.0-flash'" json:"ai_model"`
	AIBaseURL               string    `gorm:"type:varchar(255);not null;default:''" json:"ai_base_url"`
	AIAPIKey                string    `gorm:"type:text;serializer:aes" json:"ai_api_key"`
	IsAIEnabled             bool      `gorm:"not null;default:true" json:"is_ai_enabled"`
	BPJSMode                string    `gorm:"type:varchar(20);not null;default:'DEVELOPMENT'" json:"bpjs_mode"`
	BPJSBaseURL             string    `gorm:"type:varchar(255);not null;default:''" json:"bpjs_base_url"`
	BPJSConsID              string    `gorm:"type:varchar(50);not null;default:''" json:"bpjs_cons_id"`
	BPJSSecretKey           string    `gorm:"type:text;serializer:aes" json:"bpjs_secret_key"`
	BPJSUserKey             string    `gorm:"type:text;serializer:aes" json:"bpjs_user_key"`
	IsBPJSEnabled           bool      `gorm:"not null;default:false" json:"is_bpjs_enabled"`
	SatuSehatMode           string    `gorm:"type:varchar(20);not null;default:'DEVELOPMENT'" json:"satusehat_mode"`
	SatuSehatBaseURL        string    `gorm:"type:varchar(255);not null;default:''" json:"satusehat_base_url"`
	SatuSehatAuthURL        string    `gorm:"type:varchar(255);not null;default:''" json:"satusehat_auth_url"`
	SatuSehatClientID       string    `gorm:"type:varchar(100);not null;default:''" json:"satusehat_client_id"`
	SatuSehatClientSecret   string    `gorm:"type:text;serializer:aes" json:"satusehat_client_secret"`
	SatuSehatOrganizationID string    `gorm:"type:varchar(100);not null;default:''" json:"satusehat_organization_id"`
	IsSatuSehatEnabled      bool      `gorm:"not null;default:false" json:"is_satusehat_enabled"`

	AuditBase
	CreatedAt time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
