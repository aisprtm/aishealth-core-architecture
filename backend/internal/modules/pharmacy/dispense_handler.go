package pharmacy

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"simrs-backend/internal/broker"
	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/utils"
)

type DispenseHandler struct {
	service   DispenseService
	sseBroker broker.SSEBroker
}

func NewDispenseHandler(service DispenseService, sseBroker broker.SSEBroker) *DispenseHandler {
	return &DispenseHandler{
		service:   service,
		sseBroker: sseBroker,
	}
}

func (h *DispenseHandler) GetPharmacyQueue(c *gin.Context) {
	ctx := c.Request.Context()
	queue, err := h.service.GetPharmacyQueue(ctx)
	if err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to load outpatient pharmacy queue", err)
		return
	}
	utils.ResSuccess[[]OutpatientQueueDTO](c, "Outpatient pharmacy queue loaded", queue)
}

func (h *DispenseHandler) MarkPrescriptionDone(c *gin.Context) {
	ctx := c.Request.Context()
	idStr := c.Param("id")

	prescriptionID, err := uuid.Parse(idStr)
	if err != nil || prescriptionID == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid prescription ID", nil)
		return
	}

	operatorID, err := utils.GetUserIDFromContext(c)
	if err != nil || operatorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	var input DispensePrescriptionInput
	_ = c.ShouldBindJSON(&input)

	if err := h.service.MarkPrescriptionDone(ctx, prescriptionID, operatorID, input); err != nil {
		if errors.Is(err, sysErrors.ErrNotFound) {
			_, strikeCount := utils.SecRegistry.TrackAndEvaluateStrike(operatorID.String())
			utils.TarpitActor(ctx, strikeCount)
			utils.TriggerBlindMitigation(c, "PHARMACY_RX_IDOR", operatorID.String(), "Unauthorized prescription dispense attempt")
			return
		}
		if errors.Is(err, sysErrors.ErrUnprocessableEntity) {
			utils.ResFail(c, http.StatusUnprocessableEntity, err.Error(), nil)
			return
		}
		utils.ResFail(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_DISPENSE_DONE", operatorID.String(), c.ClientIP(), prescriptionID.String(), "Outpatient prescription dispensed and FEFO stock deducted")
	utils.ResSuccess[utils.EmptyResponse](c, "Prescription processed and stock deducted", utils.EmptyResponse{})
}

func (h *DispenseHandler) GetInpatientPharmacyQueue(c *gin.Context) {
	ctx := c.Request.Context()
	queue, err := h.service.GetInpatientPharmacyQueue(ctx)
	if err != nil {
		utils.ResError(c, http.StatusInternalServerError, "Failed to load inpatient UDD queue", err)
		return
	}
	utils.ResSuccess[[]InpatientQueueDTO](c, "Inpatient UDD queue loaded", queue)
}

func (h *DispenseHandler) DispatchInpatientUDD(c *gin.Context) {
	ctx := c.Request.Context()
	idStr := c.Param("id")

	prescriptionID, err := uuid.Parse(idStr)
	if err != nil || prescriptionID == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid prescription ID", nil)
		return
	}

	operatorID, err := utils.GetUserIDFromContext(c)
	if err != nil || operatorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	if err := h.service.DispatchInpatientUDD(ctx, prescriptionID, operatorID); err != nil {
		if errors.Is(err, sysErrors.ErrNotFound) {
			_, strikeCount := utils.SecRegistry.TrackAndEvaluateStrike(operatorID.String())
			utils.TarpitActor(ctx, strikeCount)
			utils.TriggerBlindMitigation(c, "PHARMACY_UDD_IDOR", operatorID.String(), "Unauthorized inpatient UDD dispatch attempt")
			return
		}
		if errors.Is(err, sysErrors.ErrUnprocessableEntity) {
			utils.ResFail(c, http.StatusUnprocessableEntity, err.Error(), nil)
			return
		}
		utils.ResError(c, http.StatusInternalServerError, "Failed to dispatch UDD: "+err.Error(), err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_UDD_DISPATCH", operatorID.String(), c.ClientIP(), prescriptionID.String(), "Inpatient UDD dispatched and FEFO stock deducted")
	utils.ResSuccess[utils.EmptyResponse](c, "Inpatient UDD medication dispatched to ward", utils.EmptyResponse{})
}

func (h *DispenseHandler) StreamPharmacyOrders(c *gin.Context) {
	if h.sseBroker == nil {
		utils.ResError(c, http.StatusInternalServerError, "Real-time streaming service unavailable", nil)
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	messageChan := h.sseBroker.Subscribe()
	defer func() {
		h.sseBroker.Unsubscribe(messageChan)
	}()

	_, _ = c.Writer.Write([]byte("event: connected\ndata: OK\n\n"))
	c.Writer.Flush()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case msg, ok := <-messageChan:
			if ok {
				_, _ = fmt.Fprintf(w, "event: pharmacy_queue\ndata: %s\n\n", msg)
				return true
			}
			return false
		}
	})
}

func (h *DispenseHandler) RequestPrescriptionRevision(c *gin.Context) {
	ctx := c.Request.Context()
	idStr := c.Param("id")

	prescriptionID, err := uuid.Parse(idStr)
	if err != nil || prescriptionID == uuid.Nil {
		utils.ResFail(c, http.StatusBadRequest, "Invalid prescription ID", nil)
		return
	}

	operatorID, err := utils.GetUserIDFromContext(c)
	if err != nil || operatorID == uuid.Nil {
		utils.ResFail(c, http.StatusUnauthorized, "Invalid session", nil)
		return
	}

	var input RequestRevisionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResFail(c, http.StatusBadRequest, utils.FormatValidationError(err), nil)
		return
	}

	if err := h.service.RequestPrescriptionRevision(ctx, prescriptionID, operatorID, input); err != nil {
		if errors.Is(err, sysErrors.ErrConflict) {
			utils.ResFail(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.ResError(c, http.StatusInternalServerError, "Failed to request prescription revision: "+err.Error(), err)
		return
	}

	utils.LogSecurityEvent(ctx, "PHARMACY_REVISION_REQUESTED", operatorID.String(), c.ClientIP(), prescriptionID.String(), "Pharmacist requested prescription revision: "+input.Category)
	utils.ResSuccess[utils.EmptyResponse](c, "Prescription revision request sent to attending physician", utils.EmptyResponse{})
}
