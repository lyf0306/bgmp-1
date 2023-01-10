package main

import (
	"github.com/bgmp/handler"
	"github.com/bgmp/handler/auth"
	"github.com/bgmp/handler/ping"
	"github.com/bgmp/handler/user"
	"github.com/bgmp/middleware"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"net/http"
)

const ApiBase = "/bgmp"

// Load loads the middlewares, routes, handlers.
func Load(g *gin.Engine, mw ...gin.HandlerFunc) *gin.Engine {
	// Middlewares.
	g.Use(gin.Recovery())
	g.Use(mw...)
	g.Use(gzip.Gzip(gzip.DefaultCompression))

	// 404 Handler.
	g.NoRoute(func(c *gin.Context) {
		handler.ReplyString(c, http.StatusNotFound, "The incorrect API route.")
	})

	u := g.Group(ApiBase)
	u.Use(middleware.Logging)
	{
		u.Any("/ping", ping.DefaultHandler)
		u.Any("/auth", auth.DefaultHandler)

		api := u.Group("/api")
		api.Use(middleware.JWT)
		{
			api.Any("/user", user.DefaultHandler)
		}
	}

	return g
}
