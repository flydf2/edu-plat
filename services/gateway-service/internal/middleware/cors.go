package middleware

import (
	"github.com/flydf2/edu-plat/services/gateway-service/internal/config"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware(cfg *config.CORSConfig) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if cfg.Enabled {
			// 设置CORS头
			if len(cfg.AllowOrigins) > 0 {
				origin := c.Request.Header.Get("Origin")
				for _, allowedOrigin := range cfg.AllowOrigins {
					if origin == allowedOrigin || allowedOrigin == "*" {
						c.Header("Access-Control-Allow-Origin", origin)
						break
					}
				}
			}

			if len(cfg.AllowMethods) > 0 {
				methods := ""
				for i, method := range cfg.AllowMethods {
					if i > 0 {
						methods += ", "
					}
					methods += method
				}
				c.Header("Access-Control-Allow-Methods", methods)
			}

			if len(cfg.AllowHeaders) > 0 {
				headers := ""
				for i, header := range cfg.AllowHeaders {
					if i > 0 {
						headers += ", "
					}
					headers += header
				}
				c.Header("Access-Control-Allow-Headers", headers)
			}

			c.Header("Access-Control-Allow-Credentials", "true")
		}

		if c.Request.Method == "OPTIONS" {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Requested-With")
			c.Header("Access-Control-Expose-Headers", "Content-Length, Content-Type")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}
