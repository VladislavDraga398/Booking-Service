package resource

import "time"

type Resource struct {
	ID        string
	OwnerID   string
	Name      string
	Location  string
	CreatedAt time.Time
}
