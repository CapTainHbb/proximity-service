package business

import (
	"context"

	"github.com/captainhbb/proximity-service/internal/domain"
	businessrepo "github.com/captainhbb/proximity-service/internal/repository/business"
)

//go:generate mockery -source=crud.go -destination=mock_usecase.go -package=business
type CRUDUseCase interface {
	Create(ctx context.Context, business domain.Business) (domain.Business, error)
	GetAll(ctx context.Context, limit, offset int) ([]domain.Business, int64, error)
	GetByID(ctx context.Context, id uint) (domain.Business, error)
	Update(ctx context.Context, business domain.Business) (domain.Business, error)
	Delete(ctx context.Context, id uint) error
}

type crudUseCase struct {
	repo businessrepo.Repository
}

func NewCRUDUseCase(repo businessrepo.Repository) CRUDUseCase {
	return &crudUseCase{repo: repo}
}

func (uc *crudUseCase) Create(ctx context.Context, business domain.Business) (domain.Business, error) {
	return uc.repo.Create(ctx, business)
}

func (uc *crudUseCase) GetAll(ctx context.Context, limit, offset int) ([]domain.Business, int64, error) {
	return uc.repo.GetAll(ctx, limit, offset)
}

func (uc *crudUseCase) GetByID(ctx context.Context, id uint) (domain.Business, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *crudUseCase) Update(ctx context.Context, business domain.Business) (domain.Business, error) {
	return uc.repo.Update(ctx, business)
}

func (uc *crudUseCase) Delete(ctx context.Context, id uint) error {
	return uc.repo.Delete(ctx, id)
}