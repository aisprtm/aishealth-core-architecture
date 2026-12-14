package errors

import "errors"

// Domain sentinel errors shared across handler, service, and repository layers.
var (
	ErrNotFound            = errors.New("resource not found")
	ErrConflict            = errors.New("resource conflict or duplicate entry")
	ErrBadRequest          = errors.New("invalid or incomplete request payload")
	ErrUnprocessableEntity = errors.New("clinical or regulatory rule violation")
	ErrInternal            = errors.New("internal server error")
	ErrUnauthorized        = errors.New("unauthorized access")
)

// Active defense sentinel errors used to trigger progressive tarpitting or shadowban honeypots.
var (
	ErrFinancialFraud         = errors.New("financial anomaly or billing manipulation detected")
	ErrPatientSafetyViolation = errors.New("patient safety guardrail violation")
	ErrIDORAttempt            = errors.New("cross-tenant or unauthorized object reference attempt")
	ErrBFLAAttempt            = errors.New("broken function-level authorization attempt")
	ErrMasterDataInvalid      = errors.New("master data validation failed")
)
