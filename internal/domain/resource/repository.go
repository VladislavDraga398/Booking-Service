package resource

import "context"

// Repository интерфейс репозитория ресурсов
type Repository interface {
	Create(ctx context.Context, resource *Resource) error
	List(ctx context.Context) ([]*Resource, error)
	GetById(ctx context.Context, id string) (*Resource, error)
}
