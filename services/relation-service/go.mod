module github.com/edt-platform/service-edt-plat/services/relation-service

go 1.23.0

toolchain go1.23.12

require (
	github.com/gin-gonic/gin v1.10.1
	github.com/go-redis/redis/v8 v8.11.5
	github.com/golang-jwt/jwt/v5 v5.3.0
	github.com/spf13/viper v1.20.1
	github.com/stretchr/testify v1.10.0
	go.uber.org/zap v1.27.0
	gorm.io/driver/mysql v1.6.0
	gorm.io/gorm v1.30.1
)

replace github.com/edt-platform/service-edt-plat/services/relation-service => /System/Volumes/Data/webcode/service-edt-plat/services/relation-service
replace github.com/edt-platform/service-edt-plat/services/relation-service/internal/config => /System/Volumes/Data/webcode/service-edt-plat/services/relation-service/internal/config
replace github.com/edt-platform/service-edt-plat/services/relation-service/internal/di => /System/Volumes/Data/webcode/service-edt-plat/services/relation-service/internal/di
replace github.com/edt-platform/service-edt-plat/services/relation-service/internal/handler => /System/Volumes/Data/webcode/service-edt-plat/services/relation-service/internal/handler
replace github.com/edt-platform/service-edt-plat/services/relation-service/internal/middleware => /System/Volumes/Data/webcode/service-edt-plat/services/relation-service/internal/middleware
replace github.com/edt-platform/service-edt-plat/services/relation-service/pkg/database => /System/Volumes/Data/webcode/service-edt-plat/services/relation-service/pkg/database
replace github.com/edt-platform/service-edt-plat/services/relation-service/pkg/logger => /System/Volumes/Data/webcode/service-edt-plat/services/relation-service/pkg/logger
