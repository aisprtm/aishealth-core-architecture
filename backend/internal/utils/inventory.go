package utils

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"simrs-backend/internal/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DispensedBatch struct {
	BatchNumber string
	ExpiredDate time.Time
	Quantity    int
}

func getTxSession(ctx context.Context, tx *gorm.DB, operatorID *uuid.UUID) *gorm.DB {
	sess := tx.WithContext(ctx).Session(&gorm.Session{NewDB: true})
	if operatorID != nil && *operatorID != uuid.Nil {
		sess = sess.Set("userID", *operatorID)
	}
	return sess.Set("system_operation", true)
}

func applyAtomicStockDelta(sess *gorm.DB, model interface{}, targetID uuid.UUID, exprSQL string, qty int, operatorID *uuid.UUID) error {
	if sess == nil || targetID == uuid.Nil || qty <= 0 {
		return errors.New("invalid stock mutation: session, ID, and positive quantity are required")
	}
	payload := map[string]interface{}{
		"stock": gorm.Expr(exprSQL, qty),
	}
	if operatorID != nil && *operatorID != uuid.Nil {
		payload["updated_by"] = *operatorID
	}
	query := sess.Model(model).Where("id = ?", targetID)
	if exprSQL == "stock - ?" {
		query = query.Where("stock >= ?", qty)
	}
	result := query.Updates(payload)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("stock mutation rejected: record %s not found or insufficient stock", targetID)
	}
	return nil
}

// DeductStockFEFO performs First-Expired-First-Out deduction using pessimistic row locking (FOR UPDATE)
// and appends immutable ledger entries within the caller's ACID transaction.
func DeductStockFEFO(ctx context.Context, tx *gorm.DB, medicineID uuid.UUID, qtyNeeded int, location string, refDoc string, operatorID *uuid.UUID, operatorName string) (decimal.Decimal, []DispensedBatch, error) {
	if tx == nil {
		return decimal.Zero, nil, errors.New("database transaction is required for stock deduction")
	}
	if medicineID == uuid.Nil || qtyNeeded <= 0 {
		return decimal.Zero, nil, errors.New("stock deduction requires valid medicine ID and positive quantity")
	}
	if strings.TrimSpace(location) == "" {
		return decimal.Zero, nil, errors.New("stock location is required")
	}

	var batches []models.MedicineBatch
	var dispensedInfo []DispensedBatch

	nowUTC := NowUTC()
	cleanLoc := strings.TrimSpace(location)

	var masterMed models.Medicine
	if err := getTxSession(ctx, tx, operatorID).
		Model(&models.Medicine{}).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", medicineID).
		First(&masterMed).Error; err != nil {
		return decimal.Zero, nil, err
	}

	if err := getTxSession(ctx, tx, operatorID).
		Model(&models.MedicineBatch{}).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("medicine_id = ? AND stock > 0 AND LOWER(TRIM(location)) = LOWER(?) AND expired_date > ?", medicineID, cleanLoc, nowUTC).
		Order("expired_date ASC, id ASC").
		Find(&batches).Error; err != nil {
		return decimal.Zero, nil, err
	}

	remainingQty := qtyNeeded
	totalCOGS := decimal.Zero

	for _, batch := range batches {
		if remainingQty <= 0 {
			break
		}

		deduct := remainingQty
		if batch.Stock < deduct {
			deduct = batch.Stock
		}

		if err := applyAtomicStockDelta(getTxSession(ctx, tx, operatorID), &models.MedicineBatch{}, batch.ID, "stock - ?", deduct, operatorID); err != nil {
			return decimal.Zero, nil, err
		}

		ledger := models.PharmacyLedger{
			ID:           uuid.Must(uuid.NewV7()),
			BranchID:     &batch.BranchID,
			MedicineID:   medicineID,
			BatchID:      batch.ID,
			Location:     batch.Location,
			MutationType: "OUT",
			Quantity:     deduct,
			Balance:      batch.Stock - deduct,
			ReferenceDoc: refDoc,
			Notes:        "Automated FEFO dispense",
			OperatorID:   operatorID,
			OperatorName: operatorName,
			CreatedAt:    nowUTC,
		}
		if err := getTxSession(ctx, tx, operatorID).
			Omit(clause.Associations).
			Create(&ledger).Error; err != nil {
			return decimal.Zero, nil, err
		}

		dispensedInfo = append(dispensedInfo, DispensedBatch{
			BatchNumber: batch.BatchNumber,
			ExpiredDate: batch.ExpiredDate,
			Quantity:    deduct,
		})

		remainingQty -= deduct
		totalCOGS = totalCOGS.Add(decimal.NewFromInt(int64(deduct)).Mul(batch.BasePrice))
	}

	if remainingQty > 0 {
		return decimal.Zero, nil, errors.New("insufficient unexpired stock to fulfill prescription")
	}

	if err := applyAtomicStockDelta(getTxSession(ctx, tx, operatorID), &models.Medicine{}, medicineID, "stock - ?", qtyNeeded, operatorID); err != nil {
		return decimal.Zero, nil, err
	}

	return totalCOGS.Round(2), dispensedInfo, nil
}

// TransferStock transfers stock between depots within the same branch while enforcing
// commercial vs. hospital-only segregation policies.
func TransferStock(ctx context.Context, tx *gorm.DB, medicineID uuid.UUID, qty int, srcLocation string, destLocation string, refDoc string, operatorID *uuid.UUID, operatorName string) error {
	if tx == nil {
		return errors.New("database transaction is required for stock transfer")
	}
	if medicineID == uuid.Nil || qty <= 0 {
		return errors.New("stock transfer requires valid medicine ID and positive quantity")
	}
	if operatorID != nil && *operatorID == uuid.Nil {
		operatorID = nil
	}

	nowUTC := NowUTC()
	cleanSrc := strings.TrimSpace(srcLocation)
	cleanDest := strings.TrimSpace(destLocation)
	if cleanSrc == "" || cleanDest == "" {
		return errors.New("source and destination locations are required")
	}
	if strings.EqualFold(cleanSrc, cleanDest) {
		return errors.New("source and destination locations must differ")
	}

	var srcLoc, destLoc models.PharmacyLocation
	if err := getTxSession(ctx, tx, operatorID).
		Where("LOWER(TRIM(name)) = LOWER(?) AND is_active = true", cleanSrc).
		First(&srcLoc).Error; err != nil {
		return fmt.Errorf("source location '%s' is invalid or inactive: %w", srcLocation, err)
	}

	if err := getTxSession(ctx, tx, operatorID).
		Where("LOWER(TRIM(name)) = LOWER(?) AND is_active = true", cleanDest).
		First(&destLoc).Error; err != nil {
		return fmt.Errorf("destination location '%s' is invalid or inactive: %w", destLocation, err)
	}

	if srcLoc.BranchID != nil && destLoc.BranchID != nil && *srcLoc.BranchID != *destLoc.BranchID {
		return fmt.Errorf("TRANSFER_REJECTED: depots '%s' and '%s' belong to different facility branches; use Inter-Branch Transfer", srcLocation, destLocation)
	}

	targetBranchID := uuid.Nil
	if srcLoc.BranchID != nil {
		targetBranchID = *srcLoc.BranchID
	} else if destLoc.BranchID != nil {
		targetBranchID = *destLoc.BranchID
	}

	var masterMed models.Medicine
	if err := getTxSession(ctx, tx, operatorID).
		Model(&models.Medicine{}).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", medicineID).
		First(&masterMed).Error; err != nil {
		return err
	}

	if destLoc.IsCommercial && masterMed.IsHospitalOnly {
		return fmt.Errorf("TRANSFER_REJECTED: hospital-only medicine '%s' cannot be moved to commercial outlet '%s'", masterMed.Name, destLocation)
	}

	if !destLoc.AllowEmergencyTransfer && strings.ToUpper(srcLoc.Type) != "GUDANG" {
		return fmt.Errorf("TRANSFER_REJECTED: destination '%s' does not allow inter-depot emergency transfers", destLocation)
	}

	var batches []models.MedicineBatch
	batchQuery := getTxSession(ctx, tx, operatorID).
		Model(&models.MedicineBatch{}).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("medicine_id = ? AND stock > 0 AND expired_date > ? AND LOWER(TRIM(location)) = LOWER(?)", medicineID, nowUTC, cleanSrc)

	if targetBranchID != uuid.Nil {
		batchQuery = batchQuery.Where("branch_id = ?", targetBranchID)
	}

	if err := batchQuery.Order("expired_date ASC, id ASC").Find(&batches).Error; err != nil {
		return err
	}

	remaining := qty
	for _, batch := range batches {
		if remaining <= 0 {
			break
		}

		deduct := remaining
		if batch.Stock < deduct {
			deduct = batch.Stock
		}

		if err := applyAtomicStockDelta(getTxSession(ctx, tx, operatorID), &models.MedicineBatch{}, batch.ID, "stock - ?", deduct, operatorID); err != nil {
			return err
		}

		ledgerOut := models.PharmacyLedger{
			ID:           uuid.Must(uuid.NewV7()),
			BranchID:     srcLoc.BranchID,
			MedicineID:   medicineID,
			BatchID:      batch.ID,
			Location:     srcLoc.Name,
			MutationType: "OUT",
			Quantity:     deduct,
			Balance:      batch.Stock - deduct,
			ReferenceDoc: refDoc,
			Notes:        "Outbound transfer to " + destLoc.Name,
			OperatorID:   operatorID,
			OperatorName: operatorName,
			CreatedAt:    nowUTC,
		}
		if err := getTxSession(ctx, tx, operatorID).
			Omit(clause.Associations).
			Create(&ledgerOut).Error; err != nil {
			return err
		}

		var destBatch models.MedicineBatch
		destQuery := getTxSession(ctx, tx, operatorID).
			Model(&models.MedicineBatch{}).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("medicine_id = ? AND batch_number = ? AND LOWER(TRIM(location)) = LOWER(?)", medicineID, batch.BatchNumber, cleanDest)

		if targetBranchID != uuid.Nil {
			destQuery = destQuery.Where("branch_id = ?", targetBranchID)
		}

		err := destQuery.First(&destBatch).Error

		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			destBatch = models.MedicineBatch{
				ID:           uuid.Must(uuid.NewV7()),
				MedicineID:   medicineID,
				BranchID:     targetBranchID,
				LocationID:   &destLoc.ID,
				BatchNumber:  batch.BatchNumber,
				ExpiredDate:  batch.ExpiredDate,
				BasePrice:    batch.BasePrice,
				Stock:        deduct,
				Location:     destLoc.Name,
				LocationRack: "Compounding Room",
				CreatedAt:    nowUTC,
				UpdatedAt:    nowUTC,
			}
			if operatorID != nil && *operatorID != uuid.Nil {
				destBatch.CreatedBy = *operatorID
				destBatch.UpdatedBy = *operatorID
			}

			if err := getTxSession(ctx, tx, operatorID).
				Omit(clause.Associations).
				Create(&destBatch).Error; err != nil {
				return err
			}
		} else if err == nil {
			if err := applyAtomicStockDelta(getTxSession(ctx, tx, operatorID), &models.MedicineBatch{}, destBatch.ID, "stock + ?", deduct, operatorID); err != nil {
				return err
			}
			destBatch.Stock += deduct
		} else {
			return err
		}

		ledgerIn := models.PharmacyLedger{
			ID:           uuid.Must(uuid.NewV7()),
			BranchID:     destLoc.BranchID,
			MedicineID:   medicineID,
			BatchID:      destBatch.ID,
			Location:     destLoc.Name,
			MutationType: "IN",
			Quantity:     deduct,
			Balance:      destBatch.Stock,
			ReferenceDoc: refDoc,
			Notes:        "Inbound transfer from " + srcLoc.Name,
			OperatorID:   operatorID,
			OperatorName: operatorName,
			CreatedAt:    nowUTC,
		}
		if err := getTxSession(ctx, tx, operatorID).
			Omit(clause.Associations).
			Create(&ledgerIn).Error; err != nil {
			return err
		}

		remaining -= deduct
	}

	if remaining > 0 {
		return fmt.Errorf("insufficient stock in '%s' for transfer (shortage: %d)", srcLocation, remaining)
	}
	return nil
}
