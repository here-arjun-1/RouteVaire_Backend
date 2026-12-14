package app

import (
	"RouteVaire/internal/config"
	"RouteVaire/internal/handlers"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/routes"
	"RouteVaire/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func New(cfg config.Config, db *gorm.DB, rdb *redis.Client, emailQueue services.OTPEmailEnqueuer) *gin.Engine {
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)
	otpRepo := repository.NewOTPRepository(rdb)
	orgRepo := repository.NewOrgRepository(db)
	membershipRepo := repository.NewMembershipRepository(db)
	appRepo := repository.NewAppRepository(db)

	authService := services.NewAuthService(db, userRepo, tokenRepo, otpRepo, emailQueue, cfg.JWTSecret)
	orgService := services.NewOrgService(db, orgRepo, membershipRepo)
	appService := services.NewAppService(orgRepo, membershipRepo, appRepo)

	authHandler := handlers.NewAuthHandler(authService)
	orgHandler := handlers.NewOrgHandler(orgService)
	appHandler := handlers.NewAppHandler(appService)

	r := gin.Default()
	routes.Setup(r, authHandler, orgHandler, appHandler, cfg.JWTSecret, rdb, userRepo)
	return r
}
