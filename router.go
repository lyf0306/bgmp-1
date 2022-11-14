package main

import (
	"github.com/bgmp/docs"
	"github.com/bgmp/handler"
	"github.com/bgmp/handler/ping"
	"github.com/bgmp/handler/user"
	"github.com/bgmp/middleware"
	"github.com/gin-gonic/gin"
	"net/http"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

const ApiBase = "/bgmp"

// Load loads the middlewares, routes, handlers.
func Load(g *gin.Engine, mw ...gin.HandlerFunc) *gin.Engine {
	// Middlewares.
	g.Use(gin.Recovery())
	g.Use(mw...)

	// 404 Handler.
	g.NoRoute(func(c *gin.Context) {
		handler.ReplyString(c, http.StatusNotFound, "The incorrect API route.")
	})

	// swagger
	docs.SwaggerInfo.Title = "Blood Glucose Mini Program API"
	docs.SwaggerInfo.Version = "0.1"
	docs.SwaggerInfo.Host = "47.104.23.68:9090"
	docs.SwaggerInfo.BasePath = ApiBase
	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	u := g.Group(ApiBase)
	u.Use(middleware.Logging)
	{
		u.Any("/ping", ping.DefaultHandler)
		u.Any("/user", user.DefaultHandler)
	}

	return g
}
