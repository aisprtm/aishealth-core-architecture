package pharmacy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/option"
	"gorm.io/datatypes"

	"simrs-backend/internal/constants"
	"simrs-backend/internal/database"
	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type UserProvider interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

// AIProviderSettings decouples the pharmacy module from the system configuration module.
type AIProviderSettings struct {
	Provider  string
	Model     string
	BaseURL   string
	APIKey    string
	IsEnabled bool
}

type AIConfigProvider interface {
	GetActiveAIConfig(ctx context.Context) (*AIProviderSettings, error)
}

type MedicineService interface {
	CreateMedicine(ctx context.Context, input MedicineInputDTO, actorID uuid.UUID) (*MedicineResponseDTO, error)
	UpdateMedicine(ctx context.Context, id uuid.UUID, input MedicineInputDTO, actorID uuid.UUID) (*MedicineResponseDTO, error)
	GetMedicineByID(ctx context.Context, id uuid.UUID) (*MedicineResponseDTO, error)
	GetMedicineByBarcode(ctx context.Context, barcode string, locations []string) (*MedicineResponseDTO, error)
	GetMedicines(ctx context.Context, search, drugClass, allergyClass, location string, filterCritical bool, page, limit int, sortBy, sortDir string) ([]MedicineResponseDTO, int64, error)
	SmartSearchMedicine(ctx context.Context, query string, locations []string, retailOnly bool) ([]MedicineSearchDTO, error)
	GetMedicineSubstitutes(ctx context.Context, activeIngredient, strength string, excludeID uuid.UUID) ([]MedicineSubstituteDTO, error)
	GetRegionalStock(ctx context.Context, medCode string, originBranchID uuid.UUID) ([]RegionalStockItemDTO, error)
	BatchCreateMedicines(ctx context.Context, inputs []MedicineInputDTO, actorID uuid.UUID) error
	BatchUpdateMedicines(ctx context.Context, inputs []MedicineInputDTO, actorID uuid.UUID) error
	SyncMedicines(ctx context.Context, inputs []MedicineInputDTO, actorID uuid.UUID) error
	SyncMedicinesAI(ctx context.Context, actorID uuid.UUID) (int, error)
	VerifyMedicine(ctx context.Context, id uuid.UUID, input VerifyMedicineInput, actorID uuid.UUID) (*MedicineResponseDTO, error)
}

type medicineService struct {
	repo         MedicineRepository
	locationRepo LocationRepository
	userProvider UserProvider
	aiConfig     AIConfigProvider
	httpClient   *http.Client
}

func NewMedicineService(repo MedicineRepository, locRepo LocationRepository, userProvider UserProvider, aiConfig AIConfigProvider) MedicineService {
	return &medicineService{
		repo:         repo,
		locationRepo: locRepo,
		userProvider: userProvider,
		aiConfig:     aiConfig,
		httpClient:   &http.Client{Timeout: 45 * time.Second},
	}
}

func (s *medicineService) publishAudit(ctx context.Context, queueName string, payload []byte) {
	now := utils.NowUTC()
	event := &models.OutboxEvent{
		ID:        uuid.Must(uuid.NewV7()),
		QueueName: queueName,
		Payload:   string(payload),
		Status:    "pending",
		CreatedAt: now,
	}
	_ = s.repo.InsertOutbox(ctx, event)
}

func (s *medicineService) CreateMedicine(ctx context.Context, input MedicineInputDTO, actorID uuid.UUID) (*MedicineResponseDTO, error) {
	if actorID == uuid.Nil {
		return nil, errors.New("unauthorized: actorID cannot be empty")
	}

	if input.Price.IsNegative() {
		return nil, fmt.Errorf("%w: medicine price cannot be negative", sysErrors.ErrBadRequest)
	}

	cleanCode := strings.ToUpper(strings.TrimSpace(input.Code))
	if existing, err := s.repo.FindByCode(ctx, cleanCode); err == nil && existing != nil {
		return nil, fmt.Errorf("%w: medicine code '%s' is already in use", sysErrors.ErrConflict, cleanCode)
	}

	rulesData := datatypes.JSON([]byte("{}"))
	if len(input.RestrictionRules) > 0 && string(input.RestrictionRules) != "null" {
		rulesData = datatypes.JSON(input.RestrictionRules)
	}

	initialStatus := models.MedicineStatusDraftVerification
	actorUser, errUser := s.userProvider.FindByID(ctx, actorID)
	if errUser == nil && actorUser != nil {
		roleUpper := strings.ToUpper(actorUser.Role.Name)
		if roleUpper == "APOTEKER" || roleUpper == "SUPERADMIN" || roleUpper == "MANAGER" {
			initialStatus = models.MedicineStatusActive
		}
	}

	modelData := &models.Medicine{
		ID:               uuid.Must(uuid.NewV7()),
		Name:             strings.TrimSpace(input.Name),
		Code:             cleanCode,
		Barcode:          strings.TrimSpace(input.Barcode),
		ActiveIngredient: strings.TrimSpace(input.ActiveIngredient),
		Strength:         strings.TrimSpace(input.Strength),
		DosageForm:       strings.TrimSpace(input.DosageForm),
		AllergyTags:      strings.TrimSpace(input.AllergyTags),
		DrugClass:        strings.TrimSpace(input.DrugClass),
		KfaCode:          strings.TrimSpace(input.KfaCode),
		BpjsCode:         strings.TrimSpace(input.BpjsCode),
		IsFornas:         input.IsFornas,
		IsFormulariumRS:  input.IsFormulariumRS,
		FornasMaxDose:    strings.TrimSpace(input.FornasMaxDose),
		FornasRestriksi:  strings.TrimSpace(input.FornasRestriksi),
		RestrictionRules: rulesData,
		Status:           initialStatus,
		Price:            input.Price.Round(2),
		Unit:             strings.TrimSpace(input.Unit),
		MinStock:         50,
		AuditBase: models.AuditBase{
			CreatedBy: actorID,
			UpdatedBy: actorID,
		},
	}

	if err := s.repo.Create(ctx, modelData); err != nil {
		return nil, err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	now := utils.NowUTC()
	auditPayload, _ := json.Marshal(PharmacyMedicineAuditPayloadDTO{
		Event:      "PHARMACY_MEDICINE_CREATED",
		MedicineID: &modelData.ID,
		Name:       modelData.Name,
		Code:       modelData.Code,
		ActorID:    actorID,
		Timestamp:  now,
	})
	s.publishAudit(ctx, "audit_trail_inventory", auditPayload)

	res := MapMedicineToResponseDTO(*modelData)
	return &res, nil
}

func (s *medicineService) VerifyMedicine(ctx context.Context, id uuid.UUID, input VerifyMedicineInput, actorID uuid.UUID) (*MedicineResponseDTO, error) {
	if actorID == uuid.Nil || id == uuid.Nil {
		return nil, sysErrors.ErrBadRequest
	}

	actorUser, errUser := s.userProvider.FindByID(ctx, actorID)
	if errUser != nil || actorUser == nil {
		return nil, fmt.Errorf("AUTHORIZATION_FAILED: pharmacist account not found")
	}

	if actorUser.HashedPin == nil || *actorUser.HashedPin == "" {
		return nil, fmt.Errorf("AUTH_PIN_NOT_SET: please configure your 6-digit authorization PIN in account settings")
	}

	if errPin := bcrypt.CompareHashAndPassword([]byte(*actorUser.HashedPin), []byte(input.AuthPIN)); errPin != nil {
		utils.LogSecurityEvent(
			ctx,
			"INVALID_PIN_ON_MEDICINE_VERIFICATION",
			actorID.String(),
			"BACKEND_ENFORCEMENT",
			id.String(),
			"Invalid PIN while verifying draft medicine master",
		)
		return nil, fmt.Errorf("PIN_VERIFICATION_FAILED: invalid pharmacist authorization PIN")
	}

	med, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if med.Status == models.MedicineStatusActive {
		return nil, fmt.Errorf("%w: medicine is already active and verified", sysErrors.ErrConflict)
	}

	now := utils.NowUTC()
	med.Status = models.MedicineStatusActive
	med.VerifiedBy = &actorID
	med.VerifiedAt = &now
	med.UpdatedBy = actorID

	if err := s.repo.Update(ctx, med); err != nil {
		return nil, err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	auditPayload, _ := json.Marshal(PharmacyMedicineAuditPayloadDTO{
		Event:        "PHARMACY_MEDICINE_VERIFIED",
		MedicineID:   &med.ID,
		Code:         med.Code,
		Name:         med.Name,
		VerifiedBy:   &actorID,
		ChangeReason: input.ChangeReason,
		ActorID:      actorID,
		Timestamp:    now,
	})
	s.publishAudit(ctx, "audit_trail_inventory", auditPayload)

	res := MapMedicineToResponseDTO(*med)
	return &res, nil
}

func (s *medicineService) UpdateMedicine(ctx context.Context, id uuid.UUID, input MedicineInputDTO, actorID uuid.UUID) (*MedicineResponseDTO, error) {
	if actorID == uuid.Nil {
		return nil, errors.New("unauthorized: actorID cannot be empty")
	}
	if id == uuid.Nil {
		return nil, sysErrors.ErrBadRequest
	}

	if input.Price.IsNegative() {
		return nil, fmt.Errorf("%w: medicine price cannot be negative", sysErrors.ErrBadRequest)
	}

	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	cleanCode := strings.ToUpper(strings.TrimSpace(input.Code))
	if cleanCode != existing.Code {
		if other, errCode := s.repo.FindByCode(ctx, cleanCode); errCode == nil && other != nil {
			return nil, fmt.Errorf("%w: medicine code '%s' is already in use", sysErrors.ErrConflict, cleanCode)
		}
	}

	rulesData := datatypes.JSON([]byte("{}"))
	if len(input.RestrictionRules) > 0 && string(input.RestrictionRules) != "null" {
		rulesData = datatypes.JSON(input.RestrictionRules)
	}

	existing.Name = strings.TrimSpace(input.Name)
	existing.Code = cleanCode
	existing.Barcode = strings.TrimSpace(input.Barcode)
	existing.ActiveIngredient = strings.TrimSpace(input.ActiveIngredient)
	existing.Strength = strings.TrimSpace(input.Strength)
	existing.DosageForm = strings.TrimSpace(input.DosageForm)
	existing.AllergyTags = strings.TrimSpace(input.AllergyTags)
	existing.DrugClass = strings.TrimSpace(input.DrugClass)
	existing.KfaCode = strings.TrimSpace(input.KfaCode)
	existing.BpjsCode = strings.TrimSpace(input.BpjsCode)
	existing.IsFornas = input.IsFornas
	existing.IsFormulariumRS = input.IsFormulariumRS
	existing.FornasMaxDose = strings.TrimSpace(input.FornasMaxDose)
	existing.FornasRestriksi = strings.TrimSpace(input.FornasRestriksi)
	existing.RestrictionRules = rulesData
	existing.Price = input.Price.Round(2)
	existing.Unit = strings.TrimSpace(input.Unit)
	existing.UpdatedBy = actorID

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	now := utils.NowUTC()
	auditPayload, _ := json.Marshal(PharmacyMedicineAuditPayloadDTO{
		Event:            "PHARMACY_MEDICINE_UPDATED",
		MedicineID:       &existing.ID,
		Name:             existing.Name,
		IsFornas:         &existing.IsFornas,
		RestrictionRules: string(rulesData),
		ActorID:          actorID,
		Timestamp:        now,
	})
	s.publishAudit(ctx, "audit_trail_inventory", auditPayload)

	res := MapMedicineToResponseDTO(*existing)
	return &res, nil
}

func (s *medicineService) GetMedicineByID(ctx context.Context, id uuid.UUID) (*MedicineResponseDTO, error) {
	if id == uuid.Nil {
		return nil, sysErrors.ErrBadRequest
	}
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := MapMedicineToResponseDTO(*m)
	return &res, nil
}

func (s *medicineService) GetMedicineByBarcode(ctx context.Context, barcode string, locations []string) (*MedicineResponseDTO, error) {
	cleanBarcode := strings.TrimSpace(barcode)
	if cleanBarcode == "" {
		return nil, sysErrors.ErrBadRequest
	}
	m, err := s.repo.FindByBarcode(ctx, cleanBarcode, locations)
	if err != nil {
		return nil, err
	}
	res := MapMedicineToResponseDTO(*m)
	return &res, nil
}

func (s *medicineService) GetMedicines(ctx context.Context, search, drugClass, allergyClass, location string, filterCritical bool, page, limit int, sortBy, sortDir string) ([]MedicineResponseDTO, int64, error) {
	cacheKey := fmt.Sprintf("medicines:q=%s:class=%s:allergy=%s:loc=%s:crit=%t:p=%d:l=%d:sort=%s:dir=%s", search, drugClass, allergyClass, location, filterCritical, page, limit, sortBy, sortDir)

	if cachedData, err := database.GetCache(ctx, cacheKey); err == nil && cachedData != "" {
		var result struct {
			Medicines []MedicineResponseDTO `json:"medicines"`
			Total     int64                 `json:"total"`
		}
		if errUnmarshal := json.Unmarshal([]byte(cachedData), &result); errUnmarshal == nil {
			return result.Medicines, result.Total, nil
		}
	}

	medicines, total, err := s.repo.FindPaginated(ctx, search, drugClass, allergyClass, location, "", filterCritical, page, limit, sortBy, sortDir)
	if err != nil {
		return nil, 0, err
	}

	resDTO := make([]MedicineResponseDTO, 0, len(medicines))
	for _, m := range medicines {
		resDTO = append(resDTO, MapMedicineToResponseDTO(m))
	}

	cacheData := struct {
		Medicines []MedicineResponseDTO `json:"medicines"`
		Total     int64                 `json:"total"`
	}{
		Medicines: resDTO,
		Total:     total,
	}
	if jsonBytes, errMarshal := json.Marshal(cacheData); errMarshal == nil {
		_ = database.SetCache(ctx, cacheKey, string(jsonBytes), 5*time.Minute)
	}

	return resDTO, total, nil
}

func (s *medicineService) SmartSearchMedicine(ctx context.Context, query string, locations []string, retailOnly bool) ([]MedicineSearchDTO, error) {
	results, err := s.repo.SmartSearch(ctx, strings.TrimSpace(query), locations, retailOnly)
	if err != nil {
		return nil, err
	}
	for i := range results {
		results[i].IsRetailAllowed = constants.IsRetailEligibleDrug(results[i].DrugClass)
	}
	return results, nil
}

func (s *medicineService) GetMedicineSubstitutes(ctx context.Context, activeIngredient, strength string, excludeID uuid.UUID) ([]MedicineSubstituteDTO, error) {
	cleanIng := strings.TrimSpace(activeIngredient)
	if cleanIng == "" {
		return make([]MedicineSubstituteDTO, 0), fmt.Errorf("%w: active ingredient is required", sysErrors.ErrBadRequest)
	}
	return s.repo.FindSubstitutes(ctx, cleanIng, strings.TrimSpace(strength), excludeID)
}

func (s *medicineService) GetRegionalStock(ctx context.Context, medCode string, originBranchID uuid.UUID) ([]RegionalStockItemDTO, error) {
	cleanCode := strings.TrimSpace(medCode)
	if cleanCode == "" {
		return make([]RegionalStockItemDTO, 0), fmt.Errorf("%w: medicine code cannot be empty", sysErrors.ErrBadRequest)
	}
	return s.repo.GetRegionalStock(ctx, cleanCode, originBranchID)
}

func (s *medicineService) BatchCreateMedicines(ctx context.Context, inputs []MedicineInputDTO, actorID uuid.UUID) error {
	if actorID == uuid.Nil {
		return errors.New("unauthorized: actorID cannot be empty")
	}

	modelsList := make([]models.Medicine, 0, len(inputs))
	for _, in := range inputs {
		if in.Price.IsNegative() {
			return fmt.Errorf("%w: price for medicine '%s' cannot be negative", sysErrors.ErrBadRequest, in.Name)
		}

		rulesData := datatypes.JSON([]byte("{}"))
		if len(in.RestrictionRules) > 0 && string(in.RestrictionRules) != "null" {
			rulesData = datatypes.JSON(in.RestrictionRules)
		}

		modelsList = append(modelsList, models.Medicine{
			ID:               uuid.Must(uuid.NewV7()),
			Name:             strings.TrimSpace(in.Name),
			Code:             strings.ToUpper(strings.TrimSpace(in.Code)),
			Barcode:          strings.TrimSpace(in.Barcode),
			ActiveIngredient: strings.TrimSpace(in.ActiveIngredient),
			Strength:         strings.TrimSpace(in.Strength),
			DosageForm:       strings.TrimSpace(in.DosageForm),
			AllergyTags:      strings.TrimSpace(in.AllergyTags),
			DrugClass:        strings.TrimSpace(in.DrugClass),
			KfaCode:          strings.TrimSpace(in.KfaCode),
			BpjsCode:         strings.TrimSpace(in.BpjsCode),
			IsFornas:         in.IsFornas,
			IsFormulariumRS:  in.IsFormulariumRS,
			FornasMaxDose:    strings.TrimSpace(in.FornasMaxDose),
			FornasRestriksi:  strings.TrimSpace(in.FornasRestriksi),
			RestrictionRules: rulesData,
			Price:            in.Price.Round(2),
			Unit:             strings.TrimSpace(in.Unit),
			MinStock:         50,
			AuditBase: models.AuditBase{
				CreatedBy: actorID,
				UpdatedBy: actorID,
			},
		})
	}

	if err := s.repo.BatchCreate(ctx, modelsList); err != nil {
		return err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	now := utils.NowUTC()
	auditPayload, _ := json.Marshal(PharmacyMedicineAuditPayloadDTO{
		Event:      "PHARMACY_BATCH_CREATE",
		TotalItems: len(inputs),
		ActorID:    actorID,
		Timestamp:  now,
	})
	s.publishAudit(ctx, "audit_trail_inventory", auditPayload)

	return nil
}

func (s *medicineService) BatchUpdateMedicines(ctx context.Context, inputs []MedicineInputDTO, actorID uuid.UUID) error {
	if actorID == uuid.Nil {
		return errors.New("unauthorized: actorID cannot be empty")
	}

	modelsList := make([]models.Medicine, 0, len(inputs))
	for _, in := range inputs {
		if in.Price.IsNegative() {
			return fmt.Errorf("%w: price for medicine '%s' cannot be negative", sysErrors.ErrBadRequest, in.Code)
		}

		rulesData := datatypes.JSON([]byte("{}"))
		if len(in.RestrictionRules) > 0 && string(in.RestrictionRules) != "null" {
			rulesData = datatypes.JSON(in.RestrictionRules)
		}

		modelsList = append(modelsList, models.Medicine{
			Code:             strings.ToUpper(strings.TrimSpace(in.Code)),
			ActiveIngredient: strings.TrimSpace(in.ActiveIngredient),
			Strength:         strings.TrimSpace(in.Strength),
			DosageForm:       strings.TrimSpace(in.DosageForm),
			AllergyTags:      strings.TrimSpace(in.AllergyTags),
			IsFornas:         in.IsFornas,
			IsFormulariumRS:  in.IsFormulariumRS,
			FornasMaxDose:    strings.TrimSpace(in.FornasMaxDose),
			FornasRestriksi:  strings.TrimSpace(in.FornasRestriksi),
			RestrictionRules: rulesData,
			Price:            in.Price.Round(2),
			AuditBase: models.AuditBase{
				UpdatedBy: actorID,
			},
		})
	}

	if err := s.repo.BatchUpdate(ctx, modelsList); err != nil {
		return err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	now := utils.NowUTC()
	auditPayload, _ := json.Marshal(PharmacyMedicineAuditPayloadDTO{
		Event:      "PHARMACY_BATCH_UPDATE",
		TotalItems: len(inputs),
		ActorID:    actorID,
		Timestamp:  now,
	})
	s.publishAudit(ctx, "audit_trail_inventory", auditPayload)

	return nil
}

func (s *medicineService) SyncMedicines(ctx context.Context, inputs []MedicineInputDTO, actorID uuid.UUID) error {
	if actorID == uuid.Nil {
		return errors.New("unauthorized: actorID cannot be empty")
	}

	modelsList := make([]models.Medicine, 0, len(inputs))
	for _, in := range inputs {
		if in.Price.IsNegative() {
			return fmt.Errorf("%w: price for medicine '%s' cannot be negative", sysErrors.ErrBadRequest, in.Code)
		}

		rulesData := datatypes.JSON([]byte("{}"))
		if len(in.RestrictionRules) > 0 && string(in.RestrictionRules) != "null" {
			rulesData = datatypes.JSON(in.RestrictionRules)
		}

		modelsList = append(modelsList, models.Medicine{
			ID:               uuid.Must(uuid.NewV7()),
			Name:             strings.TrimSpace(in.Name),
			Code:             strings.ToUpper(strings.TrimSpace(in.Code)),
			Barcode:          strings.TrimSpace(in.Barcode),
			ActiveIngredient: strings.TrimSpace(in.ActiveIngredient),
			Strength:         strings.TrimSpace(in.Strength),
			DosageForm:       strings.TrimSpace(in.DosageForm),
			AllergyTags:      strings.TrimSpace(in.AllergyTags),
			DrugClass:        strings.TrimSpace(in.DrugClass),
			KfaCode:          strings.TrimSpace(in.KfaCode),
			BpjsCode:         strings.TrimSpace(in.BpjsCode),
			IsFornas:         in.IsFornas,
			IsFormulariumRS:  in.IsFormulariumRS,
			FornasMaxDose:    strings.TrimSpace(in.FornasMaxDose),
			FornasRestriksi:  strings.TrimSpace(in.FornasRestriksi),
			RestrictionRules: rulesData,
			Status:           models.MedicineStatusActive,
			Price:            in.Price.Round(2),
			Unit:             strings.TrimSpace(in.Unit),
			MinStock:         50,
			AuditBase: models.AuditBase{
				CreatedBy: actorID,
				UpdatedBy: actorID,
			},
		})
	}

	if err := s.repo.Sync(ctx, modelsList); err != nil {
		return err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	now := utils.NowUTC()
	auditPayload, _ := json.Marshal(PharmacyMedicineAuditPayloadDTO{
		Event:      "PHARMACY_SYNC_MEDICINES",
		TotalItems: len(inputs),
		ActorID:    actorID,
		Timestamp:  now,
	})
	s.publishAudit(ctx, "audit_trail_inventory", auditPayload)

	return nil
}

func (s *medicineService) SyncMedicinesAI(ctx context.Context, actorID uuid.UUID) (int, error) {
	meds, err := s.repo.GetRequiringAISync(ctx, 50)
	if err != nil {
		return 0, err
	}
	if len(meds) == 0 {
		return 0, nil
	}

	var prompt strings.Builder
	prompt.WriteString("As a clinical pharmacology assistant, determine 'active_ingredient' and 'allergy_tags' (comma-separated if multiple) for the following medicines:\n\n")
	for _, m := range meds {
		prompt.WriteString(fmt.Sprintf("ID:%s | Name:%s\n", m.ID.String(), m.Name))
	}
	prompt.WriteString("\nREPLY ONLY WITH A RAW JSON ARRAY (no markdown formatting). Schema:\n[{\"id\": \"uuid-string\", \"active_ingredient\": \"Substance A\", \"allergy_tags\": \"Class A\"}]")

	llmResponseStr, err := s.executeLLMRequest(ctx, prompt.String())
	if err != nil {
		return 0, fmt.Errorf("AI enrichment service error: %v", err)
	}

	startIdx := strings.Index(llmResponseStr, "[")
	endIdx := strings.LastIndex(llmResponseStr, "]")
	if startIdx == -1 || endIdx == -1 || startIdx > endIdx {
		return 0, fmt.Errorf("invalid AI response format: JSON array not found")
	}

	cleanJSON := llmResponseStr[startIdx : endIdx+1]

	var aiResults []AISyncUpdateDTO
	if err := json.Unmarshal([]byte(cleanJSON), &aiResults); err != nil {
		return 0, fmt.Errorf("failed to unmarshal AI JSON response: %v", err)
	}

	updateModels := make([]models.Medicine, 0, len(aiResults))
	for _, res := range aiResults {
		updateModels = append(updateModels, models.Medicine{
			ID:               res.ID,
			ActiveIngredient: res.ActiveIngredient,
			AllergyTags:      res.AllergyTags,
			AuditBase: models.AuditBase{
				UpdatedBy: actorID,
			},
		})
	}

	if err := s.repo.BatchUpdateAIEnrichment(ctx, updateModels); err != nil {
		return 0, err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")
	return len(updateModels), nil
}

func (s *medicineService) executeLLMRequest(ctx context.Context, prompt string) (string, error) {
	if s.aiConfig == nil {
		return "", fmt.Errorf("AI provider configuration is not wired")
	}

	activeCfg, errCfg := s.aiConfig.GetActiveAIConfig(ctx)
	if errCfg != nil || activeCfg == nil || !activeCfg.IsEnabled {
		return "", fmt.Errorf("AI Copilot service is disabled in system settings")
	}

	sysInstruction := "You are a senior clinical pharmacology assistant for AisHealth. Analyze medicine names and output active_ingredient and allergy_tags accurately as a raw JSON array without markdown."

	aiCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	if activeCfg.Provider == "GEMINI" {
		client, err := genai.NewClient(aiCtx, option.WithAPIKey(activeCfg.APIKey))
		if err != nil {
			return "", fmt.Errorf("failed to initialize Gemini client: %w", err)
		}
		defer client.Close()

		modelName := activeCfg.Model
		if modelName == "" {
			modelName = "gemini-2.0-flash"
		}
		model := client.GenerativeModel(modelName)
		model.SystemInstruction = genai.NewUserContent(genai.Text(sysInstruction))

		resp, err := model.GenerateContent(aiCtx, genai.Text(prompt))
		if err != nil {
			return "", fmt.Errorf("Gemini generation error: %w", err)
		}

		var answer string
		if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
			for _, part := range resp.Candidates[0].Content.Parts {
				answer += fmt.Sprintf("%v", part)
			}
		}
		return answer, nil
	}

	// Universal OpenAI-compatible runner (OpenAI / vLLM / Ollama)
	endpoint := strings.TrimRight(activeCfg.BaseURL, "/") + "/chat/completions"
	reqPayload := map[string]interface{}{
		"model": activeCfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": sysInstruction},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.1,
	}

	reqBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(aiCtx, http.MethodPost, endpoint, bytes.NewBuffer(reqBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if activeCfg.APIKey != "" && activeCfg.APIKey != "LOCAL_NO_AUTH" {
		req.Header.Set("Authorization", "Bearer "+activeCfg.APIKey)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("AI endpoint request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("AI endpoint returned HTTP %d: %s", resp.StatusCode, string(errBody))
	}

	var parsedResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&parsedResp); err != nil {
		return "", fmt.Errorf("failed to parse AI JSON response: %w", err)
	}
	if len(parsedResp.Choices) == 0 {
		return "", errors.New("AI endpoint returned empty choices")
	}

	return parsedResp.Choices[0].Message.Content, nil
}
