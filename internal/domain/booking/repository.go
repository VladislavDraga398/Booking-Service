package booking

import "context"

type (
	Repository interface {
		Create(ctx context.Context, booking *Booking) error
		ListByResourceOwner(ctx context.Context, resourceID, ownerID string) ([]*Booking, error)
		Cancel(ctx context.Context, id, ownerID string) error
		GetByIDOwner(ctx context.Context, id, ownerID string) (*Booking, error)
	}
)
