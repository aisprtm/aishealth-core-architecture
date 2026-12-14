package pharmacy

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"simrs-backend/internal/utils"
)

type LocationStockDTO struct {
	Location string `json:"location"`
	Stock    int    `json:"stock"`
}

type RequestRevisionInput struct {
	Category string `json:"category" binding:"required"`
	Note     string `json:"note" binding:"required"`
}

type OutpatientQueueItemDTO struct {
	ID             uuid.UUID          `json:"id"`
	MedicineID     uuid.UUID          `json:"medicine_id"`
	Name           string             `json:"name"`
	Price          decimal.Decimal    `json:"price"`
	Qty            float64            `json:"qty"`
	Note           string             `json:"note"`
	RacikanName    string             `json:"racikan_name"`
	PrimaryStock   int                `json:"primary_stock"`
	LocationStocks []LocationStockDTO `json:"location_stocks"`
}

type OutpatientQueueDTO struct {
	ID            uuid.UUID                `json:"id"`
	InvoiceNumber string                   `json:"invoice_number"`
	CreatedAt     time.Time                `json:"created_at"`
	PatientName   string                   `json:"patient_name"`
	DoctorName    string                   `json:"doctor_name"`
	VisitDate     string                   `json:"visit_date"`
	Diagnosis     string                   `json:"diagnosis"`
	Status        string                   `json:"status"`
	Medicines     []OutpatientQueueItemDTO `json:"medicines"`
}

type InpatientQueueItemDTO struct {
	MedicineName string  `json:"medicine_name"`
	Quantity     float64 `json:"quantity"`
	Notes        string  `json:"notes"`
	DoseUnit     string  `json:"dose_unit"`
}

type InpatientQueueDTO struct {
	ID          uuid.UUID               `json:"id"`
	PatientName string                  `json:"patient_name"`
	WardName    string                  `json:"ward_name"`
	BedNumber   string                  `json:"bed_number"`
	TimeOrdered string                  `json:"time_ordered"`
	Items       []InpatientQueueItemDTO `json:"items"`
}

type DispenseResult struct {
	MedicineID   uuid.UUID            `json:"medicine_id"`
	MedicineCode string               `json:"medicine_code"`
	Quantity     int                  `json:"quantity"`
	BatchInfo    utils.DispensedBatch `json:"batch_info"`
}

type DispenseAuditPayloadDTO struct {
	Event            string     `json:"event"`
	PrescriptionID   uuid.UUID  `json:"prescription_id"`
	MedicalRecordID  *uuid.UUID `json:"medical_record_id,omitempty"`
	OperatorID       uuid.UUID  `json:"operator_id,omitempty"`
	OperatorName     string     `json:"operator_name,omitempty"`
	PharmacistID     uuid.UUID  `json:"pharmacist_id,omitempty"`
	RevisionCategory string     `json:"revision_category,omitempty"`
	PharmacistNote   string     `json:"pharmacist_note,omitempty"`
	Timestamp        time.Time  `json:"timestamp"`
}

type DispensePrescriptionInput struct {
	AuthPIN string `json:"auth_pin"`
}
