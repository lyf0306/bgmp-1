package main

import (
	"github.com/bgmp/handler"
	"github.com/bgmp/handler/ping"
	"github.com/bgmp/handler/user"
	"github.com/bgmp/middleware"
	"github.com/gin-gonic/gin"
	"net/http"
)

// Load loads the middlewares, routes, handlers.
func Load(g *gin.Engine, mw ...gin.HandlerFunc) *gin.Engine {
	// Middlewares.
	g.Use(gin.Recovery())
	g.Use(mw...)

	g.Use(middleware.Logging)

	// 404 Handler.
	g.NoRoute(func(c *gin.Context) {
		handler.ReplyString(c, http.StatusNotFound, "The incorrect API route.")
	})

	u := g.Group("/bgmp")
	{
		u.Any("/ping", ping.DefaultHandler)
		u.Any("/user", user.DefaultHandler)
	}

	return g
}
