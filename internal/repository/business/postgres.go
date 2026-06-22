package business

import (
	"context"

	"github.com/captainhbb/proximity-service/internal/domain"
	"gorm.io/gorm"
)

type businessPostgresRepository struct {
	db *gorm.DB
}

func NewBusinessPostgresRepository(db *gorm.DB) Repository {
	return &businessPostgresRepository{db: db}
}

func (r *businessPostgresRepository) Create(ctx context.Context, business domain.Business) (domain.Business, error) {
	entity := Business{}
	entity.FromDomain(business)
	if err := r.db.WithContext(ctx).Create(&entity).Error; err != nil {
		return domain.Business{}, err
	}
	if err := r.setLocation(ctx, entity.ID, entity.Longitude, entity.Latitude); err != nil {
		return domain.Business{}, err
	}
	return entity.ToDomain(), nil
}

func (r *businessPostgresRepository) GetAll(ctx context.Context, limit, offset int) ([]domain.Business, int64, error) {
	var entities []Business
	var total int64

	if err := r.db.WithContext(ctx).Model(&Business{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Find(&entities).Error; err != nil {
		return nil, 0, err
	}

	result := make([]domain.Business, len(entities))
	for i, e := range entities {
		result[i] = e.ToDomain()
	}
	return result, total, nil
}

func (r *businessPostgresRepository) GetByID(ctx context.Context, id uint) (domain.Business, error) {
	var entity Business
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		return domain.Business{}, err
	}
	return entity.ToDomain(), nil
}

func (r *businessPostgresRepository) Update(ctx context.Context, business domain.Business) (domain.Business, error) {
	var entity Business
	if err := r.db.WithContext(ctx).First(&entity, business.ID).Error; err != nil {
		return domain.Business{}, err
	}
	entity.FromDomain(business)
	if err := r.db.WithContext(ctx).Save(&entity).Error; err != nil {
		return domain.Business{}, err
	}
	if err := r.setLocation(ctx, entity.ID, entity.Longitude, entity.Latitude); err != nil {
		return domain.Business{}, err
	}
	return entity.ToDomain(), nil
}

func (r *businessPostgresRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&Business{}, id).Error
}

func (r *businessPostgresRepository) FindNearby(ctx context.Context, lat, lng, radiusMeters float64, limit, offset int) ([]domain.BusinessWithDistance, int64, error) {
	var total int64
	countSQL := "SELECT COUNT(*) FROM businesses WHERE ST_DWithin(location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?) and DELETED_AT IS NULL"
	if err := r.db.WithContext(ctx).Raw(countSQL, lng, lat, radiusMeters).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []nearbyRow
	querySQL := `SELECT id, ST_Distance(location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) as distance
		FROM businesses
		WHERE ST_DWithin(location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?) and DELETED_AT IS NULL
		ORDER BY distance
		LIMIT ? OFFSET ?`
	if err := r.db.WithContext(ctx).Raw(querySQL, lng, lat, lng, lat, radiusMeters, limit, offset).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}

	result := make([]domain.BusinessWithDistance, len(rows))
	for i, row := range rows {
		result[i] = domain.BusinessWithDistance{
			ID:             row.ID,
			DistanceMeters: row.Distance,
		}
	}

	return result, total, nil
}

func (r *businessPostgresRepository) setLocation(ctx context.Context, id uint, lng, lat float64) error {
	return r.db.WithContext(ctx).Exec(
		"UPDATE businesses SET location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography WHERE id = ?",
		lng, lat, id,
	).Error
}