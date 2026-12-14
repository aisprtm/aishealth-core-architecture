package models

import (
	"time"

	"simrs-backend/internal/constants"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Transaction struct {
	ID              uuid.UUID             `gorm:"type:uuid;primaryKey" json:"id"`
	BranchID        *uuid.UUID            `gorm:"type:uuid;index" json:"branch_id,omitempty"`
	MedicalRecordID *uuid.UUID            `gorm:"type:uuid;index" json:"medical_record_id,omitempty"`
	MedicalRecord   *MedicalRecord        `gorm:"foreignKey:MedicalRecordID" json:"medical_record,omitempty"`
	InvoiceNumber   string                `gorm:"type:varchar(50);not null;index" json:"invoice_number"`
	CurrencyCode    string                `gorm:"type:varchar(3);not null;default:'IDR'" json:"currency_code"`
	TotalMedicine   decimal.Decimal       `gorm:"type:numeric(18,4);not null;default:0" json:"total_medicine"`
	TotalService    decimal.Decimal       `gorm:"type:numeric(18,4);not null;default:0" json:"total_service"`
	TotalHPP        decimal.Decimal       `gorm:"type:numeric(18,4);not null;default:0" json:"total_hpp"`
	GrandTotal      decimal.Decimal       `gorm:"type:numeric(18,4);not null;default:0" json:"grand_total"`
	TaxAmount       decimal.Decimal       `gorm:"type:numeric(18,4);not null;default:0" json:"tax_amount"`
	PaymentMethod   string                `gorm:"type:varchar(50);default:'CASH'" json:"payment_method"`
	Status          string                `gorm:"type:varchar(30);default:'DRAFT';index" json:"status"`
	CashierID       *uuid.UUID            `gorm:"type:uuid;index" json:"cashier_id,omitempty"`
	Cashier         *User                 `gorm:"foreignKey:CashierID" json:"cashier,omitempty"`
	Details         []TransactionDetail   `gorm:"foreignKey:TransactionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"details"`
	AuditBase
	CreatedAt       time.Time             `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time             `gorm:"not null" json:"updated_at"`
	DeletedAt       gorm.DeletedAt        `gorm:"index" json:"-"`
	PayerType       constants.PayerType   `gorm:"type:varchar(30);not null;default:'UMUM';index" json:"payer_type"`
	TariffClass     constants.TariffClass `gorm:"type:varchar(30);not null;default:'Kelas 3';index" json:"tariff_class"`
}

type TransactionDetail struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	TransactionID   uuid.UUID       `gorm:"type:uuid;not null;index" json:"transaction_id"`
	MasterTarifID   *uuid.UUID      `gorm:"type:uuid;index" json:"master_tarif_id,omitempty"`
	TarifKomponenID *uuid.UUID      `gorm:"type:uuid;index" json:"tarif_komponen_id,omitempty"`
	PelaksanaID     *uuid.UUID      `gorm:"type:uuid;index" json:"pelaksana_id,omitempty"`
	Pelaksana       *User           `gorm:"foreignKey:PelaksanaID" json:"pelaksana,omitempty"`
	ItemName        string          `gorm:"type:varchar(255);not null" json:"item_name"`
	Quantity        decimal.Decimal `gorm:"type:numeric(12,4);not null;default:1" json:"quantity"`
	Satuan          string          `gorm:"type:varchar(50)" json:"satuan"`
	HargaSatuan     decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"harga_satuan"`
	SubTotal        decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"sub_total"`
	HPP             decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"hpp"`
	JasaSarana      decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"jasa_sarana"`
	JasaPelayanan   decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"jasa_pelayanan"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
