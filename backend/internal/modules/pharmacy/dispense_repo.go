package pharmacy

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"simrs-backend/internal/domain/credential"
	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

const (
	DepotOutpatientMain  = "Main Outpatient Pharmacy Depot"
	DepotInpatientMain   = "Inpatient Pharmacy Depot"
	DepotRetailMain      = "Commercial Retail Pharmacy"
	DepotCompoundingRoom = "Compounding Room"
)

type DispenseRepository interface {
	GetPharmacyQueueRecords(ctx context.Context) ([]models.MedicalRecord, error)
	GetInpatientPharmacyQueueRecords(ctx context.Context) ([]models.MedicalRecord, error)
	GetActiveInpatientAdmission(ctx context.Context, patientID uuid.UUID) (*models.InpatientAdmission, error)
	ProcessOutpatientDispense(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, operatorName string, authPIN string, outbox *models.OutboxEvent) (*models.MedicalRecord, []DispenseResult, error)
	ProcessInpatientDispense(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, operatorName string, outbox *models.OutboxEvent) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	InsertOutbox(ctx context.Context, event *models.OutboxEvent) error
	ValidatePharmacistPrivilege(ctx context.Context, operatorID uuid.UUID, targetDate time.Time) error
	ResolvePrescriptionID(ctx context.Context, targetID uuid.UUID) (uuid.UUID, error)
	RequestPrescriptionRevision(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, category string, note string, outbox *models.OutboxEvent) error
}

type dispenseRepository struct {
	db      *gorm.DB
	credVal credential.CredentialValidator
}

func NewDispenseRepository(db *gorm.DB, credVal credential.CredentialValidator) DispenseRepository {
	return &dispenseRepository{
		db:      db,
		credVal: credVal,
	}
}

func (r *dispenseRepository) withTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	if _, isTx := r.db.Statement.ConnPool.(gorm.TxCommitter); isTx {
		return fn(r.db.WithContext(ctx))
	}
	return r.db.WithContext(ctx).Transaction(fn)
}

func (r *dispenseRepository) ValidatePharmacistPrivilege(ctx context.Context, operatorID uuid.UUID, targetDate time.Time) error {
	if r.credVal != nil {
		if errVal := r.credVal.ValidateStaffPrivilege(ctx, r.db, operatorID, "SIPA", uuid.Nil, targetDate); errVal != nil {
			return fmt.Errorf("%w: pharmacy authorization rejected; pharmacist lacks a verified active SIPA license", sysErrors.ErrUnprocessableEntity)
		}
	}
	return nil
}

func (r *dispenseRepository) ResolvePrescriptionID(ctx context.Context, targetID uuid.UUID) (uuid.UUID, error) {
	var rx models.Prescription
	if err := r.db.WithContext(ctx).
		Session(&gorm.Session{NewDB: true}).
		Select("id").
		Where("(id = ? OR medical_record_id = ?) AND deleted_at IS NULL", targetID, targetID).
		First(&rx).Error; err == nil {
		return rx.ID, nil
	}

	var tx models.Transaction
	if err := r.db.WithContext(ctx).
		Session(&gorm.Session{NewDB: true}).
		Select("medical_record_id").
		Where("id = ? AND deleted_at IS NULL", targetID).
		First(&tx).Error; err == nil && tx.MedicalRecordID != nil {
		if errRx := r.db.WithContext(ctx).
			Session(&gorm.Session{NewDB: true}).
			Select("id").
			Where("medical_record_id = ? AND deleted_at IS NULL", *tx.MedicalRecordID).
			First(&rx).Error; errRx == nil {
			return rx.ID, nil
		}
	}

	return targetID, nil
}

func (r *dispenseRepository) GetPharmacyQueueRecords(ctx context.Context) ([]models.MedicalRecord, error) {
	records := make([]models.MedicalRecord, 0)
	err := r.db.WithContext(ctx).
		Preload("Patient").
		Preload("Doctor").
		Preload("Prescription").
		Preload("Prescription.Items").
		Preload("Prescription.Items.Medicine").
		Preload("Prescription.Items.Medicine.Batches", "stock > 0 AND deleted_at IS NULL").
		Joins("JOIN prescriptions p ON p.medical_record_id = medical_records.id AND p.deleted_at IS NULL").
		Where("p.status = ?", "pending_pharmacy").
		Where("medical_records.service_type = ?", "Rawat Jalan").
		Where("medical_records.deleted_at IS NULL").
		Order("p.created_at ASC").
		Find(&records).Error
	return records, err
}

func (r *dispenseRepository) GetInpatientPharmacyQueueRecords(ctx context.Context) ([]models.MedicalRecord, error) {
	records := make([]models.MedicalRecord, 0)
	err := r.db.WithContext(ctx).
		Preload("Patient").
		Preload("Doctor").
		Preload("Prescription").
		Preload("Prescription.Items").
		Preload("Prescription.Items.Medicine").
		Joins("JOIN prescriptions p ON p.medical_record_id = medical_records.id AND p.deleted_at IS NULL").
		Where("p.status = ?", "pending_pharmacy").
		Where("medical_records.service_type = ?", "Rawat Inap").
		Where("medical_records.deleted_at IS NULL").
		Order("p.created_at ASC").
		Find(&records).Error
	return records, err
}

func (r *dispenseRepository) GetActiveInpatientAdmission(ctx context.Context, patientID uuid.UUID) (*models.InpatientAdmission, error) {
	if !r.db.Migrator().HasTable("inpatient_admissions") {
		return nil, nil
	}

	var admission models.InpatientAdmission
	err := r.db.WithContext(ctx).
		Preload("Bed.Ward").
		Where("patient_id = ? AND status = 'active' AND deleted_at IS NULL", patientID).
		First(&admission).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &admission, nil
}

func (r *dispenseRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "id = ? AND deleted_at IS NULL", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *dispenseRepository) InsertOutbox(ctx context.Context, event *models.OutboxEvent) error {
	if event == nil {
		return errors.New("outbox event cannot be nil")
	}
	if event.ID == uuid.Nil {
		event.ID = uuid.Must(uuid.NewV7())
	}
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *dispenseRepository) ProcessOutpatientDispense(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, operatorName string, authPIN string, outbox *models.OutboxEvent) (*models.MedicalRecord, []DispenseResult, error) {
	var medRec models.MedicalRecord
	dispenseResults := make([]DispenseResult, 0)

	err := r.withTx(ctx, func(tx *gorm.DB) error {
		txCtx := context.WithValue(tx.Statement.Context, "userID", operatorID)

		var operator models.User
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Where("id = ? AND deleted_at IS NULL", operatorID).
			First(&operator).Error; err != nil {
			return errors.New("pharmacist-in-charge user record not found")
		}

		var prescription models.Prescription
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Items.Medicine").
			Where("id = ? AND deleted_at IS NULL", prescriptionID).
			First(&prescription).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return sysErrors.ErrNotFound
			}
			return err
		}

		if prescription.Status == "done" {
			return fmt.Errorf("%w: prescription has already been dispensed", sysErrors.ErrConflict)
		}

		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			First(&medRec, "id = ? AND deleted_at IS NULL", prescription.MedicalRecordID).Error; err != nil {
			return err
		}

		// Deterministic lock ordering by MedicineID prevents cross-transaction deadlocks.
		slices.SortFunc(prescription.Items, func(a, b models.PrescriptionItem) int {
			return cmp.Compare(a.MedicineID.String(), b.MedicineID.String())
		})

		var allLocations []models.PharmacyLocation
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("system_operation", true).
			Where("is_active = true AND deleted_at IS NULL").
			Find(&allLocations).Error; err != nil {
			return fmt.Errorf("failed to query active pharmacy depots: %w", err)
		}

		locMap := make(map[string]struct{}, len(allLocations)+3)
		locMap[DepotCompoundingRoom] = struct{}{}
		locMap[DepotOutpatientMain] = struct{}{}
		locMap[DepotRetailMain] = struct{}{}

		tagService := "SERVICE:" + strings.ToUpper(strings.TrimSpace(medRec.ServiceType))
		tagUnit := "UNIT:" + strings.ToUpper(strings.TrimSpace(medRec.Polyclinic))

		for _, l := range allLocations {
			rawScopes := l.CoverageScopes
			if len(rawScopes) == 0 || string(rawScopes) == "[]" || string(rawScopes) == "null" {
				locMap[l.Name] = struct{}{}
				continue
			}

			var scopes []string
			if errJson := json.Unmarshal(rawScopes, &scopes); errJson == nil {
				for _, sc := range scopes {
					clean := strings.ToUpper(strings.TrimSpace(sc))
					if clean == tagService || clean == tagUnit {
						locMap[l.Name] = struct{}{}
						break
					}
				}
			}
		}

		validLocations := make([]string, 0, len(locMap))
		for l := range locMap {
			validLocations = append(validLocations, l)
		}

		grandTotalHPP := decimal.Zero
		grandTotalMedicine := decimal.Zero
		var detailsToCreate []models.TransactionDetail
		now := utils.NowUTC()

		pinAlreadyVerified := false

		for _, item := range prescription.Items {
			if strings.ToUpper(item.CoverageType) == "RESEP_LUAR" {
				continue
			}
			quantityFloat := item.Quantity
			if math.IsNaN(quantityFloat) || math.IsInf(quantityFloat, 0) || quantityFloat <= 0 || quantityFloat >= float64(^uint(0)>>1) {
				return fmt.Errorf("%w: quantity for medicine %s must be positive and finite", sysErrors.ErrUnprocessableEntity, item.Medicine.Name)
			}

			drugClass := strings.ToUpper(item.Medicine.DrugClass)
			isRestricted := item.Medicine.RequiresAPJApproval ||
				strings.Contains(drugClass, "PSIKOTROPIKA") ||
				strings.Contains(drugClass, "NARKOTIK")

			if isRestricted && !pinAlreadyVerified {
				if authPIN == "" {
					return fmt.Errorf("%w: controlled substance %s requires Pharmacist-in-Charge PIN authorization", sysErrors.ErrUnprocessableEntity, item.Medicine.Name)
				}
				if operator.HashedPin == nil || *operator.HashedPin == "" {
					return fmt.Errorf("%w: Pharmacist-in-Charge has not configured an authorization PIN", sysErrors.ErrUnprocessableEntity)
				}
				if err := bcrypt.CompareHashAndPassword([]byte(*operator.HashedPin), []byte(authPIN)); err != nil {
					return fmt.Errorf("%w: invalid Pharmacist-in-Charge authorization PIN", sysErrors.ErrUnprocessableEntity)
				}
				pinAlreadyVerified = true
			}

			requestedQty := int(math.Ceil(item.Quantity))
			if requestedQty <= 0 {
				continue
			}

			var masterMed models.Medicine
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND deleted_at IS NULL", item.MedicineID).
				First(&masterMed).Error; err != nil {
				return err
			}

			var batches []models.MedicineBatch
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("medicine_id = ? AND location IN ? AND stock > 0 AND expired_date > ? AND deleted_at IS NULL", item.MedicineID, validLocations, utils.NowUTC()).
				Order("expired_date ASC, id ASC").
				Find(&batches).Error; err != nil {
				return err
			}

			remainingQty := requestedQty
			accumulatedCOGS := decimal.Zero

			for _, batch := range batches {
				if remainingQty <= 0 {
					break
				}
				deduct := remainingQty
				if batch.Stock < deduct {
					deduct = batch.Stock
				}

				batchUpdate := models.MedicineBatch{
					Stock:     batch.Stock - deduct,
					AuditBase: models.AuditBase{UpdatedBy: operatorID},
				}
				if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
					Set("userID", operatorID).
					Set("system_operation", true).
					Model(&models.MedicineBatch{}).
					Where("id = ?", batch.ID).
					Select("Stock", "UpdatedBy").
					Updates(&batchUpdate).Error; err != nil {
					return err
				}

				deductDec := decimal.NewFromInt(int64(deduct))
				accumulatedCOGS = accumulatedCOGS.Add(deductDec.Mul(batch.BasePrice))

				refDoc := fmt.Sprintf("RJ-%s", prescription.ID.String()[:8])
				ledger := models.PharmacyLedger{
					ID:           uuid.Must(uuid.NewV7()),
					MedicineID:   item.MedicineID,
					BatchID:      batch.ID,
					Location:     batch.Location,
					MutationType: "OUT",
					Quantity:     deduct,
					Balance:      batch.Stock - deduct,
					ReferenceDoc: refDoc,
					Notes:        "Outpatient Prescription Dispense (FEFO)",
					OperatorID:   &operatorID,
					OperatorName: operatorName,
					CreatedAt:    now,
				}
				if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
					Set("userID", operatorID).
					Set("system_operation", true).
					Omit(clause.Associations).
					Create(&ledger).Error; err != nil {
					return err
				}

				dispenseResults = append(dispenseResults, DispenseResult{
					MedicineID:   item.MedicineID,
					MedicineCode: item.Medicine.Code,
					Quantity:     deduct,
					BatchInfo: utils.DispensedBatch{
						BatchNumber: batch.BatchNumber,
						ExpiredDate: batch.ExpiredDate,
						Quantity:    deduct,
					},
				})

				remainingQty -= deduct
			}

			if remainingQty > 0 {
				return fmt.Errorf("%w: insufficient depot stock for %s (shortage: %d units)", sysErrors.ErrConflict, item.Medicine.Name, remainingQty)
			}

			medUpdate := models.Medicine{
				Stock:     masterMed.Stock - requestedQty,
				AuditBase: models.AuditBase{UpdatedBy: operatorID},
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Model(&models.Medicine{}).
				Where("id = ?", masterMed.ID).
				Select("Stock", "UpdatedBy").
				Updates(&medUpdate).Error; err != nil {
				return err
			}

			requestedQtyDec := decimal.NewFromInt(int64(requestedQty))
			subTotal := item.PriceAtMoment.Mul(requestedQtyDec).Round(2)
			grandTotalMedicine = grandTotalMedicine.Add(subTotal)
			grandTotalHPP = grandTotalHPP.Add(accumulatedCOGS)

			detailsToCreate = append(detailsToCreate, models.TransactionDetail{
				ID:          uuid.Must(uuid.NewV7()),
				ItemName:    item.Medicine.Name,
				Quantity:    requestedQtyDec,
				Satuan:      item.Medicine.Unit,
				HargaSatuan: item.PriceAtMoment,
				SubTotal:    subTotal,
				HPP:         accumulatedCOGS,
				AuditBase: models.AuditBase{
					CreatedBy: operatorID,
					UpdatedBy: operatorID,
				},
				CreatedAt: now,
				UpdatedAt: now,
			})
		}

		var activeTx models.Transaction
		errFindTx := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("medical_record_id = ? AND deleted_at IS NULL", medRec.ID).
			First(&activeTx).Error

		if errFindTx != nil {
			if !errors.Is(errFindTx, gorm.ErrRecordNotFound) {
				return fmt.Errorf("failed to query active outpatient transaction: %w", errFindTx)
			}
			activeTx = models.Transaction{
				ID:              uuid.Must(uuid.NewV7()),
				MedicalRecordID: &medRec.ID,
				InvoiceNumber:   fmt.Sprintf("INV-%s-%s", now.Format("20060102"), medRec.ID.String()[:8]),
				Status:          "AWAITING_PAYMENT",
				TotalMedicine:   grandTotalMedicine,
				TotalHPP:        grandTotalHPP,
				GrandTotal:      grandTotalMedicine,
				AuditBase: models.AuditBase{
					CreatedBy: operatorID,
					UpdatedBy: operatorID,
				},
				CreatedAt: now,
				UpdatedAt: now,
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Omit(clause.Associations).
				Create(&activeTx).Error; err != nil {
				return err
			}
		} else {
			txUpdate := models.Transaction{
				Status:        "AWAITING_PAYMENT",
				TotalMedicine: activeTx.TotalMedicine.Add(grandTotalMedicine),
				TotalHPP:      activeTx.TotalHPP.Add(grandTotalHPP),
				GrandTotal:    activeTx.GrandTotal.Add(grandTotalMedicine),
				AuditBase:     models.AuditBase{UpdatedBy: operatorID},
				UpdatedAt:     now,
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Model(&models.Transaction{}).
				Where("id = ?", activeTx.ID).
				Select("Status", "TotalMedicine", "TotalHPP", "GrandTotal", "UpdatedBy", "UpdatedAt").
				Updates(&txUpdate).Error; err != nil {
				return err
			}
		}

		for i := range detailsToCreate {
			detailsToCreate[i].TransactionID = activeTx.ID
		}
		if len(detailsToCreate) > 0 {
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Omit(clause.Associations).
				Create(&detailsToCreate).Error; err != nil {
				return err
			}
		}

		rxUpdate := models.Prescription{
			Status:    "done",
			AuditBase: models.AuditBase{UpdatedBy: operatorID},
			UpdatedAt: now,
		}
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Model(&models.Prescription{}).
			Where("id = ?", prescription.ID).
			Select("Status", "UpdatedBy", "UpdatedAt").
			Updates(&rxUpdate).Error; err != nil {
			return err
		}

		if outbox != nil {
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Omit(clause.Associations).
				Create(outbox).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, nil, err
	}
	return &medRec, dispenseResults, nil
}

func (r *dispenseRepository) ProcessInpatientDispense(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, operatorName string, outbox *models.OutboxEvent) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		txCtx := context.WithValue(tx.Statement.Context, "userID", operatorID)

		var prescription models.Prescription
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Items.Medicine").
			Where("id = ? AND deleted_at IS NULL", prescriptionID).
			First(&prescription).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return sysErrors.ErrNotFound
			}
			return err
		}

		if prescription.Status == "dispatched_to_ward" || prescription.Status == "done" {
			return fmt.Errorf("%w: inpatient UDD prescription has already been dispatched", sysErrors.ErrConflict)
		}

		var medRec models.MedicalRecord
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Select("patient_id", "id").
			First(&medRec, "id = ? AND deleted_at IS NULL", prescription.MedicalRecordID).Error; err != nil {
			return err
		}

		slices.SortFunc(prescription.Items, func(a, b models.PrescriptionItem) int {
			return cmp.Compare(a.MedicineID.String(), b.MedicineID.String())
		})

		grandTotalHPP := decimal.Zero
		grandTotalMedicine := decimal.Zero
		var detailsToCreate []models.TransactionDetail
		now := utils.NowUTC()

		for _, item := range prescription.Items {
			quantityFloat := item.Quantity
			if math.IsNaN(quantityFloat) || math.IsInf(quantityFloat, 0) || quantityFloat <= 0 || quantityFloat >= float64(^uint(0)>>1) {
				return fmt.Errorf("%w: quantity for medicine %s must be positive and finite", sysErrors.ErrUnprocessableEntity, item.Medicine.Name)
			}
			requestedQty := int(math.Ceil(item.Quantity))
			if requestedQty <= 0 {
				return fmt.Errorf("%w: invalid quantity for medicine %s", sysErrors.ErrUnprocessableEntity, item.Medicine.Name)
			}

			var masterMed models.Medicine
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND deleted_at IS NULL", item.MedicineID).
				First(&masterMed).Error; err != nil {
				return err
			}

			var batches []models.MedicineBatch
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("medicine_id = ? AND location = ? AND stock > 0 AND expired_date > ? AND deleted_at IS NULL", item.MedicineID, DepotInpatientMain, utils.NowUTC()).
				Order("expired_date ASC, id ASC").
				Find(&batches).Error; err != nil {
				return err
			}

			remainingQty := requestedQty
			accumulatedCOGS := decimal.Zero

			for _, batch := range batches {
				if remainingQty <= 0 {
					break
				}
				deduct := remainingQty
				if batch.Stock < deduct {
					deduct = batch.Stock
				}

				batchUpdate := models.MedicineBatch{
					Stock:     batch.Stock - deduct,
					AuditBase: models.AuditBase{UpdatedBy: operatorID},
				}
				if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
					Set("userID", operatorID).
					Set("system_operation", true).
					Model(&models.MedicineBatch{}).
					Where("id = ?", batch.ID).
					Select("Stock", "UpdatedBy").
					Updates(&batchUpdate).Error; err != nil {
					return err
				}

				deductDec := decimal.NewFromInt(int64(deduct))
				accumulatedCOGS = accumulatedCOGS.Add(deductDec.Mul(batch.BasePrice))

				refDoc := fmt.Sprintf("UDD-%s", prescription.ID.String()[:8])
				ledger := models.PharmacyLedger{
					ID:           uuid.Must(uuid.NewV7()),
					MedicineID:   item.MedicineID,
					BatchID:      batch.ID,
					Location:     batch.Location,
					MutationType: "OUT",
					Quantity:     deduct,
					Balance:      batch.Stock - deduct,
					ReferenceDoc: refDoc,
					Notes:        "Inpatient Unit-Dose Dispensing (UDD)",
					OperatorID:   &operatorID,
					OperatorName: operatorName,
					CreatedAt:    now,
				}
				if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
					Set("userID", operatorID).
					Set("system_operation", true).
					Omit(clause.Associations).
					Create(&ledger).Error; err != nil {
					return err
				}
				remainingQty -= deduct
			}

			if remainingQty > 0 {
				return fmt.Errorf("%w: insufficient stock in %s for %s (shortage: %d units)", sysErrors.ErrConflict, DepotInpatientMain, item.Medicine.Name, remainingQty)
			}

			medUpdate := models.Medicine{
				Stock:     masterMed.Stock - requestedQty,
				AuditBase: models.AuditBase{UpdatedBy: operatorID},
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Model(&models.Medicine{}).
				Where("id = ?", masterMed.ID).
				Select("Stock", "UpdatedBy").
				Updates(&medUpdate).Error; err != nil {
				return err
			}

			requestedQtyDec := decimal.NewFromInt(int64(requestedQty))
			subTotal := item.PriceAtMoment.Mul(requestedQtyDec).Round(2)
			grandTotalMedicine = grandTotalMedicine.Add(subTotal)
			grandTotalHPP = grandTotalHPP.Add(accumulatedCOGS)

			detailsToCreate = append(detailsToCreate, models.TransactionDetail{
				ID:          uuid.Must(uuid.NewV7()),
				ItemName:    item.Medicine.Name,
				Quantity:    requestedQtyDec,
				Satuan:      item.Medicine.Unit,
				HargaSatuan: item.PriceAtMoment,
				SubTotal:    subTotal,
				HPP:         accumulatedCOGS,
				AuditBase: models.AuditBase{
					CreatedBy: operatorID,
					UpdatedBy: operatorID,
				},
				CreatedAt: now,
				UpdatedAt: now,
			})
		}

		var activeTx models.Transaction
		errTx := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("medical_record_id = ? AND status IN ('DRAFT', 'pending') AND deleted_at IS NULL", medRec.ID).
			First(&activeTx).Error

		if errTx != nil {
			if !errors.Is(errTx, gorm.ErrRecordNotFound) {
				return fmt.Errorf("failed to query active inpatient transaction: %w", errTx)
			}
			activeTx = models.Transaction{
				ID:              uuid.Must(uuid.NewV7()),
				MedicalRecordID: &medRec.ID,
				InvoiceNumber:   fmt.Sprintf("INV-INP-%s", uuid.Must(uuid.NewV7()).String()[:8]),
				Status:          "pending",
				TotalMedicine:   grandTotalMedicine,
				TotalHPP:        grandTotalHPP,
				GrandTotal:      grandTotalMedicine,
				AuditBase: models.AuditBase{
					CreatedBy: operatorID,
					UpdatedBy: operatorID,
				},
				CreatedAt: now,
				UpdatedAt: now,
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Omit(clause.Associations).
				Create(&activeTx).Error; err != nil {
				return err
			}
		} else {
			txUpdate := models.Transaction{
				TotalMedicine: activeTx.TotalMedicine.Add(grandTotalMedicine),
				TotalHPP:      activeTx.TotalHPP.Add(grandTotalHPP),
				GrandTotal:    activeTx.GrandTotal.Add(grandTotalMedicine),
				AuditBase:     models.AuditBase{UpdatedBy: operatorID},
				UpdatedAt:     now,
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Model(&models.Transaction{}).
				Where("id = ?", activeTx.ID).
				Select("TotalMedicine", "TotalHPP", "GrandTotal", "UpdatedBy", "UpdatedAt").
				Updates(&txUpdate).Error; err != nil {
				return err
			}
		}

		for i := range detailsToCreate {
			detailsToCreate[i].TransactionID = activeTx.ID
		}
		if len(detailsToCreate) > 0 {
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Omit(clause.Associations).
				Create(&detailsToCreate).Error; err != nil {
				return err
			}
		}

		rxUpdate := models.Prescription{
			Status:    "dispatched_to_ward",
			AuditBase: models.AuditBase{UpdatedBy: operatorID},
			UpdatedAt: now,
		}
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Model(&models.Prescription{}).
			Where("id = ?", prescription.ID).
			Select("Status", "UpdatedBy", "UpdatedAt").
			Updates(&rxUpdate).Error; err != nil {
			return err
		}

		if outbox != nil {
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Omit(clause.Associations).
				Create(outbox).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *dispenseRepository) RequestPrescriptionRevision(ctx context.Context, prescriptionID uuid.UUID, operatorID uuid.UUID, category string, note string, outbox *models.OutboxEvent) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		now := utils.NowUTC()
		txCtx := context.WithValue(tx.Statement.Context, "userID", operatorID)

		var rx models.Prescription
		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted_at IS NULL", prescriptionID).
			First(&rx).Error; err != nil {
			return err
		}

		if rx.Status == "done" {
			return fmt.Errorf("%w: completed prescriptions cannot be returned for revision", sysErrors.ErrConflict)
		}

		rxUpdate := models.Prescription{
			Status:              "NEED_REVISION",
			RevisionCategory:    category,
			PharmacistNote:      note,
			PharmacistID:        &operatorID,
			RevisionRequestedAt: &now,
			AuditBase:           models.AuditBase{UpdatedBy: operatorID},
			UpdatedAt:           now,
		}

		if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", operatorID).
			Set("system_operation", true).
			Model(&models.Prescription{}).
			Where("id = ?", prescriptionID).
			Select("Status", "RevisionCategory", "PharmacistNote", "PharmacistID", "RevisionRequestedAt", "UpdatedBy", "UpdatedAt").
			Updates(&rxUpdate).Error; err != nil {
			return err
		}

		if rx.MedicalRecordID != uuid.Nil {
			medRecUpdate := models.MedicalRecord{
				Status:    "pending_doctor",
				Action:    models.ActionPemeriksaanDokter,
				AuditBase: models.AuditBase{UpdatedBy: operatorID},
				UpdatedAt: now,
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Model(&models.MedicalRecord{}).
				Where("id = ?", rx.MedicalRecordID).
				Select("Status", "Action", "UpdatedBy", "UpdatedAt").
				Updates(&medRecUpdate).Error; err != nil {
				return err
			}

			txUpdate := models.Transaction{
				Status:    "CANCELLED",
				AuditBase: models.AuditBase{UpdatedBy: operatorID},
				UpdatedAt: now,
			}
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Model(&models.Transaction{}).
				Where("medical_record_id = ? AND status NOT IN ('PAID', 'SETTLED')", rx.MedicalRecordID).
				Select("Status", "UpdatedBy", "UpdatedAt").
				Updates(&txUpdate).Error; err != nil {
				return fmt.Errorf("failed to cancel pending pharmacy transaction during revision: %w", err)
			}
		}

		if outbox != nil {
			if err := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
				Set("userID", operatorID).
				Set("system_operation", true).
				Omit(clause.Associations).
				Create(outbox).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
