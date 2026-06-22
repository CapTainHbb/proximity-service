package business

import (
	"context"

	"github.com/captainhbb/proximity-service/internal/domain"
)

//go:generate mockery -source=interface.go -destination=mock_repository.go -package=business
type Repository interface {
	Create(ctx context.Context, business domain.Business) (domain.Business, error)
	GetAll(ctx context.Context, limit, offset int) ([]domain.Business, int64, error)
	GetByID(ctx context.Context, id uint) (domain.Business, error)
	Update(ctx context.Context, business domain.Business) (domain.Business, error)
	Delete(ctx context.Context, id uint) error
	FindNearby(ctx context.Context, lat, lng, radiusMeters float64, limit, offset int) ([]domain.BusinessWithDistance, int64, error)
}