package pharmacy

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"simrs-backend/internal/database"
	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type DrugClassService interface {
	GetAllDrugClasses(ctx context.Context) ([]DrugClassResponseDTO, error)
	CreateDrugClass(ctx context.Context, input CreateDrugClassInput, actorID uuid.UUID) (*DrugClassResponseDTO, error)
	UpdateDrugClass(ctx context.Context, id uuid.UUID, input UpdateDrugClassInput, actorID uuid.UUID) (*DrugClassResponseDTO, error)
	DeleteDrugClass(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error
}

type drugClassService struct {
	repo         DrugClassRepository
	userProvider UserProvider
}

func NewDrugClassService(repo DrugClassRepository, userProvider UserProvider) DrugClassService {
	return &drugClassService{
		repo:         repo,
		userProvider: userProvider,
	}
}

func (s *drugClassService) GetAllDrugClasses(ctx context.Context) ([]DrugClassResponseDTO, error) {
	list, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	dtos := make([]DrugClassResponseDTO, 0, len(list))
	for _, item := range list {
		dtos = append(dtos, MapDrugClassToDTO(item))
	}
	return dtos, nil
}

func (s *drugClassService) CreateDrugClass(ctx context.Context, input CreateDrugClassInput, actorID uuid.UUID) (*DrugClassResponseDTO, error) {
	cleanCode := strings.ToUpper(strings.TrimSpace(input.Code))

	// Statutory prohibition: narcotics and psychotropics can never be enabled for retail OTC sales.
	if (input.IsNarcoticPsychotropic || cleanCode == "NARKOTIKA" || cleanCode == "PSIKOTROPIKA") && input.IsRetailAllowed {
		return nil, fmt.Errorf("STATUTORY_VIOLATION: narcotics and psychotropic classes cannot be permitted for retail POS sales")
	}

	if existing, err := s.repo.FindByCode(ctx, cleanCode); err == nil && existing != nil {
		return nil, fmt.Errorf("%w: drug class code '%s' is already in use", sysErrors.ErrConflict, cleanCode)
	}

	now := utils.NowUTC()
	model := models.MasterDrugClass{
		ID:                     uuid.Must(uuid.NewV7()),
		Code:                   cleanCode,
		Name:                   strings.TrimSpace(input.Name),
		Description:            strings.TrimSpace(input.Description),
		IsRetailAllowed:        input.IsRetailAllowed,
		RequiresPrescription:   input.RequiresPrescription,
		IsNarcoticPsychotropic: input.IsNarcoticPsychotropic,
		IsSystemDefault:        false,
		AuditBase: models.AuditBase{
			CreatedBy: actorID,
			UpdatedBy: actorID,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.Create(ctx, &model); err != nil {
		return nil, err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")
	dto := MapDrugClassToDTO(model)
	return &dto, nil
}

func (s *drugClassService) UpdateDrugClass(ctx context.Context, id uuid.UUID, input UpdateDrugClassInput, actorID uuid.UUID) (*DrugClassResponseDTO, error) {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Hard lock: prevent overriding retail permissions on controlled narcotics/psychotropics.
	isTargetNarcotic := existing.IsNarcoticPsychotropic || existing.Code == "NARKOTIKA" || existing.Code == "PSIKOTROPIKA"
	if isTargetNarcotic && input.IsRetailAllowed {
		utils.LogSecurityEvent(
			ctx,
			"ILLEGAL_DRUG_POLICY_MUTATION_ATTEMPT",
			actorID.String(),
			"BACKEND_ENFORCEMENT",
			existing.ID.String(),
			fmt.Sprintf("Attempted to enable retail sales on controlled drug class: %s (%s)", existing.Name, existing.Code),
		)
		return nil, fmt.Errorf("STATUTORY_VIOLATION: drug class %s cannot be permitted for retail POS sales under any condition", existing.Name)
	}

	// Step-up PIN verification required when toggling retail sales eligibility.
	if existing.IsRetailAllowed != input.IsRetailAllowed {
		if strings.TrimSpace(input.AuthPIN) == "" {
			return nil, fmt.Errorf("AUTH_PIN_REQUIRED: modifying retail eligibility requires an authorization PIN")
		}

		actorUser, errUser := s.userProvider.FindByID(ctx, actorID)
		if errUser != nil || actorUser == nil {
			return nil, fmt.Errorf("AUTHORIZATION_FAILED: verifier user account not found")
		}

		if actorUser.HashedPin == nil || *actorUser.HashedPin == "" {
			return nil, fmt.Errorf("AUTH_PIN_NOT_SET: please configure your 6-digit authorization PIN in account settings")
		}

		if errPin := bcrypt.CompareHashAndPassword([]byte(*actorUser.HashedPin), []byte(input.AuthPIN)); errPin != nil {
			utils.LogSecurityEvent(
				ctx,
				"INVALID_PIN_ON_CRITICAL_MUTATION",
				actorID.String(),
				"BACKEND_ENFORCEMENT",
				existing.ID.String(),
				fmt.Sprintf("Invalid PIN while attempting to change retail eligibility for drug class: %s", existing.Name),
			)
			return nil, fmt.Errorf("PIN_VERIFICATION_FAILED: invalid authorization PIN")
		}
	}

	changeReason := strings.TrimSpace(input.ChangeReason)
	if changeReason == "" {
		changeReason = "Routine formulary taxonomy policy update"
	}

	utils.LogSecurityEvent(
		ctx,
		"DRUG_CLASS_REGULATION_MODIFIED",
		actorID.String(),
		"PHARMACY_GOVERNANCE",
		existing.ID.String(),
		fmt.Sprintf("Updated drug class '%s' (%s). Reason: %s | RetailAllowed: %t -> %t | RequiresRx: %t -> %t",
			existing.Name,
			existing.Code,
			changeReason,
			existing.IsRetailAllowed,
			input.IsRetailAllowed,
			existing.RequiresPrescription,
			input.RequiresPrescription,
		),
	)

	existing.Name = strings.TrimSpace(input.Name)
	existing.Description = strings.TrimSpace(input.Description)
	existing.IsRetailAllowed = input.IsRetailAllowed
	existing.RequiresPrescription = input.RequiresPrescription
	existing.IsNarcoticPsychotropic = input.IsNarcoticPsychotropic
	existing.UpdatedBy = actorID

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")
	dto := MapDrugClassToDTO(*existing)
	return &dto, nil
}

func (s *drugClassService) DeleteDrugClass(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error {
	if err := s.repo.Delete(ctx, id, actorID); err != nil {
		return err
	}
	_ = database.ClearCacheByPattern(ctx, "medicines:*")
	return nil
}
