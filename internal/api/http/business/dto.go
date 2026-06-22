package business

import "github.com/captainhbb/proximity-service/internal/domain"

type CreateBusinessRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Latitude    float64 `json:"latitude" binding:"required"`
	Longitude   float64 `json:"longitude" binding:"required"`
	Address     string  `json:"address"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email" binding:"required"`
}

type UpdateBusinessRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
	Address     string   `json:"address"`
	Phone       string   `json:"phone"`
	Email       string   `json:"email"`
}

type BusinessResponse struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Address     string  `json:"address"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email"`
}

type PaginatedResponse struct {
	Data   any   `json:"data"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

type NearbyRequest struct {
	Lat    float64 `form:"lat" binding:"required"`
	Lng    float64 `form:"lng" binding:"required"`
	Radius float64 `form:"radius" binding:"required"`
	Limit  int     `form:"limit" default:"10"`
	Offset int     `form:"offset" default:"0"`
}

type NearbyBusinessResponse struct {
	ID             uint    `json:"id"`
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Address        string  `json:"address"`
	Phone          string  `json:"phone"`
	Email          string  `json:"email"`
	DistanceMeters float64 `json:"distance_meters"`
}

func toBusinessResponse(b domain.Business) BusinessResponse {
	return BusinessResponse{
		ID:          b.ID,
		Name:        b.Name,
		Description: b.Description,
		Latitude:    b.Latitude,
		Longitude:   b.Longitude,
		Address:     b.Address,
		Phone:       b.Phone,
		Email:       b.Email,
	}
}

func toNearbyBusinessResponse(b domain.BusinessWithDistance) NearbyBusinessResponse {
	return NearbyBusinessResponse{
		ID:             b.ID,
		DistanceMeters: b.DistanceMeters,
	}
}
