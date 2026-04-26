package journal

import "errors"

// Domain errors for the journal service
var (
	// Validation errors
	ErrMissingTitle           = errors.New("missing required field: title")
	ErrMissingContent         = errors.New("missing required field: content")
	ErrMissingSessionID       = errors.New("missing required field: session_id")
	ErrInvalidSessionType     = errors.New("invalid session type")
	ErrInvalidEntryType       = errors.New("invalid entry type")
	ErrInvalidAssumptionStatus = errors.New("invalid assumption status")
	ErrInvalidChallengeType   = errors.New("invalid challenge type")

	// Not found errors
	ErrSessionNotFound = errors.New("session not found")
	ErrEntryNotFound   = errors.New("entry not found")
	ErrUserNotFound    = errors.New("user not found")

	// State errors
	ErrSessionClosed    = errors.New("session is closed")
	ErrSessionArchived  = errors.New("session is archived")
	ErrBaselineRequired = errors.New("baseline entry required before other entries")

	// Authorization errors
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")

	// Conflict errors
	ErrDuplicateEntry = errors.New("duplicate entry")
)

// IsNotFound returns true if the error indicates a resource was not found
func IsNotFound(err error) bool {
	return errors.Is(err, ErrSessionNotFound) ||
		errors.Is(err, ErrEntryNotFound) ||
		errors.Is(err, ErrUserNotFound)
}

// IsValidation returns true if the error is a validation error
func IsValidation(err error) bool {
	return errors.Is(err, ErrMissingTitle) ||
		errors.Is(err, ErrMissingContent) ||
		errors.Is(err, ErrMissingSessionID) ||
		errors.Is(err, ErrInvalidSessionType) ||
		errors.Is(err, ErrInvalidEntryType) ||
		errors.Is(err, ErrInvalidAssumptionStatus) ||
		errors.Is(err, ErrInvalidChallengeType)
}

// IsState returns true if the error is a state error
func IsState(err error) bool {
	return errors.Is(err, ErrSessionClosed) ||
		errors.Is(err, ErrSessionArchived) ||
		errors.Is(err, ErrBaselineRequired)
}
