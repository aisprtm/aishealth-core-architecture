package pharmacy

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type DrugClassRepository interface {
	GetAll(ctx context.Context) ([]models.MasterDrugClass, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.MasterDrugClass, error)
	FindByCode(ctx context.Context, code string) (*models.MasterDrugClass, error)
	Create(ctx context.Context, dc *models.MasterDrugClass) error
	Update(ctx context.Context, dc *models.MasterDrugClass) error
	Delete(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error
	GetAllowedRetailClassNames(ctx context.Context) ([]string, error)
}

type drugClassRepository struct {
	db *gorm.DB
}

func NewDrugClassRepository(db *gorm.DB) DrugClassRepository {
	return &drugClassRepository{db: db}
}

func (r *drugClassRepository) GetAll(ctx context.Context) ([]models.MasterDrugClass, error) {
	var list []models.MasterDrugClass
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("is_system_default DESC, name ASC").
		Find(&list).Error
	return list, err
}

func (r *drugClassRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.MasterDrugClass, error) {
	var dc models.MasterDrugClass
	err := r.db.WithContext(ctx).First(&dc, "id = ? AND deleted_at IS NULL", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &dc, nil
}

func (r *drugClassRepository) FindByCode(ctx context.Context, code string) (*models.MasterDrugClass, error) {
	var dc models.MasterDrugClass
	err := r.db.WithContext(ctx).First(&dc, "LOWER(code) = LOWER(?) AND deleted_at IS NULL", strings.TrimSpace(code)).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &dc, nil
}

func (r *drugClassRepository) Create(ctx context.Context, dc *models.MasterDrugClass) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(dc).Error
}

func (r *drugClassRepository) Update(ctx context.Context, dc *models.MasterDrugClass) error {
	dc.UpdatedAt = utils.NowUTC()
	return r.db.WithContext(ctx).
		Model(dc).
		Select(
			"Name",
			"Description",
			"IsRetailAllowed",
			"RequiresPrescription",
			"IsNarcoticPsychotropic",
			"UpdatedBy",
			"UpdatedAt",
		).
		Updates(dc).Error
}

func (r *drugClassRepository) Delete(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error {
	var dc models.MasterDrugClass
	if err := r.db.WithContext(ctx).First(&dc, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return sysErrors.ErrNotFound
		}
		return err
	}

	if dc.IsSystemDefault {
		return errors.New("PROTECTED_POLICY: system default drug classes cannot be deleted")
	}

	now := utils.NowUTC()
	dc.DeletedAt = gorm.DeletedAt{Time: now, Valid: true}
	dc.UpdatedBy = actorID
	dc.UpdatedAt = now

	return r.db.WithContext(ctx).
		Model(&dc).
		Select("DeletedAt", "UpdatedBy", "UpdatedAt").
		Updates(dc).Error
}

func (r *drugClassRepository) GetAllowedRetailClassNames(ctx context.Context) ([]string, error) {
	var names []string
	err := r.db.WithContext(ctx).
		Model(&models.MasterDrugClass{}).
		Where("is_retail_allowed = true AND deleted_at IS NULL").
		Pluck("name", &names).Error
	return names, err
}
