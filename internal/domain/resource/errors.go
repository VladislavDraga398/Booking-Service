package resource

import "errors"

var (
	ErrNotFound         = errors.New("resource not found")
	ErrResourceNotFound = ErrNotFound
)
