package pharmacy

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"simrs-backend/internal/models"
)

type MedicineInputDTO struct {
	Name             string          `json:"name" binding:"required,max=255"`
	Code             string          `json:"code" binding:"required,max=50"`
	Barcode          string          `json:"barcode" binding:"max=100"`
	ActiveIngredient string          `json:"active_ingredient" binding:"max=150"`
	Strength         string          `json:"strength" binding:"max=50"`
	DosageForm       string          `json:"dosage_form" binding:"max=50"`
	AllergyTags      string          `json:"allergy_tags"`
	DrugClass        string          `json:"drug_class" binding:"max=50"`
	KfaCode          string          `json:"kfa_code" binding:"max=50"`
	BpjsCode         string          `json:"bpjs_code" binding:"max=50"`
	IsFornas         bool            `json:"is_fornas"`
	IsFormulariumRS  bool            `json:"is_formularium_rs"`
	FornasMaxDose    string          `json:"fornas_max_dose"`
	FornasRestriksi  string          `json:"fornas_restriksi"`
	RestrictionRules json.RawMessage `json:"restriction_rules"`
	Price            decimal.Decimal `json:"price" binding:"required"`
	Unit             string          `json:"unit" binding:"required,max=20"`
}

type VerifyMedicineInput struct {
	AuthPIN      string `json:"auth_pin" binding:"required,len=6"`
	ChangeReason string `json:"change_reason"`
}

type MedicineBatchResponseDTO struct {
	ID          uuid.UUID       `json:"id"`
	BatchNumber string          `json:"batch_number"`
	ExpiredDate time.Time       `json:"expired_date"`
	Stock       int             `json:"stock"`
	Location    string          `json:"location"`
	BasePrice   decimal.Decimal `json:"base_price"`
}

type MedicineResponseDTO struct {
	ID               uuid.UUID                  `json:"id"`
	Code             string                     `json:"code"`
	Barcode          string                     `json:"barcode"`
	Name             string                     `json:"name"`
	ActiveIngredient string                     `json:"active_ingredient"`
	Strength         string                     `json:"strength"`
	DosageForm       string                     `json:"dosage_form"`
	AllergyTags      string                     `json:"allergy_tags"`
	DrugClass        string                     `json:"drug_class"`
	KfaCode          string                     `json:"kfa_code"`
	BpjsCode         string                     `json:"bpjs_code"`
	IsFornas         bool                       `json:"is_fornas"`
	IsFormulariumRS  bool                       `json:"is_formularium_rs"`
	FornasMaxDose    string                     `json:"fornas_max_dose"`
	FornasRestriksi  string                     `json:"fornas_restriksi"`
	RestrictionRules json.RawMessage            `json:"restriction_rules"`
	Status           models.MedicineStatus      `json:"status"`
	VerifiedBy       *uuid.UUID                 `json:"verified_by,omitempty"`
	VerifiedAt       *time.Time                 `json:"verified_at,omitempty"`
	Stock            int                        `json:"total_stock"`
	Price            decimal.Decimal            `json:"price"`
	Unit             string                     `json:"unit"`
	Batches          []MedicineBatchResponseDTO `json:"batches"`
}

type MedicineSearchDTO struct {
	ID               uuid.UUID       `json:"id"`
	Code             string          `json:"code"`
	Name             string          `json:"name"`
	ActiveIngredient string          `json:"active_ingredient"`
	Strength         string          `json:"strength"`
	DosageForm       string          `json:"dosage_form"`
	Unit             string          `json:"unit"`
	DrugClass        string          `json:"drug_class"`
	IsRetailAllowed  bool            `json:"is_retail_allowed"`
	Price            decimal.Decimal `json:"price"`
	AllergyTags      string          `json:"allergy_tags"`
	Stock            int             `json:"stock"`
	TotalStock       int             `json:"total_stock"`
	LocationRack     string          `json:"location_rack"`
	IsFornas         bool            `json:"is_fornas"`
	IsFormulariumRS  bool            `json:"is_formularium_rs"`
	FornasMaxDose    string          `json:"fornas_max_dose"`
	FornasRestriksi  string          `json:"fornas_restriksi"`
	RestrictionRules json.RawMessage `json:"restriction_rules,omitempty"`
}

type MedicineSubstituteDTO struct {
	ID               uuid.UUID       `json:"id"`
	Name             string          `json:"name"`
	ActiveIngredient *string         `json:"active_ingredient"`
	Strength         *string         `json:"strength"`
	DosageForm       *string         `json:"dosage_form"`
	Price            decimal.Decimal `json:"price"`
	AllergyTags      *string         `json:"allergy_tags"`
	Stock            int             `json:"stock"`
	LocationRack     *string         `json:"location_rack"`
}

type AISyncUpdateDTO struct {
	ID               uuid.UUID `json:"id" binding:"required"`
	ActiveIngredient string    `json:"active_ingredient"`
	AllergyTags      string    `json:"allergy_tags"`
}

type AISyncResponseDTO struct {
	UpdatedCount int `json:"updated_count"`
}

type RegionalStockItemDTO struct {
	BranchID       uuid.UUID `json:"branch_id"`
	BranchCode     string    `json:"branch_code"`
	BranchName     string    `json:"branch_name"`
	BranchCity     string    `json:"branch_city"`
	BranchTimezone string    `json:"branch_timezone"`
	DistanceKM     float64   `json:"distance_km"`
	MedicineID     uuid.UUID `json:"medicine_id"`
	MedicineCode   string    `json:"medicine_code"`
	MedicineName   string    `json:"medicine_name"`
	BatchNumber    string    `json:"batch_number"`
	Stock          int       `json:"stock"`
	ExpiredDate    time.Time `json:"expired_date"`
	Location       string    `json:"location"`
}

type PharmacyMedicineAuditPayloadDTO struct {
	Event            string     `json:"event"`
	MedicineID       *uuid.UUID `json:"medicine_id,omitempty"`
	Name             string     `json:"name,omitempty"`
	Code             string     `json:"code,omitempty"`
	IsFornas         *bool      `json:"is_fornas,omitempty"`
	RestrictionRules string     `json:"restriction_rules,omitempty"`
	TotalItems       int        `json:"total_items,omitempty"`
	VerifiedBy       *uuid.UUID `json:"verified_by,omitempty"`
	ChangeReason     string     `json:"change_reason,omitempty"`
	ActorID          uuid.UUID  `json:"actor_id"`
	Timestamp        time.Time  `json:"timestamp"`
}

func MapMedicineToResponseDTO(m models.Medicine) MedicineResponseDTO {
	batches := make([]MedicineBatchResponseDTO, 0, len(m.Batches))
	for _, b := range m.Batches {
		batches = append(batches, MedicineBatchResponseDTO{
			ID:          b.ID,
			BatchNumber: b.BatchNumber,
			ExpiredDate: b.ExpiredDate,
			Stock:       b.Stock,
			Location:    b.Location,
			BasePrice:   b.BasePrice,
		})
	}

	var rulesJSON json.RawMessage
	if len(m.RestrictionRules) > 0 {
		rulesJSON = json.RawMessage(m.RestrictionRules)
	} else {
		rulesJSON = json.RawMessage("{}")
	}

	return MedicineResponseDTO{
		ID:               m.ID,
		Code:             m.Code,
		Barcode:          m.Barcode,
		Name:             m.Name,
		ActiveIngredient: m.ActiveIngredient,
		Strength:         m.Strength,
		DosageForm:       m.DosageForm,
		AllergyTags:      m.AllergyTags,
		DrugClass:        m.DrugClass,
		KfaCode:          m.KfaCode,
		BpjsCode:         m.BpjsCode,
		IsFornas:         m.IsFornas,
		IsFormulariumRS:  m.IsFormulariumRS,
		FornasMaxDose:    m.FornasMaxDose,
		FornasRestriksi:  m.FornasRestriksi,
		RestrictionRules: rulesJSON,
		Status:           m.Status,
		VerifiedBy:       m.VerifiedBy,
		VerifiedAt:       m.VerifiedAt,
		Stock:            m.Stock,
		Price:            m.Price,
		Unit:             m.Unit,
		Batches:          batches,
	}
}
