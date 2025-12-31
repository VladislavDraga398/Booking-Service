package booking

import "errors"

var (
	ErrNotFound         = errors.New("booking not found")
	ErrConflict         = errors.New("booking time conflict")
	ErrResourceNotFound = errors.New("resource not found")
	ErrOwnerNotFound    = errors.New("owner not found")
)
