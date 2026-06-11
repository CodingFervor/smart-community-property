package main

import (
	"log"
	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/smart-community-property/internal/database"
)

func main() {
	r := gin.Default()
	r.POST("/api/v1/auth/login", func(c *gin.Context) { c.JSON(200, gin.H{"token": "mock"}) })

	api := r.Group("/api/v1")
	{
		// Communities
		api.GET("/communities", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.GET("/communities/:id", func(c *gin.Context) { c.JSON(200, gin.H{"data": gin.H{}}) })

		// Households & Residents
		api.GET("/households", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/households", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.POST("/residents", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.POST("/residents/:id/face", func(c *gin.Context) { c.JSON(200, gin.H{"message": "face registered"}) })

		// Bills
		api.GET("/bills", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/bills", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.POST("/bills/:id/pay", func(c *gin.Context) { c.JSON(200, gin.H{"message": "paid"}) })
		api.GET("/bills/my", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })

		// Repair
		api.POST("/repairs", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.GET("/repairs", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.PUT("/repairs/:id/assign", func(c *gin.Context) { c.JSON(200, gin.H{"message": "assigned"}) })
		api.PUT("/repairs/:id/complete", func(c *gin.Context) { c.JSON(200, gin.H{"message": "completed"}) })

		// Visitor
		api.POST("/visitors", func(c *gin.Context) { c.JSON(201, gin.H{"data": gin.H{"qr_code": "VISIT-12345"}}) })
		api.POST("/visitors/:id/verify", func(c *gin.Context) { c.JSON(200, gin.H{"message": "verified"}) })

		// Parking
		api.GET("/parking/spots", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/parking/spots", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.PUT("/parking/spots/:id/bind", func(c *gin.Context) { c.JSON(200, gin.H{"message": "bound"}) })

		// Announcements
		api.POST("/announcements", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.GET("/announcements", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })

		// Votes
		api.POST("/votes", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.GET("/votes", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/votes/:id/cast", func(c *gin.Context) { c.JSON(200, gin.H{"message": "voted"}) })

		// Access logs
		api.GET("/access-logs", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/access/face-verify", func(c *gin.Context) { c.JSON(200, gin.H{"matched": true}) })
	}

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	log.Println("Smart Community starting on :8080")
	addr := ":" + strconv.Itoa(8080)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		logger.Info("server listening", "port", 8080)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("server exited")
}
