package business

import (
	"context"

	"github.com/captainhbb/proximity-service/internal/domain"
	"gorm.io/gorm"
)



type businessPostgresRepsitory struct {
	db *gorm.DB
}

func NewBusinessPostgresRepository(db *gorm.DB) Repository {
	return &businessPostgresRepsitory{db: db}
}


func (r *businessPostgresRepsitory) Create(ctx context.Context, business domain.Business) (domain.Business, error) {
	return domain.Business{}, nil
}

func (r *businessPostgresRepsitory) GetAll(ctx context.Context, limit, offset int) ([]domain.Business, int64, error) {
	return []domain.Business{}, 0, nil
}

func (r *businessPostgresRepsitory) GetByID(ctx context.Context, id uint) (domain.Business, error) {
	return domain.Business{}, nil
}

func (r *businessPostgresRepsitory) Update(ctx context.Context, business domain.Business) (domain.Business, error) {
	return domain.Business{}, nil
}

func (r *businessPostgresRepsitory) Delete(ctx context.Context, id uint) error {
	// Implementation for deleting a business
	return nil
}

func (r *businessPostgresRepsitory) List(ctx context.Context) ([]domain.Business, error) {
	// Implementation for listing businesses
	return []domain.Business{}, nil
}