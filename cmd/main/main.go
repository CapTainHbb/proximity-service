// @title						proximity-service
// @version						1.0
// @description					Proximity service API for managing businesses with geospatial search capabilities.
// @termsOfService				http://swagger.io/terms/
// @contact.name				API Support
// @contact.url					http://www.swagger.io/support
// @contact.email				support@swagger.io
// @license.name				Apache 2.0
// @license.url					http://www.apache.org/licenses/LICENSE-2.0.html
// @host						localhost:8088
// @BasePath					/
package main

import (
	"flag"
	"fmt"
	"log"

	httpapi "github.com/captainhbb/proximity-service/internal/api/http"
	businesshandler "github.com/captainhbb/proximity-service/internal/api/http/business"
	configloader "github.com/captainhbb/proximity-service/internal/config"
	businessrepo "github.com/captainhbb/proximity-service/internal/repository/business"
	businessusecase "github.com/captainhbb/proximity-service/internal/usecase/business"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"


	_ "github.com/captainhbb/proximity-service/docs"
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to config file")
	flag.Parse()

	config, err := configloader.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.DB.Host, config.DB.Port, config.DB.User, config.DB.Password, config.DB.DBName, config.DB.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	router := httpapi.NewRouter(&config)


	businessRepo := businessrepo.NewBusinessPostgresRepository(db)
	businessCRUDUsecase := businessusecase.NewCRUDUseCase(businessRepo)
	businessNearbyUsecase := businessusecase.NewNearbyUseCase(businessRepo)
	handler := businesshandler.NewBusinessHandler(businessCRUDUsecase, businessNearbyUsecase)
	handler.RegisterRoutes(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	log.Printf("Starting server on port %s", config.ServerPort)
	if err := router.Run(":" + config.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
