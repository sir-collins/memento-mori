package life

import "errors"

// ErrInvalidTargetYears is returned when a target age is outside
// 1..MaxTargetYears. Callers check for it with errors.Is, which still
// matches after the error has been wrapped with fmt.Errorf("...: %w", err).
//
// The message spells out 120 instead of formatting MaxTargetYears, so the
// sentinel stays a plain errors.New value. Update both together.
var ErrInvalidTargetYears = errors.New("life: target years must be between 1 and 120")
