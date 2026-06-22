package http

import (
	"github.com/captainhbb/proximity-service/internal/domain"
	"github.com/gin-gonic/gin"
)



func NewRouter(cfg *domain.Config) *gin.Engine {
	r := gin.Default()
	
	if cfg.CORS.AllowAllOrigins {
		r.Use(func(c *gin.Context) {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(204)
				return
			}
			c.Next()
		})
	} else if len(cfg.CORS.AllowOrigins) > 0 {
		allowed := make(map[string]bool, len(cfg.CORS.AllowOrigins))
		for _, o := range cfg.CORS.AllowOrigins {
			allowed[o] = true
		}
		r.Use(func(c *gin.Context) {
			origin := c.Request.Header.Get("Origin")
			if allowed[origin] {
				c.Header("Access-Control-Allow-Origin", origin)
			}
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
			c.Header("Access-Control-Allow-Credentials", "true")
			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(204)
				return
			}
			c.Next()
		})
	}


	return r
}