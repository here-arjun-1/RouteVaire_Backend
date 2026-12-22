package app

import (
	"RouteVaire/internal/config"
	"RouteVaire/internal/handlers"
	"RouteVaire/internal/middleware"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/routes"
	"RouteVaire/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func New(cfg config.Config, db *gorm.DB, rdb *redis.Client, emailQueue services.OTPEmailEnqueuer, publisher services.DeliveryPublisher) *gin.Engine {
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)
	otpRepo := repository.NewOTPRepository(rdb)
	orgRepo := repository.NewOrgRepository(db)
	membershipRepo := repository.NewMembershipRepository(db)
	appRepo := repository.NewAppRepository(db)
	apiKeyRepo := repository.NewAPIKeyRepository(db)
	endpointRepo := repository.NewEndpointRepository(db)
	subscriptionRepo := repository.NewSubscriptionRepository(db)
	eventRepo := repository.NewEventRepository(db)
	deliveryRepo := repository.NewDeliveryRepository(db)
	dlqRepo := repository.NewDLQRepository(db)

	authService := services.NewAuthService(db, userRepo, tokenRepo, otpRepo, emailQueue, cfg.JWTSecret)
	orgService := services.NewOrgService(db, orgRepo, membershipRepo)
	appService := services.NewAppService(orgRepo, appRepo)
	apiKeyService := services.NewAPIKeyService(db, appRepo, apiKeyRepo)
	endpointService := services.NewEndpointService(appRepo, endpointRepo)
	subscriptionService := services.NewSubscriptionService(appRepo, endpointRepo, subscriptionRepo)
	eventService := services.NewEventService(db, eventRepo, subscriptionRepo, deliveryRepo, publisher, cfg.RetryMaxAttempts)
	dlqService := services.NewDLQService(appRepo, dlqRepo, deliveryRepo, publisher)

	authHandler := handlers.NewAuthHandler(authService)
	orgHandler := handlers.NewOrgHandler(orgService)
	appHandler := handlers.NewAppHandler(appService)
	apiKeyHandler := handlers.NewAPIKeyHandler(apiKeyService)
	endpointHandler := handlers.NewEndpointHandler(endpointService)
	subscriptionHandler := handlers.NewSubscriptionHandler(subscriptionService)
	eventHandler := handlers.NewEventHandler(eventService)
	dlqHandler := handlers.NewDLQHandler(dlqService)

	r := gin.Default()
	r.Use(middleware.Metrics())
	routes.Setup(r, authHandler, orgHandler, appHandler, apiKeyHandler, endpointHandler, subscriptionHandler, eventHandler, dlqHandler, cfg.JWTSecret, rdb, userRepo, membershipRepo, apiKeyRepo)
	return r
}
