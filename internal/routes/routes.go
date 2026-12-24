package routes

import (
	"RouteVaire/internal/handlers"
	"RouteVaire/internal/middleware"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/validation"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

func Setup(r *gin.Engine, authHandler *handlers.AuthHandler, orgHandler *handlers.OrgHandler, appHandler *handlers.AppHandler, apiKeyHandler *handlers.APIKeyHandler, endpointHandler *handlers.EndpointHandler, subscriptionHandler *handlers.SubscriptionHandler, eventHandler *handlers.EventHandler, dlqHandler *handlers.DLQHandler, inviteHandler *handlers.InviteHandler, jwtSecret string, rdb *redis.Client, userRepo *repository.UserRepository, membershipRepo *repository.MembershipRepository, apiKeyRepo *repository.APIKeyRepository) {
	validation.MustRegister()
	r.GET("/health", handlers.Health)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	auth := r.Group("/api/v1/auth", middleware.AuthRateLimit(rdb))
	auth.POST("/register", authHandler.Register)
	auth.POST("/verify-email", authHandler.VerifyEmail)
	auth.POST("/resend-otp", authHandler.ResendOTP)
	auth.POST("/login", authHandler.Login)
	auth.POST("/forgot-password", authHandler.ForgotPassword)
	auth.POST("/verify-reset-otp", authHandler.VerifyResetOTP)
	auth.POST("/reset-password", authHandler.ResetPassword)
	auth.POST("/refresh", authHandler.Refresh)
	auth.POST("/logout", authHandler.Logout)

	r.POST("/api/v1/events", middleware.APIKeyAuth(apiKeyRepo, "events:write"), eventHandler.Create)

	protected := r.Group("/api/v1", middleware.JWTAuth(jwtSecret, userRepo))
	protected.GET("/me", authHandler.Me)
	protected.POST("/orgs", orgHandler.Create)
	protected.GET("/orgs", orgHandler.ListMine)

	protected.POST("/orgs/:id/apps", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), appHandler.Register)
	protected.POST("/orgs/:id/apps/:appId/keys", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), apiKeyHandler.Create)
	protected.GET("/orgs/:id/apps/:appId/keys", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), apiKeyHandler.List)
	protected.POST("/orgs/:id/apps/:appId/keys/:keyId/rotate", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), apiKeyHandler.Rotate)
	protected.DELETE("/orgs/:id/apps/:appId/keys/:keyId", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), apiKeyHandler.Revoke)
	protected.POST("/orgs/:id/apps/:appId/endpoints", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), endpointHandler.Register)
	protected.GET("/orgs/:id/apps/:appId/endpoints", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer", "viewer"), endpointHandler.List)
	protected.GET("/orgs/:id/apps/:appId/endpoints/:endpointId", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer", "viewer"), endpointHandler.Get)
	protected.PATCH("/orgs/:id/apps/:appId/endpoints/:endpointId", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), endpointHandler.Update)
	protected.DELETE("/orgs/:id/apps/:appId/endpoints/:endpointId", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), endpointHandler.Delete)
	protected.POST("/orgs/:id/apps/:appId/subscriptions", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), subscriptionHandler.Create)
	protected.GET("/orgs/:id/apps/:appId/subscriptions", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer", "viewer"), subscriptionHandler.List)
	protected.GET("/orgs/:id/apps/:appId/subscriptions/:subId", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer", "viewer"), subscriptionHandler.Get)
	protected.PATCH("/orgs/:id/apps/:appId/subscriptions/:subId", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), subscriptionHandler.Update)
	protected.DELETE("/orgs/:id/apps/:appId/subscriptions/:subId", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), subscriptionHandler.Delete)
	protected.GET("/orgs/:id/apps/:appId/dlq", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), dlqHandler.List)
	protected.GET("/orgs/:id/apps/:appId/dlq/:dlqId", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), dlqHandler.Get)
	protected.POST("/orgs/:id/apps/:appId/dlq/:dlqId/retry", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer"), dlqHandler.Retry)

	protected.POST("/orgs/:id/invites", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), inviteHandler.Create)
	protected.GET("/orgs/:id/invites", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), inviteHandler.List)
	protected.DELETE("/orgs/:id/invites/:inviteId", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), inviteHandler.Revoke)
	protected.POST("/invites/accept", inviteHandler.Accept)

	protected.GET("/orgs/:id/members", middleware.RequireOrgRole(membershipRepo, "owner", "admin", "developer", "viewer"), orgHandler.ListMembers)
	protected.PATCH("/orgs/:id/members/:userId", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), orgHandler.UpdateMemberRole)
	protected.DELETE("/orgs/:id/members/:userId", middleware.RequireOrgRole(membershipRepo, "owner", "admin"), orgHandler.RemoveMember)
}
