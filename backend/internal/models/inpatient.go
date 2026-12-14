package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Ward struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	Name          string          `gorm:"type:varchar(100);not null" json:"name"`
	Class         string          `gorm:"type:varchar(50);not null;index" json:"class"`
	PricePerDay   decimal.Decimal `gorm:"type:numeric(15,2);not null;default:0" json:"price_per_day"`
	Gender        string          `gorm:"type:varchar(20);default:'Campur'" json:"gender"`
	Location      string          `gorm:"type:varchar(255)" json:"location"`
	Capacity      int             `gorm:"type:int;default:0" json:"capacity"`
	Status        string          `gorm:"type:varchar(50);default:'Aktif';index" json:"status"`
	Building      string          `gorm:"type:varchar(100);default:'Main Building'" json:"building"`
	Floor         int             `gorm:"type:int;default:1" json:"floor"`
	BuildingOrder int             `gorm:"type:int;default:1" json:"building_order"`
	FloorPlanURL  string          `gorm:"type:varchar(255);default:''" json:"floor_plan_url"`
	Beds          []Bed           `gorm:"foreignKey:WardID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"beds"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Bed struct {
	ID             uuid.UUID    `gorm:"type:uuid;primaryKey" json:"id"`
	WardID         uuid.UUID    `gorm:"type:uuid;not null;index;index:idx_ward_bed_unique,priority:1" json:"ward_id"`
	Ward           Ward         `gorm:"foreignKey:WardID" json:"ward"`
	BedNumber      string       `gorm:"type:varchar(50);not null;index:idx_ward_bed_unique,priority:2" json:"bed_number"`
	Status         string       `gorm:"type:varchar(30);default:'available';index" json:"status"`
	PatientID      *uuid.UUID   `gorm:"type:uuid;index" json:"patient_id,omitempty"`
	Patient        *Patient     `gorm:"foreignKey:PatientID" json:"patient,omitempty"`
	Type           string       `gorm:"type:varchar(50);default:'Manual'" json:"type"`
	Condition      string       `gorm:"type:varchar(50);default:'Baik'" json:"condition"`
	Facilities     string       `gorm:"type:varchar(255);default:'Standar'" json:"facilities"`
	WalkOrder      int          `gorm:"type:int;default:0" json:"walk_order"`
	CoordX         float64      `gorm:"type:numeric(6,2);default:0" json:"coord_x"`
	CoordY         float64      `gorm:"type:numeric(6,2);default:0" json:"coord_y"`
	DirectionsNote string       `gorm:"type:text;default:''" json:"directions_note"`
	NodeID         *uuid.UUID   `gorm:"type:uuid;index" json:"node_id,omitempty"`
	Node           *HallwayNode `gorm:"foreignKey:NodeID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"node,omitempty"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type InpatientAdmission struct {
	ID                  uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID           uuid.UUID           `gorm:"type:uuid;not null;index;index:idx_admission_patient_status,priority:1" json:"patient_id"`
	Patient             Patient             `gorm:"foreignKey:PatientID" json:"patient"`
	DoctorID            uuid.UUID           `gorm:"type:uuid;not null;index" json:"doctor_id"`
	Doctor              User                `gorm:"foreignKey:DoctorID" json:"doctor"`
	BedID               uuid.UUID           `gorm:"type:uuid;not null;index" json:"bed_id"`
	Bed                 Bed                 `gorm:"foreignKey:BedID" json:"bed"`
	CheckInTime         time.Time           `gorm:"not null;index" json:"check_in_time"`
	CheckOutTime        *time.Time          `gorm:"index" json:"check_out_time,omitempty"`
	Status              string              `gorm:"type:varchar(30);default:'active';index;index:idx_admission_patient_status,priority:2" json:"status"`
	InitialDiagnosis    string              `gorm:"type:text;serializer:aes" json:"initial_diagnosis"`
	FinalDiagnosis      string              `gorm:"type:text;serializer:aes" json:"final_diagnosis"`
	IsFallRisk          bool                `gorm:"default:false" json:"is_fall_risk"`
	IsContactPrecaution bool                `gorm:"default:false" json:"is_contact_prec"`
	IsDNR               bool                `gorm:"default:false" json:"is_dnr"`
	DietType            string              `gorm:"type:varchar(100);default:'Standard Diet'" json:"diet_type"`
	DietNotes           string              `gorm:"type:text;serializer:aes" json:"diet_notes"`
	CurrentEWSScore     int                 `gorm:"type:int;default:0" json:"current_ews_score"`
	MotherAdmissionID   *uuid.UUID          `gorm:"type:uuid;index" json:"mother_admission_id,omitempty"`
	MotherAdmission     *InpatientAdmission `gorm:"foreignKey:MotherAdmissionID" json:"mother_admission,omitempty"`
	IsRoomingIn         bool                `gorm:"default:false" json:"is_rooming_in"`
	TotalDays           int                 `gorm:"type:int;default:0" json:"total_days"`
	TotalCost           decimal.Decimal     `gorm:"type:numeric(15,2);not null;default:0" json:"total_cost"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type InpatientQueue struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	MedicalRecordID  uuid.UUID `gorm:"type:uuid;not null;index" json:"medical_record_id"`
	PatientID        uuid.UUID `gorm:"type:uuid;not null;index;index:idx_inpatient_queue_search,priority:1" json:"patient_id"`
	Patient          Patient   `gorm:"foreignKey:PatientID" json:"patient,omitempty"`
	DoctorID         uuid.UUID `gorm:"type:uuid;not null;index" json:"doctor_id"`
	Doctor           User      `gorm:"foreignKey:DoctorID" json:"doctor,omitempty"`
	RecommendedClass string    `gorm:"type:varchar(50);not null" json:"recommended_class"`
	Reason           string    `gorm:"type:text;serializer:aes" json:"reason"`
	Notes            string    `gorm:"type:text;serializer:aes" json:"notes"`
	IsFallRisk       bool      `gorm:"default:false" json:"is_fall_risk"`
	IsContactPrec    bool      `gorm:"default:false" json:"is_contact_prec"`
	Status           string    `gorm:"type:varchar(30);default:'pending';index;index:idx_inpatient_queue_search,priority:2" json:"status"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Consultation struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PatientID          uuid.UUID `gorm:"type:uuid;not null;index" json:"patient_id"`
	AdmissionID        uuid.UUID `gorm:"type:uuid;not null;index" json:"admission_id"`
	RequestingDoctorID uuid.UUID `gorm:"type:uuid;not null;index" json:"requesting_doctor_id"`
	ConsultingDoctorID uuid.UUID `gorm:"type:uuid;not null;index" json:"consulting_doctor_id"`
	RequestReason      string    `gorm:"type:text;serializer:aes" json:"request_reason"`
	ConsultationResult string    `gorm:"type:text;serializer:aes" json:"consultation_result"`
	Status             string    `gorm:"type:varchar(30);default:'Pending';index" json:"status"`

	Patient          Patient `gorm:"foreignKey:PatientID" json:"patient"`
	RequestingDoctor User    `gorm:"foreignKey:RequestingDoctorID" json:"requesting_doctor"`
	ConsultingDoctor User    `gorm:"foreignKey:ConsultingDoctorID" json:"consulting_doctor"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
