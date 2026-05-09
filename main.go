package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"

	"iptv-backend/config"
	"iptv-backend/database"
	"iptv-backend/middleware"
	"iptv-backend/handlers"
	"iptv-backend/socket"
)

func main() {
	config.Load()
	database.Connect()

	// Socket.IO
	socket.Init()

	// Gin router
	r := gin.Default()
	r.Use(cors.Default())

	api := r.Group("/api")
	{
		api.POST("/auth/login", handlers.Login)

		// TV profiles
		p := api.Group("/tv_profiles")
		p.Use(middleware.AuthRequired())
		{
			p.POST("/index", handlers.ProfileIndex)
			p.POST("/create", handlers.ProfileCreate)
			p.GET("/get/:id", handlers.ProfileGetByID)
			p.POST("/update", handlers.ProfileUpdate)
			p.POST("/delete", handlers.ProfileDelete)
		}

		// TV customers
		tv := api.Group("/tvs")
		tv.Use(middleware.AuthRequired())
		{
			tv.POST("/index", handlers.TVIndex)
			tv.POST("/pending", handlers.TVPending)
			tv.GET("/get_profiles", handlers.TVGetProfiles)
			tv.POST("/create", handlers.TVCreate)
			tv.GET("/get/:id", handlers.TVGetByID)
			tv.POST("/update", handlers.TVUpdate)
			tv.POST("/activate", handlers.TVActivate)
			tv.POST("/delete", handlers.TVDelete)
			tv.POST("/activate_or_cancel", handlers.TVActivateOrCancel)
		}

		// Streams
		stream := api.Group("/streams")
		stream.Use(middleware.AuthRequired())
		{
			stream.GET("", handlers.StreamIndex)
			stream.POST("", handlers.StreamCreate)
			stream.GET("/:id", handlers.StreamShow)
			stream.PUT("/:id", handlers.StreamUpdate)
			stream.DELETE("/:id", handlers.StreamDelete)
			stream.POST("/:id/start", handlers.StreamStart)
			stream.POST("/:id/stop", handlers.StreamStop)
		}

		// HLS proxy endpoints (no auth middleware for these specific ones)
		api.GET("/stream/auth", handlers.HLSAuth)
		api.GET("/stream-auth-check", handlers.HLSCheck)
		api.GET("/stream-auth-check/:slug", handlers.HLSCheck)
		api.GET("/hls-proxy/:slug/:file", handlers.HLSProxy)
	}

	// Combined HTTP server: Gin on /api, Socket.IO on /socket.io/
	mux := http.NewServeMux()
	mux.Handle("/api/", r)
	mux.Handle("/socket.io/", socket.Handler())

	addr := ":" + config.AppConfig.Port
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}
	log.Printf("Server listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}