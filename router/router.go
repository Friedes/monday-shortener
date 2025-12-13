package router

import (
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"

	"mondayshortener/controller"
	appMiddleware "mondayshortener/middleware"
)

func New(h *controller.Handler, jwtSecret string) *gin.Engine {
	r := gin.Default()
	r.Use(appMiddleware.JWT(jwtSecret))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.POST("/shorten", h.Shorten)
	r.GET("/info/:short_code", h.Info)
	r.GET("/:short_code", h.Redirect)
	r.PUT("/:short_code", h.Update)
	r.DELETE("/:short_code", h.Delete)
	r.GET("/health", h.Health)
	r.GET("/version", h.Version)
	return r
}
