package business

import (
	"github.com/captainhbb/proximity-service/internal/domain"
	"gorm.io/gorm"
)

type Business struct {
	gorm.Model
	Name        string
	Description string
	Latitude    float64
	Longitude   float64
	Address     string
	Phone       string
	Email       string
}

func (e *Business) ToDomain() domain.Business {
	return domain.Business{
		ID:          e.ID,
		Name:        e.Name,
		Description: e.Description,
		Latitude:    e.Latitude,
		Longitude:   e.Longitude,
		Address:     e.Address,
		Phone:       e.Phone,
		Email:       e.Email,
	}
}

func (e *Business) FromDomain(b domain.Business) {
	e.ID = b.ID
	e.Name = b.Name
	e.Description = b.Description
	e.Latitude = b.Latitude
	e.Longitude = b.Longitude
	e.Address = b.Address
	e.Phone = b.Phone
	e.Email = b.Email
}

type nearbyRow struct {
	ID        uint
	Distance  float64
}