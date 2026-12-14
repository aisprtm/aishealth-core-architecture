package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Patient struct {
	ID                      uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	NoRM                    string     `gorm:"type:varchar(30);index:idx_patients_no_rm,where:deleted_at IS NULL" json:"no_rm"`
	NIK                     string     `gorm:"not null;size:16;index" json:"nik"`
	IhsNumber               *string    `gorm:"default:null;size:50;index" json:"ihs_number"`
	FullName                string     `gorm:"not null" json:"full_name"`
	Address                 string     `json:"address"`
	PhoneNumber             string     `json:"phone_number"`
	Gender                  string     `gorm:"type:varchar(25)" json:"gender"`
	BirthDate               time.Time  `json:"birth_date"`
	Allergies               string     `gorm:"type:text" json:"allergies"`
	BloodType               string     `gorm:"type:varchar(5)" json:"blood_type"`
	InsuranceType           string     `gorm:"type:varchar(50);default:'UMUM'" json:"insurance_type"`
	InsuranceNumber         string     `gorm:"type:varchar(100)" json:"insurance_number"`
	InsuranceClass          string     `gorm:"type:varchar(50);default:'KELAS_3'" json:"insurance_class"`
	BpjsReferenceNumber     string     `gorm:"type:varchar(100)" json:"bpjs_reference_number"`
	BpjsReferenceDate       *time.Time `gorm:"type:date" json:"bpjs_reference_date,omitempty"`
	BpjsReferenceExpiryDate *time.Time `gorm:"type:date" json:"bpjs_reference_expiry_date,omitempty"`
	FaskesPerujuk           string     `gorm:"type:varchar(150)" json:"faskes_perujuk"`
	BpjsSEPNumber           string     `gorm:"type:varchar(100)" json:"bpjs_sep_number"`
	BpjsStatus              string     `gorm:"type:varchar(50);default:'BELUM_SEP'" json:"bpjs_status"`
	GlStatus                string     `gorm:"type:varchar(50);default:'NONE'" json:"gl_status"`

	AuditBase
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
	DeletedAt       gorm.DeletedAt          `gorm:"index" json:"-"`
	HomeMedications []PatientHomeMedication `gorm:"foreignKey:PatientID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"home_medications,omitempty"`
}

type PatientHomeMedication struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID  uuid.UUID `gorm:"type:uuid;not null;index" json:"patient_id"`
	Name       string    `json:"name"`
	Signa      string    `json:"signa"`
	Purpose    string    `json:"purpose"`
	Compliance string    `json:"compliance"`
	Status     string    `gorm:"default:'Pending'" json:"status"`

	AuditBase
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
