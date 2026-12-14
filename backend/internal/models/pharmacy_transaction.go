package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ExternalPrescriptionMeta struct {
	DoctorName           string `json:"doctor_name"`
	DoctorSIP            string `json:"doctor_sip,omitempty"`
	PrescriptionNo       string `json:"prescription_no"`
	OriginClinic         string `json:"origin_clinic,omitempty"`
	PrescriptionImageURL string `json:"prescription_image_url,omitempty"`
}

type PharmacyTransaction struct {
	ID                   uuid.UUID                   `gorm:"type:uuid;primaryKey" json:"id"`
	BranchID             *uuid.UUID                  `gorm:"type:uuid;index" json:"branch_id,omitempty"`
	InvoiceNumber        string                      `gorm:"type:varchar(50);not null;index" json:"invoice_number"`
	CurrencyCode         string                      `gorm:"type:varchar(3);not null;default:'IDR'" json:"currency_code"`
	GrandTotal           decimal.Decimal             `gorm:"type:numeric(15,2);not null;default:0" json:"grand_total"`
	CashGiven            decimal.Decimal             `gorm:"type:numeric(15,2);not null;default:0" json:"cash_given"`
	ChangeAmount         decimal.Decimal             `gorm:"type:numeric(15,2);not null;default:0" json:"change_amount"`
	TaxAmount            decimal.Decimal             `gorm:"type:numeric(15,2);not null;default:0" json:"tax_amount"`
	TotalService         decimal.Decimal             `gorm:"type:numeric(15,2);not null;default:0" json:"total_service"`
	TotalHPP             decimal.Decimal             `gorm:"type:numeric(15,2);not null;default:0" json:"total_hpp"`
	PaymentMethod        string                      `gorm:"type:varchar(50);default:'CASH'" json:"payment_method"`
	CashierID            *uuid.UUID                  `gorm:"type:uuid;index" json:"cashier_id,omitempty"`
	PharmacistID         *uuid.UUID                  `gorm:"type:uuid;index" json:"pharmacist_id,omitempty"`
	PharmacistName       string                      `gorm:"type:varchar(150);default:''" json:"pharmacist_name"`
	PharmacistSIPA       string                      `gorm:"type:varchar(100);default:''" json:"pharmacist_sipa"`
	VerifiedAt           *time.Time                  `gorm:"type:timestamptz" json:"verified_at,omitempty"`
	VoidedByID           *uuid.UUID                  `gorm:"type:uuid;index" json:"voided_by_id,omitempty"`
	VoidedAt             *time.Time                  `json:"voided_at,omitempty"`
	AuditBase
	CreatedAt            time.Time                   `gorm:"not null" json:"created_at"`
	UpdatedAt            time.Time                   `gorm:"not null" json:"updated_at"`
	DeletedAt            gorm.DeletedAt              `gorm:"index" json:"-"`
	Branch               *ClinicBranch               `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Cashier              *User                       `gorm:"foreignKey:CashierID" json:"cashier,omitempty"`
	Pharmacist           *User                       `gorm:"foreignKey:PharmacistID" json:"pharmacist,omitempty"`
	VoidedBy             *User                       `gorm:"foreignKey:VoidedByID" json:"voided_by,omitempty"`
	Details              []PharmacyTransactionDetail `gorm:"foreignKey:TransactionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"details"`
	ExternalPrescription datatypes.JSON              `gorm:"type:jsonb;default:'{}'" json:"external_prescription,omitempty"`
}

type PharmacyTransactionDetail struct {
	ID            uuid.UUID                        `gorm:"type:uuid;primaryKey" json:"id"`
	TransactionID uuid.UUID                        `gorm:"type:uuid;not null;index" json:"transaction_id"`
	MedicineID    uuid.UUID                        `gorm:"type:uuid;not null;index" json:"medicine_id"`
	Quantity      decimal.Decimal                  `gorm:"type:numeric(10,2);not null;default:1" json:"quantity"`
	Price         decimal.Decimal                  `gorm:"type:numeric(15,2);not null;default:0" json:"price"`
	HPP           decimal.Decimal                  `gorm:"type:numeric(15,2);not null;default:0" json:"hpp"`
	SubTotal      decimal.Decimal                  `gorm:"type:numeric(15,2);not null;default:0" json:"sub_total"`
	AuditBase
	CreatedAt     time.Time                        `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time                        `gorm:"not null" json:"updated_at"`
	DeletedAt     gorm.DeletedAt                   `gorm:"index" json:"-"`
	Medicine      *Medicine                        `gorm:"foreignKey:MedicineID" json:"medicine,omitempty"`
	Batches       []PharmacyTransactionDetailBatch `gorm:"foreignKey:TransactionDetailID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"batches,omitempty"`
}

type PharmacyTransactionDetailBatch struct {
	ID                  uuid.UUID                  `gorm:"type:uuid;primaryKey" json:"id"`
	TransactionDetailID uuid.UUID                  `gorm:"type:uuid;not null;index" json:"transaction_detail_id"`
	BatchID             uuid.UUID                  `gorm:"type:uuid;not null;index" json:"batch_id"`
	Quantity            int                        `gorm:"type:int;not null;default:1" json:"quantity"`
	HPP                 decimal.Decimal            `gorm:"type:numeric(15,2);not null;default:0" json:"hpp"`
	SubTotalHPP         decimal.Decimal            `gorm:"type:numeric(15,2);not null;default:0" json:"sub_total_hpp"`
	AuditBase
	CreatedAt           time.Time                  `gorm:"not null" json:"created_at"`
	UpdatedAt           time.Time                  `gorm:"not null" json:"updated_at"`
	DeletedAt           gorm.DeletedAt             `gorm:"index" json:"-"`
	TransactionDetail   *PharmacyTransactionDetail `gorm:"foreignKey:TransactionDetailID" json:"-"`
	Batch               *MedicineBatch             `gorm:"foreignKey:BatchID;constraint:OnDelete:RESTRICT" json:"batch,omitempty"`
}
