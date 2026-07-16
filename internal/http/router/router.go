package router

import (
	"tbk/internal/http/handler"
	"tbk/internal/http/middleware"
	"tbk/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Deps struct {
	Log            *zap.Logger
	AuthService    *service.AuthService
	SearchHandler  *handler.SearchHandler
	AuthHandler    *handler.AuthHandler
	ProductHandler *handler.ProductHandler
	AdminHandler   *handler.AdminHandler
}

func New(deps Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestResponseLogger(deps.Log))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.POST("/auth/register", deps.AuthHandler.Register)
	api.POST("/auth/login", deps.AuthHandler.Login)
	api.POST("/auth/logout", deps.AuthHandler.Logout)
	api.POST("/search", deps.SearchHandler.Search)
	api.GET("/products/:platform/:item_id", deps.ProductHandler.Detail)

	admin := r.Group("/admin", middleware.Auth(deps.AuthService), middleware.AdminOnly())
	admin.GET("/users", deps.AdminHandler.ListUsers)
	admin.GET("/users/:id/commissions", deps.AdminHandler.ListUserCommissions)
	admin.GET("/platforms", deps.AdminHandler.ListPlatforms)
	admin.PUT("/platforms/:platform", deps.AdminHandler.UpdatePlatform)

	return r
}
