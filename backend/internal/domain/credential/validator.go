package credential

import (
	"context"
	"fmt"
	"time"

	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CredentialValidator interface {
	ValidateStaffPrivilege(ctx context.Context, tx *gorm.DB, userID uuid.UUID, credType string, requiredScopeID uuid.UUID, targetDate time.Time) error
}

type credentialValidator struct{}

func NewCredentialValidator() CredentialValidator {
	return &credentialValidator{}
}

func (v *credentialValidator) ValidateStaffPrivilege(ctx context.Context, tx *gorm.DB, userID uuid.UUID, credType string, requiredScopeID uuid.UUID, targetDate time.Time) error {
	var cred models.StaffClinicalCredential
	targetDateStr := targetDate.Format("2006-01-02")

	query := tx.WithContext(ctx).
		Where("user_id = ? AND credential_type = ? AND is_verified = true", userID, credType).
		Where("valid_from <= ? AND valid_until >= ?", targetDateStr, targetDateStr)

	if requiredScopeID != uuid.Nil {
		eligibleScopeIDsQuery := tx.Model(&models.ScopeHierarchy{}).
			Select("eligible_scope_id").
			Where("parent_scope_id = ?", requiredScopeID)

		query = query.Where("clinical_scope_id = ? OR clinical_scope_id IN (?)", requiredScopeID, eligibleScopeIDsQuery)
	}

	err := query.First(&cred).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			if requiredScopeID != uuid.Nil {
				return fmt.Errorf("%w: LEGAL_CLINICAL_VIOLATION: staff lacks verified clinical privileges (%s) for the requested specialty scope on the target date",
					sysErrors.ErrUnprocessableEntity,
					credType,
				)
			}
			return fmt.Errorf("%w: LEGAL_CLINICAL_VIOLATION: staff lacks an active, verified credential (%s) on the target date",
				sysErrors.ErrUnprocessableEntity,
				credType,
			)
		}
		return err
	}

	return nil
}
