package pharmacy

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"simrs-backend/internal/utils"
)

type DrugClassHandler struct {
	service DrugClassService
}

func NewDrugClassHandler(service DrugClassService) *DrugClassHandler {
	return &DrugClassHandler{service: service}
}

func (h *DrugClassHandler) GetDrugClasses(c *gin.Context) {
	ctx := c.Request.Context()
	list, err := h.service.GetAllDrugClasses(ctx)
	if err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to load master drug classes", err)
		return
	}
	utils.ResSuccess[[]DrugClassResponseDTO](c, "Master drug classes loaded", list)
}

func (h *DrugClassHandler) CreateDrugClass(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid authorization session", nil)
		return
	}

	var input CreateDrugClassInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	res, err := h.service.CreateDrugClass(ctx, input, actorID)
	if err != nil {
		utils.ResFail(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.LogSecurityEvent(ctx, "DRUG_CLASS_CREATED", actorID.String(), c.ClientIP(), res.ID.String(), fmt.Sprintf("Created drug class: %s (%s)", res.Name, res.Code))
	utils.ResCreated[*DrugClassResponseDTO](c, "Drug class created", res)
}

func (h *DrugClassHandler) UpdateDrugClass(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid authorization session", nil)
		return
	}

	idParam := c.Param("id")
	classID, errParse := uuid.Parse(idParam)
	if errParse != nil || classID == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid drug class ID", nil)
		return
	}

	var input UpdateDrugClassInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	res, err := h.service.UpdateDrugClass(ctx, classID, input, actorID)
	if err != nil {
		utils.ResFail(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.LogSecurityEvent(ctx, "DRUG_CLASS_UPDATED", actorID.String(), c.ClientIP(), res.ID.String(), fmt.Sprintf("Updated drug class policy: %s (RetailAllowed: %t)", res.Name, res.IsRetailAllowed))
	utils.ResSuccess[*DrugClassResponseDTO](c, "Drug class policy updated", res)
}

func (h *DrugClassHandler) DeleteDrugClass(c *gin.Context) {
	ctx := c.Request.Context()
	actorID, err := utils.GetUserIDFromContext(c)
	if err != nil || actorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid authorization session", nil)
		return
	}

	idParam := c.Param("id")
	classID, errParse := uuid.Parse(idParam)
	if errParse != nil || classID == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid drug class ID", nil)
		return
	}

	if err := h.service.DeleteDrugClass(ctx, classID, actorID); err != nil {
		utils.ResFail(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.LogSecurityEvent(ctx, "DRUG_CLASS_DELETED", actorID.String(), c.ClientIP(), classID.String(), "Deleted custom drug class")
	utils.ResSuccess[utils.EmptyResponse](c, "Drug class deleted", utils.EmptyResponse{})
}
