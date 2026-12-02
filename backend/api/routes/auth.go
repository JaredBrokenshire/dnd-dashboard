package routes

import (
	"dnd/api"
	"dnd/api/handlers"
	"dnd/config"
	mw "dnd/pkg/middleware"
	"github.com/labstack/echo/v4/middleware"
	"os"
)

func authRoutes(s *api.Server) {
	authHandler := handlers.NewAuthHandler(s)

	auth := s.Echo.Group("/auth")
	limiterStore := middleware.NewRateLimiterMemoryStore(config.Get().LoginRateLimit)

	auth.POST("/register", authHandler.Register, middleware.RateLimiter(limiterStore))
	auth.POST("/login", authHandler.Login, middleware.RateLimiter(limiterStore))
	auth.POST("/refresh", authHandler.Refresh, middleware.RateLimiter(limiterStore))

	protectedAuth := auth.Group("")
	protectedAuth.Use(mw.JWTAuth(os.Getenv("JWT_SECRET")))

	protectedAuth.GET("/me", authHandler.Me)
	protectedAuth.POST("/logout", authHandler.Logout)
}
