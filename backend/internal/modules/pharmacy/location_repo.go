package pharmacy

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type LocationRepository interface {
	CreateTx(ctx context.Context, location *models.PharmacyLocation, outbox *models.OutboxEvent, actorID uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.PharmacyLocation, error)
	FindByName(ctx context.Context, name string, branchID *uuid.UUID) (*models.PharmacyLocation, error)
	GetAll(ctx context.Context, branchID *uuid.UUID) ([]models.PharmacyLocation, error)
	UpdateTx(ctx context.Context, location *models.PharmacyLocation, selectedFields []string, outbox *models.OutboxEvent, actorID uuid.UUID) error
	UpdateTargetPoliTx(ctx context.Context, id uuid.UUID, coverageScopes datatypes.JSON, outbox *models.OutboxEvent, actorID uuid.UUID) error
	UpdateCashierTx(ctx context.Context, id uuid.UUID, allowCashier bool, outbox *models.OutboxEvent, actorID uuid.UUID) error
	SoftDeleteTx(ctx context.Context, id uuid.UUID, outbox *models.OutboxEvent, actorID uuid.UUID) error
}

type locationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) LocationRepository {
	return &locationRepository{db: db}
}

func (r *locationRepository) withTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	if _, isTx := r.db.Statement.ConnPool.(gorm.TxCommitter); isTx {
		return fn(r.db.WithContext(ctx))
	}
	return r.db.WithContext(ctx).Transaction(fn)
}

func (r *locationRepository) CreateTx(ctx context.Context, location *models.PharmacyLocation, outbox *models.OutboxEvent, actorID uuid.UUID) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		txCtx := context.WithValue(tx.Statement.Context, "userID", actorID)
		sess := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", actorID).
			Set("system_operation", true)

		location.CreatedBy = actorID
		location.UpdatedBy = actorID

		if err := sess.Omit(clause.Associations).Create(location).Error; err != nil {
			return err
		}

		if outbox != nil {
			if err := sess.Omit(clause.Associations).Create(outbox).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *locationRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.PharmacyLocation, error) {
	var loc models.PharmacyLocation
	err := r.db.WithContext(ctx).
		Preload("Branch").
		Preload("PicPharmacist").
		First(&loc, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &loc, nil
}

func (r *locationRepository) FindByName(ctx context.Context, name string, branchID *uuid.UUID) (*models.PharmacyLocation, error) {
	var loc models.PharmacyLocation
	query := r.db.WithContext(ctx).
		Preload("Branch").
		Preload("PicPharmacist").
		Where("LOWER(name) = LOWER(?)", name)
	if branchID != nil && *branchID != uuid.Nil {
		query = query.Where("branch_id = ?", *branchID)
	}
	err := query.First(&loc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &loc, nil
}

func (r *locationRepository) GetAll(ctx context.Context, branchID *uuid.UUID) ([]models.PharmacyLocation, error) {
	locations := make([]models.PharmacyLocation, 0)
	query := r.db.WithContext(ctx).
		Preload("Branch").
		Preload("PicPharmacist").
		Where("is_active = ?", true)

	if branchID != nil && *branchID != uuid.Nil {
		query = query.Where("branch_id = ?", *branchID)
	}

	err := query.Order("name ASC").Find(&locations).Error
	return locations, err
}

func (r *locationRepository) UpdateTx(ctx context.Context, location *models.PharmacyLocation, selectedFields []string, outbox *models.OutboxEvent, actorID uuid.UUID) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		txCtx := context.WithValue(tx.Statement.Context, "userID", actorID)
		sess := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", actorID).
			Set("system_operation", true)

		location.UpdatedBy = actorID
		fields := append(selectedFields, "UpdatedBy")

		res := sess.Model(&models.PharmacyLocation{}).
			Where("id = ?", location.ID).
			Select(fields).
			Updates(location)

		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return sysErrors.ErrNotFound
		}

		if outbox != nil {
			if err := sess.Omit(clause.Associations).Create(outbox).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *locationRepository) UpdateTargetPoliTx(ctx context.Context, id uuid.UUID, coverageScopes datatypes.JSON, outbox *models.OutboxEvent, actorID uuid.UUID) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		txCtx := context.WithValue(tx.Statement.Context, "userID", actorID)
		sess := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", actorID).
			Set("system_operation", true)

		updateTarget := models.PharmacyLocation{
			CoverageScopes: coverageScopes,
			AuditBase:      models.AuditBase{UpdatedBy: actorID},
		}

		res := sess.Model(&models.PharmacyLocation{}).
			Where("id = ?", id).
			Select("CoverageScopes", "UpdatedBy").
			Updates(&updateTarget)

		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return sysErrors.ErrNotFound
		}

		if outbox != nil {
			if err := sess.Omit(clause.Associations).Create(outbox).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *locationRepository) UpdateCashierTx(ctx context.Context, id uuid.UUID, allowCashier bool, outbox *models.OutboxEvent, actorID uuid.UUID) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		txCtx := context.WithValue(tx.Statement.Context, "userID", actorID)
		sess := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", actorID).
			Set("system_operation", true)

		updateTarget := models.PharmacyLocation{
			AllowCashier: allowCashier,
			AuditBase:    models.AuditBase{UpdatedBy: actorID},
		}

		res := sess.Model(&models.PharmacyLocation{}).
			Where("id = ?", id).
			Select("AllowCashier", "UpdatedBy").
			Updates(&updateTarget)

		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return sysErrors.ErrNotFound
		}

		if outbox != nil {
			if err := sess.Omit(clause.Associations).Create(outbox).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *locationRepository) SoftDeleteTx(ctx context.Context, id uuid.UUID, outbox *models.OutboxEvent, actorID uuid.UUID) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		txCtx := context.WithValue(tx.Statement.Context, "userID", actorID)
		sess := tx.Session(&gorm.Session{NewDB: true, Context: txCtx}).
			Set("userID", actorID).
			Set("system_operation", true)

		now := utils.NowUTC()
		updateTarget := models.PharmacyLocation{
			IsActive:  false,
			AuditBase: models.AuditBase{UpdatedBy: actorID},
			DeletedAt: gorm.DeletedAt{Time: now, Valid: true},
		}

		res := sess.Model(&models.PharmacyLocation{}).
			Where("id = ?", id).
			Select("IsActive", "UpdatedBy", "DeletedAt").
			Updates(&updateTarget)

		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return sysErrors.ErrNotFound
		}

		if outbox != nil {
			if err := sess.Omit(clause.Associations).Create(outbox).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
