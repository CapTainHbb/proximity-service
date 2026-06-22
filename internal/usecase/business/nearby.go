package business

import (
	"context"

	"github.com/captainhbb/proximity-service/internal/domain"
	businessrepo "github.com/captainhbb/proximity-service/internal/repository/business"
)

//go:generate mockery -source=nearby.go -destination=mock_nearby_usecase.go -package=business
type NearbyUseCase interface {
	FindNearby(ctx context.Context, lat, lng, radiusMeters float64, limit, offset int) ([]domain.BusinessWithDistance, int64, error)
}

type nearbyUseCase struct {
	repo businessrepo.Repository
}

func NewNearbyUseCase(repo businessrepo.Repository) NearbyUseCase {
	return &nearbyUseCase{repo: repo}
}

func (uc *nearbyUseCase) FindNearby(ctx context.Context, lat, lng, radiusMeters float64, limit, offset int) ([]domain.BusinessWithDistance, int64, error) {
	return uc.repo.FindNearby(ctx, lat, lng, radiusMeters, limit, offset)
}
