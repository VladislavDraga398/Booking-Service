package booking

import (
	"context"
	"time"
)

type ListFilter struct {
	ResourceID string
	Status     string
	From       *time.Time
	To         *time.Time
}

type (
	Repository interface {
		Create(ctx context.Context, booking *Booking) error
		ListByResourceOwner(ctx context.Context, resourceID, ownerID string) ([]*Booking, error)
		Cancel(ctx context.Context, id, ownerID string) error
		GetByIDOwner(ctx context.Context, id, ownerID string) (*Booking, error)
		ListByOwner(ctx context.Context, ownerID string, filter ListFilter) ([]*Booking, error)
		SuggestNextSlots(ctx context.Context, resourceID string, startAt, endAt time.Time, limit int) ([]*Slot, error)
	}
)
