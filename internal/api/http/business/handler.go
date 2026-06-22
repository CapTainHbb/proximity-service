package business

import (
	businessusecase "github.com/captainhbb/proximity-service/internal/usecase/business"
	"github.com/gin-gonic/gin"
)

type businessHandler struct {
	crudUseCase businessusecase.CRUDUseCase
}

func NewBusinessHandler(crudUseCase businessusecase.CRUDUseCase) *businessHandler {
	return &businessHandler{crudUseCase: crudUseCase}
}


func (h *businessHandler) RegisterRoutes(r gin.IRouter) {
	businessGroup := r.Group("/businesses")
	businessGroup.POST("/", h.CreateBusiness)
	businessGroup.GET("/", h.GetAllBusinesses)
	businessGroup.GET("/:id", h.GetBusinessByID)
	businessGroup.PUT("/:id", h.UpdateBusiness)
	businessGroup.DELETE("/:id", h.DeleteBusiness)
}


func (h *businessHandler) CreateBusiness(c *gin.Context) {
	// Implementation for creating a business
}

func (h *businessHandler) GetAllBusinesses(c *gin.Context) {
	// Implementation for getting all businesses
}

func (h *businessHandler) GetBusinessByID(c *gin.Context) {
	// Implementation for getting a business by ID
}

func (h *businessHandler) UpdateBusiness(c *gin.Context) {
	// Implementation for updating a business
}

func (h *businessHandler) DeleteBusiness(c *gin.Context) {
	// Implementation for deleting a business
}
