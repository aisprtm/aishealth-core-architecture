package pharmacy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"simrs-backend/internal/broker"
	"simrs-backend/internal/database"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type DispenseService interface {
	GetPharmacyQueue(ctx context.Context) ([]OutpatientQueueDTO, error)
	MarkPrescriptionDone(ctx context.Context, medRecID uuid.UUID, operatorID uuid.UUID, input DispensePrescriptionInput) error
	GetInpatientPharmacyQueue(ctx context.Context) ([]InpatientQueueDTO, error)
	DispatchInpatientUDD(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID) error
	TriggerNewOrderNotification(orderData string)
	RequestPrescriptionRevision(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, input RequestRevisionInput) error
}

type dispenseService struct {
	repo         DispenseRepository
	locationRepo LocationRepository
	sseBroker    broker.SSEBroker
}

func NewDispenseService(
	repo DispenseRepository,
	locRepo LocationRepository,
	sseBroker broker.SSEBroker,
) DispenseService {
	return &dispenseService{
		repo:         repo,
		locationRepo: locRepo,
		sseBroker:    sseBroker,
	}
}

func (s *dispenseService) getOperatorName(ctx context.Context, actorID uuid.UUID) string {
	if actorID == uuid.Nil {
		return "System"
	}
	if user, err := s.repo.GetUserByID(ctx, actorID); err == nil && user != nil && user.FullName != "" {
		return user.FullName
	}
	return fmt.Sprintf("Operator-%s", actorID.String()[:8])
}

func (s *dispenseService) GetPharmacyQueue(ctx context.Context) ([]OutpatientQueueDTO, error) {
	records, err := s.repo.GetPharmacyQueueRecords(ctx)
	if err != nil {
		return make([]OutpatientQueueDTO, 0), err
	}

	totalRecords := len(records)
	if totalRecords == 0 {
		return make([]OutpatientQueueDTO, 0), nil
	}

	var branchID *uuid.UUID
	if bVal := ctx.Value("branchID"); bVal != nil {
		if bID, ok := bVal.(uuid.UUID); ok && bID != uuid.Nil {
			branchID = &bID
		}
	}

	dbLocations, _ := s.locationRepo.GetAll(ctx, branchID)
	locApp := utils.GetAppLocation()

	tagToLocations := make(map[string][]string, len(dbLocations)*2)
	universalLocations := make([]string, 0, len(dbLocations))

	for _, loc := range dbLocations {
		rawScopes := loc.CoverageScopes
		if len(rawScopes) == 0 || string(rawScopes) == "[]" || string(rawScopes) == "null" {
			universalLocations = append(universalLocations, loc.Name)
			continue
		}

		var scopes []string
		if errJson := json.Unmarshal(rawScopes, &scopes); errJson == nil && len(scopes) > 0 {
			for _, sc := range scopes {
				cleanTag := strings.ToUpper(strings.TrimSpace(sc))
				if cleanTag != "" {
					tagToLocations[cleanTag] = append(tagToLocations[cleanTag], loc.Name)
				}
			}
		} else {
			universalLocations = append(universalLocations, loc.Name)
		}
	}

	response := make([]OutpatientQueueDTO, 0, totalRecords)

	for _, r := range records {
		validLocSet := make(map[string]struct{}, len(universalLocations)+5)
		for _, u := range universalLocations {
			validLocSet[u] = struct{}{}
		}

		validLocSet[DepotCompoundingRoom] = struct{}{}
		validLocSet[DepotOutpatientMain] = struct{}{}
		validLocSet[DepotRetailMain] = struct{}{}

		tagService := "SERVICE:" + strings.ToUpper(strings.TrimSpace(r.ServiceType))
		tagUnit := "UNIT:" + strings.ToUpper(strings.TrimSpace(r.Polyclinic))

		for _, locName := range tagToLocations[tagService] {
			validLocSet[locName] = struct{}{}
		}
		for _, locName := range tagToLocations[tagUnit] {
			validLocSet[locName] = struct{}{}
		}

		totalItems := len(r.Prescription.Items)
		medicines := make([]OutpatientQueueItemDTO, 0, totalItems)

		if r.Prescription.ID != uuid.Nil && totalItems > 0 {
			for i := 0; i < totalItems; i++ {
				item := &r.Prescription.Items[i]
				primaryStock := 0
				totalBatches := len(item.Medicine.Batches)
				locationMap := make(map[string]int, totalBatches)

				if item.Medicine.ID != uuid.Nil && totalBatches > 0 {
					for bIdx := 0; bIdx < totalBatches; bIdx++ {
						b := &item.Medicine.Batches[bIdx]
						locationMap[b.Location] += b.Stock
						if _, exists := validLocSet[b.Location]; exists {
							primaryStock += b.Stock
						}
					}
				}

				locStocks := make([]LocationStockDTO, 0, len(locationMap))
				for loc, stk := range locationMap {
					locStocks = append(locStocks, LocationStockDTO{Location: loc, Stock: stk})
				}

				medicines = append(medicines, OutpatientQueueItemDTO{
					ID:             item.Medicine.ID,
					MedicineID:     item.MedicineID,
					Name:           item.Medicine.Name,
					Price:          item.Medicine.Price,
					Qty:            item.Quantity,
					Note:           item.Notes,
					RacikanName:    item.RacikanName,
					PrimaryStock:   primaryStock,
					LocationStocks: locStocks,
				})
			}
		}

		status := "Pending"
		if r.Prescription.Status == "done" || r.Prescription.Status == "selesai" {
			status = "Completed"
		}

		response = append(response, OutpatientQueueDTO{
			ID:            r.ID,
			InvoiceNumber: fmt.Sprintf("RX-%s", r.ID.String()[:8]),
			CreatedAt:     r.Prescription.CreatedAt.In(locApp),
			PatientName:   r.Patient.FullName,
			DoctorName:    r.Doctor.FullName,
			VisitDate:     r.CreatedAt.In(locApp).Format("02 Jan 2006 15:04"),
			Diagnosis:     r.Diagnosis,
			Medicines:     medicines,
			Status:        status,
		})
	}

	return response, nil
}

func (s *dispenseService) MarkPrescriptionDone(ctx context.Context, medRecID uuid.UUID, operatorID uuid.UUID, input DispensePrescriptionInput) error {
	if operatorID == uuid.Nil {
		return errors.New("unauthorized: operatorID cannot be empty")
	}

	now := utils.NowUTC()

	if err := s.repo.ValidatePharmacistPrivilege(ctx, operatorID, now); err != nil {
		return err
	}

	targetPrescriptionID, errResolve := s.repo.ResolvePrescriptionID(ctx, medRecID)
	if errResolve != nil {
		targetPrescriptionID = medRecID
	}

	operator, errUser := s.repo.GetUserByID(ctx, operatorID)
	if errUser != nil || operator == nil {
		return errors.New("pharmacist-in-charge user record not found")
	}

	if input.AuthPIN != "" {
		if len(input.AuthPIN) != 6 {
			return errors.New("invalid PIN format: must be exactly 6 numeric digits")
		}

		if operator.HashedPin == nil || *operator.HashedPin == "" {
			return errors.New("authorization PIN not configured on pharmacist profile")
		}

		if err := bcrypt.CompareHashAndPassword([]byte(*operator.HashedPin), []byte(input.AuthPIN)); err != nil {
			return errors.New("invalid Pharmacist-in-Charge authorization PIN")
		}
	}

	operatorName := s.getOperatorName(ctx, operatorID)

	auditPayload, _ := json.Marshal(DispenseAuditPayloadDTO{
		Event:           "OUTPATIENT_PRESCRIPTION_DISPENSED",
		PrescriptionID:  targetPrescriptionID,
		MedicalRecordID: &medRecID,
		OperatorID:      operatorID,
		OperatorName:    operatorName,
		Timestamp:       now,
	})

	outbox := &models.OutboxEvent{
		ID:        uuid.Must(uuid.NewV7()),
		QueueName: "audit_trail_billing",
		Payload:   string(auditPayload),
		Status:    "pending",
		CreatedAt: now,
	}

	_, _, err := s.repo.ProcessOutpatientDispense(ctx, targetPrescriptionID, operatorID, operatorName, input.AuthPIN, outbox)
	if err != nil {
		return err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	if s.sseBroker != nil {
		s.sseBroker.Broadcast("PHARMACY_QUEUE_UPDATED", []byte(`{"message": "Outpatient prescription dispensed"}`))
	}

	return nil
}

func (s *dispenseService) GetInpatientPharmacyQueue(ctx context.Context) ([]InpatientQueueDTO, error) {
	records, err := s.repo.GetInpatientPharmacyQueueRecords(ctx)
	if err != nil {
		return make([]InpatientQueueDTO, 0), err
	}

	locApp := utils.GetAppLocation()
	response := make([]InpatientQueueDTO, 0, len(records))

	for _, r := range records {
		if r.Prescription.ID == uuid.Nil || len(r.Prescription.Items) == 0 {
			continue
		}

		itemsCount := len(r.Prescription.Items)
		items := make([]InpatientQueueItemDTO, 0, itemsCount)
		for i := 0; i < itemsCount; i++ {
			item := &r.Prescription.Items[i]
			items = append(items, InpatientQueueItemDTO{
				MedicineName: item.Medicine.Name,
				Quantity:     item.Quantity,
				Notes:        item.Notes,
				DoseUnit:     item.DoseUnit,
			})
		}

		wardName, bedNumber := "Inpatient Ward", "-"
		admission, _ := s.repo.GetActiveInpatientAdmission(ctx, r.PatientID)
		if admission != nil && admission.ID != uuid.Nil && admission.Bed.ID != uuid.Nil {
			wardName, bedNumber = admission.Bed.Ward.Name, admission.Bed.BedNumber
		}

		response = append(response, InpatientQueueDTO{
			ID:          r.Prescription.ID,
			PatientName: r.Patient.FullName,
			WardName:    wardName,
			BedNumber:   bedNumber,
			TimeOrdered: r.Prescription.CreatedAt.In(locApp).Format("15:04"),
			Items:       items,
		})
	}

	return response, nil
}

func (s *dispenseService) DispatchInpatientUDD(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID) error {
	if operatorID == uuid.Nil {
		return errors.New("unauthorized: operatorID cannot be empty")
	}

	now := utils.NowUTC()

	if err := s.repo.ValidatePharmacistPrivilege(ctx, operatorID, now); err != nil {
		return err
	}

	targetPrescriptionID, errResolve := s.repo.ResolvePrescriptionID(ctx, prescriptionID)
	if errResolve != nil {
		targetPrescriptionID = prescriptionID
	}

	operatorName := s.getOperatorName(ctx, operatorID)

	auditPayload, _ := json.Marshal(DispenseAuditPayloadDTO{
		Event:          "INPATIENT_UDD_DISPATCHED",
		PrescriptionID: targetPrescriptionID,
		OperatorID:     operatorID,
		OperatorName:   operatorName,
		Timestamp:      now,
	})

	outbox := &models.OutboxEvent{
		ID:        uuid.Must(uuid.NewV7()),
		QueueName: "audit_trail_billing",
		Payload:   string(auditPayload),
		Status:    "pending",
		CreatedAt: now,
	}

	if err := s.repo.ProcessInpatientDispense(ctx, targetPrescriptionID, operatorID, operatorName, outbox); err != nil {
		return err
	}

	_ = database.ClearCacheByPattern(ctx, "medicines:*")

	if s.sseBroker != nil {
		s.sseBroker.Broadcast("PHARMACY_QUEUE_UPDATED", []byte(`{"message": "Inpatient UDD dispatched to ward"}`))
	}

	return nil
}

func (s *dispenseService) TriggerNewOrderNotification(orderData string) {
	if s.sseBroker != nil {
		s.sseBroker.Broadcast("PHARMACY_QUEUE_UPDATED", []byte(orderData))
	}
}

func (s *dispenseService) RequestPrescriptionRevision(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, input RequestRevisionInput) error {
	if operatorID == uuid.Nil {
		return errors.New("unauthorized: operatorID cannot be empty")
	}

	targetID, errResolve := s.repo.ResolvePrescriptionID(ctx, prescriptionID)
	if errResolve != nil {
		targetID = prescriptionID
	}

	now := utils.NowUTC()

	auditPayload, _ := json.Marshal(DispenseAuditPayloadDTO{
		Event:            "PRESCRIPTION_REVISION_REQUESTED",
		PrescriptionID:   targetID,
		PharmacistID:     operatorID,
		RevisionCategory: input.Category,
		PharmacistNote:   input.Note,
		Timestamp:        now,
	})

	outbox := &models.OutboxEvent{
		ID:        uuid.Must(uuid.NewV7()),
		QueueName: "audit_trail_clinical",
		Payload:   string(auditPayload),
		Status:    "pending",
		CreatedAt: now,
	}

	if err := s.repo.RequestPrescriptionRevision(ctx, targetID, operatorID, input.Category, input.Note, outbox); err != nil {
		return err
	}

	if s.sseBroker != nil {
		s.sseBroker.Broadcast("PHARMACY_QUEUE_UPDATED", []byte(`{"event": "REVISION_REQUESTED", "message": "Prescription returned to physician for revision"}`))
		s.sseBroker.Broadcast("DOCTOR_QUEUE_UPDATED", []byte(`{"event": "REVISION_REQUESTED", "message": "Patient returned from pharmacy for prescription revision"}`))
	}

	return nil
}
