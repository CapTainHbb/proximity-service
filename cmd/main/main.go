// @title						proximity-service
// @version						1.0
// @description					API for proximity service.
// @termsOfService				http://swagger.io/terms/
// @contact.name				API Support
// @contact.url					http://www.swagger.io/support
// @contact.email				support@swagger.io
// @license.name				Apache 2.0
// @license.url					http://www.apache.org/licenses/LICENSE-2.0.html
// @host						localhost:8080
// @BasePath					/
// @securityDefinitions.apikey	Bearer
// @in							header
// @name						Authorization
// @description					Enter your bearer token in the format: Bearer {token}
package main

import (
	"flag"

	configloader "github.com/captainhbb/proximity-service/internal/config"
	httpapi "github.com/captainhbb/proximity-service/internal/api/http"
)



func main() {
	configPath := flag.String("config", "config.yaml", "Path to config file")
	flag.Parse()

	config, err := configloader.LoadConfig(*configPath)
	if err != nil {
		panic(err)
	}

	router := httpapi.NewRouter(&config)
	
	
	err = router.Run(":" + config.ServerPort)
	if err != nil {
		panic(err)
	}
}