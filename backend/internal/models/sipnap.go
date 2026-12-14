package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type SipnapDrugCategory string

const (
	SipnapCategoryNarkotika    SipnapDrugCategory = "NARKOTIKA"
	SipnapCategoryPsikotropika SipnapDrugCategory = "PSIKOTROPIKA"
	SipnapCategoryPrekursor    SipnapDrugCategory = "PREKURSOR"
	SipnapCategoryOOT          SipnapDrugCategory = "OBAT_OBAT_TERTENTU"
)

type SipnapReport struct {
	ID                   uuid.UUID          `gorm:"type:uuid;primaryKey" json:"id"`
	BranchID             *uuid.UUID         `gorm:"type:uuid;index;index:idx_sipnap_branch_period_status,priority:1" json:"branch_id,omitempty"`
	TransactionID        uuid.UUID          `gorm:"type:uuid;not null;index" json:"transaction_id"`
	InvoiceNumber        string             `gorm:"type:varchar(64);not null;index" json:"invoice_number"`
	DispenseDate         time.Time          `gorm:"type:timestamptz;not null;index" json:"dispense_date"`
	MedicineID           uuid.UUID          `gorm:"type:uuid;not null;index" json:"medicine_id"`
	MedicineName         string             `gorm:"type:varchar(255);not null" json:"medicine_name"`
	ActiveIngredient     string             `gorm:"type:varchar(150)" json:"active_ingredient"`
	DosageForm           string             `gorm:"type:varchar(50)" json:"dosage_form"`
	Unit                 string             `gorm:"type:varchar(20);not null" json:"unit"`
	Quantity             decimal.Decimal    `gorm:"type:numeric(12,2);not null" json:"quantity"`
	BatchNumber          string             `gorm:"type:varchar(50)" json:"batch_number"`
	DrugCategory         SipnapDrugCategory `gorm:"type:varchar(30);not null;index" json:"drug_category"`
	PrescriptionNo       string             `gorm:"type:varchar(100);not null;index" json:"prescription_no"`
	DoctorName           string             `gorm:"type:varchar(150);not null" json:"doctor_name"`
	DoctorSIP            string             `gorm:"type:varchar(100)" json:"doctor_sip"`
	OriginClinic         string             `gorm:"type:varchar(150)" json:"origin_clinic"`
	PrescriptionImageURL string             `gorm:"type:text" json:"prescription_image_url"`
	PatientName          string             `gorm:"type:varchar(150);not null" json:"patient_name"`
	PatientNIK           string             `gorm:"type:varchar(30)" json:"patient_nik"`
	PatientAddress       string             `gorm:"type:text" json:"patient_address"`
	PharmacistID         uuid.UUID          `gorm:"type:uuid;not null;index" json:"pharmacist_id"`
	PharmacistName       string             `gorm:"type:varchar(150);not null" json:"pharmacist_name"`
	PharmacistSIPA       string             `gorm:"type:varchar(100)" json:"pharmacist_sipa"`
	ReportMonth          int                `gorm:"not null;index;index:idx_sipnap_branch_period_status,priority:3" json:"report_month"`
	ReportYear           int                `gorm:"not null;index;index:idx_sipnap_branch_period_status,priority:2" json:"report_year"`
	IsReported           bool               `gorm:"default:false;index;index:idx_sipnap_branch_period_status,priority:4" json:"is_reported"`
	ReportedAt           *time.Time         `gorm:"type:timestamptz" json:"reported_at,omitempty"`
	BAPNumber            string             `gorm:"type:varchar(100);index" json:"bap_number,omitempty"`

	AuditBase
	CreatedAt time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
