package pharmacy

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/utils"
)

type MedicineHandler struct {
	service      MedicineService
	locationRepo LocationRepository
}

func NewMedicineHandler(service MedicineService, locRepo LocationRepository) *MedicineHandler {
	return &MedicineHandler{
		service:      service,
		locationRepo: locRepo,
	}
}

func extractActiveBranchID(c *gin.Context) *uuid.UUID {
	if bVal := c.Request.Context().Value("branchID"); bVal != nil {
		if bID, ok := bVal.(uuid.UUID); ok && bID != uuid.Nil {
			return &bID
		}
	}
	if ubVal, exists := c.Get("userBranchID"); exists && ubVal != nil {
		if ubID, ok := ubVal.(uuid.UUID); ok && ubID != uuid.Nil {
			return &ubID
		}
	}
	return nil
}

func (h *MedicineHandler) CreateMedicine(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	var input MedicineInputDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	res, err := h.service.CreateMedicine(ctx, input, actorID)
	if err != nil {
		if errors.Is(err, sysErrors.ErrConflict) {
			utils.ResFail(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.ResError(c, http.StatusInternalServerError, "Failed to create medicine master", err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_MEDICINE_CREATED", actorID.String(), c.ClientIP(), res.ID.String(), "Created medicine: "+res.Name)
	utils.ResCreated[*MedicineResponseDTO](c, "Medicine created", res)
}

func (h *MedicineHandler) UpdateMedicine(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	idStr := c.Param("id")
	medID, errParse := uuid.Parse(idStr)
	if errParse != nil || medID == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid medicine ID", nil)
		return
	}

	var input MedicineInputDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	res, err := h.service.UpdateMedicine(ctx, medID, input, actorID)
	if err != nil {
		if errors.Is(err, sysErrors.ErrNotFound) {
			utils.ResFail(c, http.StatusNotFound, "Medicine not found", nil)
			return
		}
		if errors.Is(err, sysErrors.ErrConflict) {
			utils.ResFail(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.ResError(c, http.StatusInternalServerError, "Failed to update medicine master", err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_MEDICINE_UPDATED", actorID.String(), c.ClientIP(), res.ID.String(), "Updated medicine: "+res.Name)
	utils.ResSuccess[*MedicineResponseDTO](c, "Medicine master updated", res)
}

func (h *MedicineHandler) GetMedicines(c *gin.Context) {
	ctx := c.Request.Context()

	search := strings.TrimSpace(c.Query("search"))
	if search == "" {
		search = strings.TrimSpace(c.Query("q"))
	}

	drugClass := strings.TrimSpace(c.Query("drug_class"))
	allergyClass := strings.TrimSpace(c.Query("allergy_class"))
	location := strings.TrimSpace(c.Query("location"))

	filterCritical := c.Query("filter_critical") == "true" || c.Query("filter") == "critical"
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	sortBy := c.DefaultQuery("sort_by", "name")
	sortDir := c.DefaultQuery("sort_dir", "asc")

	medicines, total, err := h.service.GetMedicines(ctx, search, drugClass, allergyClass, location, filterCritical, page, limit, sortBy, sortDir)
	if err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to load medicines", err)
		return
	}

	totalPages := 0
	if limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	meta := utils.PaginationMeta{
		Page:       page,
		Limit:      limit,
		TotalRows:  total,
		TotalPages: totalPages,
	}

	utils.ResPaginated[[]MedicineResponseDTO](c, "Medicines loaded", medicines, meta)
}

func (h *MedicineHandler) SearchMedicine(c *gin.Context) {
	ctx := c.Request.Context()
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		utils.ResSuccess[[]MedicineSearchDTO](c, "Empty search results", []MedicineSearchDTO{})
		return
	}

	retailOnly := c.Query("retail_only") == "true" || c.Query("only_otc") == "true"

	var locations []string
	locParam := strings.TrimSpace(c.Query("location"))
	if locParam == "" {
		locParam = strings.TrimSpace(c.Query("locations"))
	}

	branchID := extractActiveBranchID(c)

	if locParam != "" {
		for _, lp := range strings.Split(locParam, ",") {
			trimmed := strings.TrimSpace(lp)
			if trimmed != "" {
				locations = append(locations, trimmed)
			}
		}
	} else {
		dbLocs, _ := h.locationRepo.GetAll(ctx, branchID)
		for _, l := range dbLocs {
			locations = append(locations, l.Name)
		}
	}

	results, err := h.service.SmartSearchMedicine(ctx, query, locations, retailOnly)
	if err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to search medicines", err)
		return
	}

	utils.ResSuccess[[]MedicineSearchDTO](c, "Medicine search completed", results)
}

func (h *MedicineHandler) GetMedicineByID(c *gin.Context) {
	ctx := c.Request.Context()
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil || id == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid medicine ID", nil)
		return
	}

	res, err := h.service.GetMedicineByID(ctx, id)
	if err != nil {
		if errors.Is(err, sysErrors.ErrNotFound) {
			utils.ResFail(c, http.StatusNotFound, "Medicine not found", nil)
			return
		}
		utils.ResError(c, http.StatusInternalServerError, "Failed to load medicine", err)
		return
	}

	utils.ResSuccess[*MedicineResponseDTO](c, "Medicine loaded", res)
}

func (h *MedicineHandler) GetRegionalStock(c *gin.Context) {
	ctx := c.Request.Context()
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		code = strings.TrimSpace(c.Query("code"))
	}

	if code == "" {
		utils.ResFail(c, http.StatusBadRequest, "Medicine code is required", nil)
		return
	}

	var originBranchID uuid.UUID
	if val, exists := c.Get("userBranchID"); exists && val != nil {
		if ubID, ok := val.(uuid.UUID); ok && ubID != uuid.Nil {
			originBranchID = ubID
		}
	}
	if originBranchID == uuid.Nil {
		if bIDStr, exists := c.Get("branchID"); exists {
			if parsed, err := uuid.Parse(fmt.Sprintf("%v", bIDStr)); err == nil {
				originBranchID = parsed
			}
		}
	}

	results, err := h.service.GetRegionalStock(ctx, code, originBranchID)
	if err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to load regional stock: "+err.Error(), err)
		return
	}

	utils.ResSuccess[[]RegionalStockItemDTO](c, "Regional stock loaded", results)
}

func (h *MedicineHandler) BatchCreateMedicines(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	var inputs []MedicineInputDTO
	if err := c.ShouldBindJSON(&inputs); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	if err := h.service.BatchCreateMedicines(ctx, inputs, actorID); err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to batch create medicines: "+err.Error(), err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_BATCH_CREATE", actorID.String(), c.ClientIP(), "SYSTEM", fmt.Sprintf("Batch inserted %d medicines", len(inputs)))
	utils.ResCreated[utils.EmptyResponse](c, fmt.Sprintf("%d medicines created", len(inputs)), utils.EmptyResponse{})
}

func (h *MedicineHandler) BatchUpdateMedicines(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	var inputs []MedicineInputDTO
	if err := c.ShouldBindJSON(&inputs); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	if err := h.service.BatchUpdateMedicines(ctx, inputs, actorID); err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to batch update medicines: "+err.Error(), err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_BATCH_UPDATE", actorID.String(), c.ClientIP(), "SYSTEM", fmt.Sprintf("Batch updated %d medicines", len(inputs)))
	utils.ResSuccess[utils.EmptyResponse](c, fmt.Sprintf("%d medicines updated", len(inputs)), utils.EmptyResponse{})
}

func (h *MedicineHandler) SyncMedicines(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	var inputs []MedicineInputDTO
	if err := c.ShouldBindJSON(&inputs); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	if err := h.service.SyncMedicines(ctx, inputs, actorID); err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to sync medicines: "+err.Error(), err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_SYNC_MEDICINES", actorID.String(), c.ClientIP(), "SYSTEM", fmt.Sprintf("Synced %d medicines", len(inputs)))
	utils.ResSuccess[utils.EmptyResponse](c, fmt.Sprintf("Synced %d medicines", len(inputs)), utils.EmptyResponse{})
}

func (h *MedicineHandler) SyncMedicinesAI(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	count, err := h.service.SyncMedicinesAI(ctx, actorID)
	if err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to enrich medicines via AI: "+err.Error(), err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_SYNC_AI", actorID.String(), c.ClientIP(), "SYSTEM", fmt.Sprintf("AI enriched %d medicines", count))
	utils.ResSuccess[AISyncResponseDTO](c, fmt.Sprintf("AI enriched %d medicines", count), AISyncResponseDTO{UpdatedCount: count})
}

func (h *MedicineHandler) GetMedicineByBarcode(c *gin.Context) {
	ctx := c.Request.Context()
	barcode := strings.TrimSpace(c.Param("code"))

	if barcode == "" {
		utils.ResFail(c, http.StatusBadRequest, "Barcode is required", nil)
		return
	}

	var locations []string
	locParam := c.Query("location")
	if locParam != "" {
		locations = []string{locParam}
	} else {
		branchID := extractActiveBranchID(c)
		dbLocs, _ := h.locationRepo.GetAll(ctx, branchID)
		for _, l := range dbLocs {
			locations = append(locations, l.Name)
		}
	}

	res, err := h.service.GetMedicineByBarcode(ctx, barcode, locations)
	if err != nil {
		if errors.Is(err, sysErrors.ErrNotFound) {
			utils.ResFail(c, http.StatusNotFound, "Medicine with given barcode not found", nil)
			return
		}
		utils.ResError(c, http.StatusInternalServerError, "Failed to fetch medicine by barcode", err)
		return
	}

	utils.ResSuccess[*MedicineResponseDTO](c, "Medicine barcode loaded", res)
}

func (h *MedicineHandler) GetMedicineSubstitutes(c *gin.Context) {
	ctx := c.Request.Context()

	ingredient := strings.TrimSpace(c.Query("ingredient"))
	if ingredient == "" {
		ingredient = strings.TrimSpace(c.Query("active_ingredient"))
	}
	strength := strings.TrimSpace(c.Query("strength"))

	excludeIDStr := c.Query("exclude_id")
	var excludeID uuid.UUID
	if excludeIDStr != "" {
		excludeID, _ = uuid.Parse(excludeIDStr)
	}

	substitutes, err := h.service.GetMedicineSubstitutes(ctx, ingredient, strength, excludeID)
	if err != nil {
		if errors.Is(err, sysErrors.ErrBadRequest) {
			utils.ResFail(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.ResError(c, http.StatusInternalServerError, "Failed to find substitute medicines", err)
		return
	}

	utils.ResSuccess[[]MedicineSubstituteDTO](c, "Substitute medicines loaded", substitutes)
}

func (h *MedicineHandler) VerifyMedicine(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid authorization session", nil)
		return
	}

	idStr := c.Param("id")
	medID, errParse := uuid.Parse(idStr)
	if errParse != nil || medID == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid medicine ID", nil)
		return
	}

	var input VerifyMedicineInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	res, err := h.service.VerifyMedicine(ctx, medID, input, actorID)
	if err != nil {
		utils.ResFail(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.LogSecurityEvent(ctx, "MEDICINE_VERIFIED", actorID.String(), c.ClientIP(), res.ID.String(), fmt.Sprintf("Approved medicine release: %s (%s)", res.Name, res.Code))
	utils.ResSuccess[*MedicineResponseDTO](c, "Medicine master verified and activated", res)
}
