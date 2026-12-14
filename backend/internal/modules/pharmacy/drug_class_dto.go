package pharmacy

import (
	"time"

	"github.com/google/uuid"

	"simrs-backend/internal/models"
)

type CreateDrugClassInput struct {
	Code                   string `json:"code" binding:"required,max=50"`
	Name                   string `json:"name" binding:"required,max=100"`
	Description            string `json:"description"`
	IsRetailAllowed        bool   `json:"is_retail_allowed"`
	RequiresPrescription   bool   `json:"requires_prescription"`
	IsNarcoticPsychotropic bool   `json:"is_narcotic_psychotropic"`
}

type UpdateDrugClassInput struct {
	Name                   string `json:"name" binding:"required,max=100"`
	Description            string `json:"description"`
	IsRetailAllowed        bool   `json:"is_retail_allowed"`
	RequiresPrescription   bool   `json:"requires_prescription"`
	IsNarcoticPsychotropic bool   `json:"is_narcotic_psychotropic"`
	AuthPIN                string `json:"auth_pin"`
	ChangeReason           string `json:"change_reason"`
}

type DrugClassResponseDTO struct {
	ID                     uuid.UUID `json:"id"`
	Code                   string    `json:"code"`
	Name                   string    `json:"name"`
	Description            string    `json:"description"`
	IsRetailAllowed        bool      `json:"is_retail_allowed"`
	RequiresPrescription   bool      `json:"requires_prescription"`
	IsNarcoticPsychotropic bool      `json:"is_narcotic_psychotropic"`
	IsSystemDefault        bool      `json:"is_system_default"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

func MapDrugClassToDTO(m models.MasterDrugClass) DrugClassResponseDTO {
	return DrugClassResponseDTO{
		ID:                     m.ID,
		Code:                   m.Code,
		Name:                   m.Name,
		Description:            m.Description,
		IsRetailAllowed:        m.IsRetailAllowed,
		RequiresPrescription:   m.RequiresPrescription,
		IsNarcoticPsychotropic: m.IsNarcoticPsychotropic,
		IsSystemDefault:        m.IsSystemDefault,
		CreatedAt:              m.CreatedAt,
		UpdatedAt:              m.UpdatedAt,
	}
}
