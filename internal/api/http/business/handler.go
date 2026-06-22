package business

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/captainhbb/proximity-service/internal/domain"
	businessusecase "github.com/captainhbb/proximity-service/internal/usecase/business"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	crudUseCase   businessusecase.CRUDUseCase
	nearbyUseCase businessusecase.NearbyUseCase
}

func NewBusinessHandler(crudUseCase businessusecase.CRUDUseCase, nearbyUseCase businessusecase.NearbyUseCase) *Handler {
	return &Handler{
		crudUseCase:   crudUseCase,
		nearbyUseCase: nearbyUseCase,
	}
}

func (h *Handler) RegisterRoutes(r gin.IRouter) {
	businessGroup := r.Group("/businesses")
	businessGroup.POST("/", h.CreateBusiness)
	businessGroup.GET("/", h.GetAllBusinesses)
	businessGroup.GET("/nearby", h.NearbyBusinesses)
	businessGroup.GET("/:id", h.GetBusinessByID)
	businessGroup.PUT("/:id", h.UpdateBusiness)
	businessGroup.DELETE("/:id", h.DeleteBusiness)
}

// NearbyBusinesses finds businesses within a radius of a point
// @Summary Find nearby businesses
// @Description Search for businesses within a given radius (meters) of a latitude/longitude point. Results ordered by distance.
// @Tags businesses
// @Accept json
// @Produce json
// @Param lat query number true "Latitude"
// @Param lng query number true "Longitude"
// @Param radius query number true "Search radius in meters"
// @Param limit query int false "Page size" default(10)
// @Param offset query int false "Page offset" default(0)
// @Success 200 {object} PaginatedResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /businesses/nearby [get]
func (h *Handler) NearbyBusinesses(c *gin.Context) {
	var req NearbyRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	businesses, total, err := h.nearbyUseCase.FindNearby(c.Request.Context(), req.Lat, req.Lng, req.Radius, req.Limit, req.Offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	data := make([]NearbyBusinessResponse, len(businesses))
	for i, b := range businesses {
		data[i] = toNearbyBusinessResponse(b)
	}

	c.JSON(http.StatusOK, PaginatedResponse{
		Data:   data,
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
}

// CreateBusiness creates a new business
// @Summary Create a business
// @Description Create a new business entry with name, coordinates, and contact info
// @Tags businesses
// @Accept json
// @Produce json
// @Param business body CreateBusinessRequest true "Business data"
// @Success 201 {object} BusinessResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /businesses [post]
func (h *Handler) CreateBusiness(c *gin.Context) {
	var req CreateBusinessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	business := domain.Business{
		Name:        req.Name,
		Description: req.Description,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Address:     req.Address,
		Phone:       req.Phone,
		Email:       req.Email,
	}

	created, err := h.crudUseCase.Create(c.Request.Context(), business)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, toBusinessResponse(created))
}

// GetAllBusinesses returns a paginated list of businesses
// @Summary List businesses
// @Description Get all businesses with pagination (limit and offset query params)
// @Tags businesses
// @Accept json
// @Produce json
// @Param limit query int false "Page size" default(10)
// @Param offset query int false "Page offset" default(0)
// @Success 200 {object} PaginatedResponse
// @Failure 500 {object} map[string]string
// @Router /businesses [get]
func (h *Handler) GetAllBusinesses(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	businesses, total, err := h.crudUseCase.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	data := make([]BusinessResponse, len(businesses))
	for i, b := range businesses {
		data[i] = toBusinessResponse(b)
	}

	c.JSON(http.StatusOK, PaginatedResponse{
		Data:   data,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	})
}

// GetBusinessByID returns a single business by its ID
// @Summary Get a business by ID
// @Description Get a single business entry by its unique ID
// @Tags businesses
// @Accept json
// @Produce json
// @Param id path int true "Business ID"
// @Success 200 {object} BusinessResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /businesses/{id} [get]
func (h *Handler) GetBusinessByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	business, err := h.crudUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "business not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toBusinessResponse(business))
}

// UpdateBusiness partially updates a business by ID
// @Summary Update a business
// @Description Update one or more fields of an existing business. Only provided fields are changed.
// @Tags businesses
// @Accept json
// @Produce json
// @Param id path int true "Business ID"
// @Param business body UpdateBusinessRequest true "Fields to update"
// @Success 200 {object} BusinessResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /businesses/{id} [put]
func (h *Handler) UpdateBusiness(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req UpdateBusinessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing, err := h.crudUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "business not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.Latitude != nil {
		existing.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		existing.Longitude = *req.Longitude
	}
	if req.Address != "" {
		existing.Address = req.Address
	}
	if req.Phone != "" {
		existing.Phone = req.Phone
	}
	if req.Email != "" {
		existing.Email = req.Email
	}

	updated, err := h.crudUseCase.Update(c.Request.Context(), existing)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toBusinessResponse(updated))
}

// DeleteBusiness deletes a business by ID
// @Summary Delete a business
// @Description Delete a business entry by its ID
// @Tags businesses
// @Accept json
// @Produce json
// @Param id path int true "Business ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /businesses/{id} [delete]
func (h *Handler) DeleteBusiness(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	err = h.crudUseCase.Delete(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
