package booking

import "time"

type Booking struct {
	ID         string
	OwnerID    string
	ResourceID string

	StartAt time.Time
	EndAt   time.Time
	Status  string

	CreatedAt time.Time
}

type Slot struct {
	StartAt time.Time
	EndAt   time.Time
}
