package models

import (
	"fmt"
	"time"

	"simrs-backend/internal/constants"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type MedicalRecord struct {
	ID                 uuid.UUID             `gorm:"type:uuid;primaryKey" json:"id"`
	BranchID           *uuid.UUID            `gorm:"type:uuid;index" json:"branch_id,omitempty"`
	PatientID          uuid.UUID             `gorm:"type:uuid;not null;index;index:idx_medrec_patient_status,priority:1" json:"patient_id"`
	Patient            Patient               `gorm:"foreignKey:PatientID;references:ID" json:"patient"`
	DoctorID           uuid.UUID             `gorm:"type:uuid;not null;index" json:"doctor_id"`
	Doctor             User                  `gorm:"foreignKey:DoctorID;references:ID" json:"doctor"`
	EncounterID        string                `gorm:"type:varchar(100);index" json:"encounter_id"`
	RoomID             *uuid.UUID            `gorm:"type:uuid;index" json:"room_id,omitempty"`
	Room               *Room                 `gorm:"foreignKey:RoomID" json:"room,omitempty"`
	Complaint          string                `gorm:"type:text;serializer:aes" json:"complaint"`
	PhysicalExam       string                `gorm:"type:text;serializer:aes" json:"physical_exam"`
	Diagnosis          string                `gorm:"type:text;serializer:aes" json:"diagnosis"`
	AnatomyNotes       datatypes.JSON        `gorm:"type:jsonb" json:"anatomy_notes"`
	Action             EncounterAction       `gorm:"type:varchar(50);not null;default:'Antrean'" json:"action"`
	Polyclinic         string                `gorm:"type:varchar(100);index" json:"polyclinic"`
	Status             string                `gorm:"type:varchar(50);default:'waiting';index;index:idx_medrec_patient_status,priority:2" json:"status"`
	CancellationReason string                `gorm:"type:text;serializer:aes" json:"cancellation_reason,omitempty"`
	TriageDeferredBy   *uuid.UUID            `gorm:"type:uuid;index" json:"triage_deferred_by,omitempty"`
	TriageDeferReason  string                `gorm:"type:varchar(255)" json:"triage_defer_reason,omitempty"`
	IsDirectRooming    bool                  `gorm:"type:boolean;default:false" json:"is_direct_rooming"`
	TriageConfirmedBy  *uuid.UUID            `gorm:"type:uuid;index" json:"triage_confirmed_by,omitempty"`
	TriageConfirmedAt  *time.Time            `json:"triage_confirmed_at,omitempty"`
	SpecialtyData      datatypes.JSON        `gorm:"type:jsonb" json:"specialty_data"`
	Sys                int                   `gorm:"type:int;default:0" json:"sys"`
	Dia                int                   `gorm:"type:int;default:0" json:"dia"`
	HR                 int                   `gorm:"type:int;default:0" json:"hr"`
	Temp               float64               `gorm:"type:numeric(5,2);default:0" json:"temp"`
	RR                 int                   `gorm:"type:int;default:0" json:"rr"`
	SpO2               int                   `gorm:"type:int;default:0" json:"spo2"`
	SupplementalOxygen bool                  `gorm:"type:boolean;default:false" json:"supplemental_oxygen"`
	Height             float64               `gorm:"type:numeric(5,2);default:0" json:"height"`
	Weight             float64               `gorm:"type:numeric(5,2);default:0" json:"weight"`
	PainScore          int                   `gorm:"type:int;default:0" json:"pain_score"`
	Consciousness      string                `gorm:"type:varchar(10);default:'CM'" json:"consciousness"`
	Gravida            *int                  `gorm:"type:int" json:"gravida,omitempty"`
	Para               *int                  `gorm:"type:int" json:"para,omitempty"`
	Abortus            *int                  `gorm:"type:int" json:"abortus,omitempty"`
	Hpht               *time.Time            `gorm:"type:date" json:"hpht,omitempty"`
	Hpl                *time.Time            `gorm:"type:date" json:"hpl,omitempty"`
	UsiaKehamilan      *int                  `gorm:"type:int" json:"usia_kehamilan,omitempty"`
	Tfu                *int                  `gorm:"type:int" json:"tfu,omitempty"`
	Djj                *int                  `gorm:"type:int" json:"djj,omitempty"`
	LetakJanin         *string               `gorm:"type:varchar(50)" json:"letak_janin,omitempty"`
	Prescription       Prescription          `gorm:"foreignKey:MedicalRecordID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"prescription"`
	VisitDate          time.Time             `gorm:"not null;index" json:"visit_date"`
	NextVisitDate      *time.Time            `gorm:"type:date" json:"next_visit_date,omitempty"`
	AuditBase
	CreatedAt          time.Time             `gorm:"not null" json:"created_at"`
	UpdatedAt          time.Time             `gorm:"not null" json:"updated_at"`
	DeletedAt          gorm.DeletedAt        `gorm:"index" json:"-"`
	ServiceType        string                `gorm:"type:varchar(50);default:'Rawat Jalan';index" json:"service_type"`
	PayerType          constants.PayerType   `gorm:"type:varchar(30);not null;default:'UMUM';index" json:"payer_type"`
	TariffClass        constants.TariffClass `gorm:"type:varchar(30);not null;default:'Kelas 3';index" json:"tariff_class"`
}

type Prescription struct {
	ID                  uuid.UUID          `gorm:"type:uuid;primaryKey" json:"id"`
	MedicalRecordID     uuid.UUID          `gorm:"type:uuid;not null;index" json:"medical_record_id"`
	Notes               string             `gorm:"type:text" json:"notes"`
	TotalPrice          decimal.Decimal    `gorm:"type:numeric(15,2);not null;default:0" json:"total_price"`
	Status              string             `gorm:"type:varchar(50);default:'pending_pharmacy';index" json:"status"`
	RevisionCategory    string             `gorm:"type:varchar(50)" json:"revision_category,omitempty"`
	PharmacistNote      string             `gorm:"type:text" json:"pharmacist_note,omitempty"`
	PharmacistID        *uuid.UUID         `gorm:"type:uuid;index" json:"pharmacist_id,omitempty"`
	RevisionRequestedAt *time.Time         `json:"revision_requested_at,omitempty"`
	DoctorDecision      string             `gorm:"type:varchar(50)" json:"doctor_decision,omitempty"`
	DoctorJustification string             `gorm:"type:text" json:"doctor_justification,omitempty"`
	RevisionResolvedAt  *time.Time         `json:"revision_resolved_at,omitempty"`
	Items               []PrescriptionItem `gorm:"foreignKey:PrescriptionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"items"`
	AuditBase
	CreatedAt           time.Time          `gorm:"not null" json:"created_at"`
	UpdatedAt           time.Time          `gorm:"not null" json:"updated_at"`
	DeletedAt           gorm.DeletedAt     `gorm:"index" json:"-"`
}

type PrescriptionItem struct {
	ID             uuid.UUID              `gorm:"type:uuid;primaryKey" json:"id"`
	PrescriptionID uuid.UUID              `gorm:"type:uuid;not null;index" json:"prescription_id"`
	MedicineID     uuid.UUID              `gorm:"type:uuid;not null;index" json:"medicine_id"`
	Medicine       Medicine               `gorm:"foreignKey:MedicineID" json:"medicine"`
	Quantity       float64                `gorm:"type:numeric(10,2);not null;default:1" json:"quantity"`
	DoseUnit       string                 `gorm:"type:varchar(50);not null" json:"dose_unit"`
	Notes          string                 `gorm:"type:varchar(255)" json:"notes"`
	RacikanName    string                 `gorm:"type:varchar(100)" json:"racikan_name"`
	PriceAtMoment  decimal.Decimal        `gorm:"type:numeric(15,2);not null;default:0" json:"price_at_moment"`
	HPPAtMoment    decimal.Decimal        `gorm:"type:numeric(15,2);not null;default:0" json:"hpp_at_moment"`
	CoverageType   string                 `gorm:"type:varchar(30);not null;default:'PENJAMIN'" json:"coverage_type"`
	Schedules      []PrescriptionSchedule `gorm:"foreignKey:PrescriptionItemID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"schedules"`
	AuditBase
	CreatedAt      time.Time              `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time              `gorm:"not null" json:"updated_at"`
	DeletedAt      gorm.DeletedAt         `gorm:"index" json:"-"`
}

type PrescriptionSchedule struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	PrescriptionItemID uuid.UUID      `gorm:"type:uuid;not null;index" json:"prescription_item_id"`
	Time               string         `gorm:"type:varchar(10);not null" json:"time"`
	Dose               float64        `gorm:"type:numeric(8,2);not null;default:1" json:"dose"`
	AuditBase
	CreatedAt          time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

type IVFluidOrder struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	MedicalRecordID uuid.UUID      `gorm:"type:uuid;not null;index" json:"medical_record_id"`
	MedicineID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"medicine_id"`
	Medicine        Medicine       `gorm:"foreignKey:MedicineID" json:"medicine"`
	Volume          float64        `gorm:"type:numeric(8,2);not null;default:500" json:"volume"`
	Rate            string         `gorm:"type:varchar(50);not null" json:"rate"`
	Notes           string         `gorm:"type:text" json:"notes"`
	IsAdmixture     bool           `gorm:"default:false" json:"is_admixture"`
	Status          string         `gorm:"type:varchar(50);default:'pending';index" json:"status"`
	AuditBase
	CreatedAt       time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

type CPPT struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"patient_id"`
	AuthorName   string         `gorm:"type:varchar(100);not null" json:"author_name"`
	AuthorRole   string         `gorm:"type:varchar(50);not null;index" json:"author_role"`
	Subjective   string         `gorm:"type:text;serializer:aes" json:"subjective"`
	Objective    string         `gorm:"type:text;serializer:aes" json:"objective"`
	Assessment   string         `gorm:"type:text;serializer:aes" json:"assessment"`
	Plan         string         `gorm:"type:text;serializer:aes" json:"plan"`
	AnatomyNotes datatypes.JSON `gorm:"type:jsonb" json:"anatomy_notes"`
	PncData      datatypes.JSON `gorm:"type:jsonb" json:"pnc_data,omitempty"`
	AuditBase
	CreatedAt    time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type SBARHandover struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"patient_id"`
	Shift          string         `gorm:"type:varchar(20);not null;index" json:"shift"`
	ReporterName   string         `gorm:"type:varchar(100);not null" json:"reporter_name"`
	Situation      string         `gorm:"type:text;serializer:aes" json:"situation"`
	Background     string         `gorm:"type:text;serializer:aes" json:"background"`
	Assessment     string         `gorm:"type:text;serializer:aes" json:"assessment"`
	Recommendation string         `gorm:"type:text;serializer:aes" json:"recommendation"`
	AuditBase
	CreatedAt      time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

type VitalsLog struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"patient_id"`
	NurseName          string         `gorm:"type:varchar(100);not null" json:"nurse_name"`
	Sys                int            `gorm:"type:int;not null;default:0" json:"sys"`
	Dia                int            `gorm:"type:int;not null;default:0" json:"dia"`
	Suhu               float64        `gorm:"type:numeric(5,2);not null;default:0" json:"suhu"`
	Nadi               int            `gorm:"type:int;not null;default:0" json:"nadi"`
	RR                 int            `gorm:"type:int;not null;default:0" json:"rr"`
	SpO2               int            `gorm:"type:int;not null;default:0" json:"spo2"`
	SupplementalOxygen bool           `gorm:"type:boolean;not null;default:false" json:"supplemental_oxygen"`
	Consciousness      string         `gorm:"type:varchar(10);default:'CM'" json:"consciousness"`
	Notes              string         `gorm:"type:varchar(255)" json:"notes"`
	AuditBase
	CreatedAt          time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

func (m *MedicalRecord) BeforeSave(tx *gorm.DB) error {
	if m.Sys < 0 || m.Dia < 0 || m.HR < 0 || m.RR < 0 || m.SpO2 < 0 || m.PainScore < 0 {
		return fmt.Errorf("CLINICAL_GUARDRAIL_BLOCKED: vital signs cannot be negative")
	}
	if m.Temp < 0 || m.Height < 0 || m.Weight < 0 {
		return fmt.Errorf("CLINICAL_GUARDRAIL_BLOCKED: temperature, weight, or height cannot be negative")
	}
	if m.SpO2 > 100 {
		return fmt.Errorf("CLINICAL_GUARDRAIL_BLOCKED: SpO2 cannot exceed 100%%")
	}
	if m.PainScore > 10 {
		return fmt.Errorf("CLINICAL_GUARDRAIL_BLOCKED: pain score cannot exceed 10")
	}
	return nil
}

func (v *VitalsLog) BeforeSave(tx *gorm.DB) error {
	if v.Sys < 0 || v.Dia < 0 || v.Nadi < 0 || v.RR < 0 || v.SpO2 < 0 || v.Suhu < 0 {
		return fmt.Errorf("CLINICAL_GUARDRAIL_BLOCKED: vitals log entry cannot contain negative values")
	}
	if v.SpO2 > 100 {
		return fmt.Errorf("CLINICAL_GUARDRAIL_BLOCKED: SpO2 cannot exceed 100%%")
	}
	return nil
}

func (m *MedicalRecord) BeforeUpdate(tx *gorm.DB) error {
	if m.Action == ActionSelesai || m.Action == ActionPaid {
		if m.Diagnosis == "" {
			return fmt.Errorf("CLINICAL_GUARDRAIL_BLOCKED: action '%s' rejected because ICD-10 diagnosis is required", m.Action)
		}
	}
	return nil
}
