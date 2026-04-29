package routes

import (
	"notion-app/controllers"
	"notion-app/database"
	"notion-app/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Bulletproof CORS config
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept", "X-Requested-With"}
	r.Use(cors.New(corsConfig))
	// Serve uploaded images statically
	r.Static("/uploads", "./uploads")

	// Root endpoint so localhost:8080 doesn't show 404
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome to the Notion Clone API!"})
	})

	// Auth endpoints
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
		auth.GET("/verify", controllers.VerifyEmail)
		auth.POST("/forgot-password", controllers.ForgotPassword)
		auth.POST("/reset-password", controllers.ResetPassword)
	}

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	
	// Notes endpoints
	notes := api.Group("/notes")
	{
		notes.GET("", controllers.GetNotes)
		notes.POST("", controllers.CreateNote)
		notes.PUT("/:id", controllers.UpdateNote)
		notes.DELETE("/:id", controllers.DeleteNote)
	}

	// Uploads endpoint
	api.POST("/upload", controllers.UploadImage)

	// Example of protected routes utilizing the auth middleware
	protected := api.Group("/protected")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			var email string
			var createdAt string
			
			// Use CAST to explicitly return a string that Go scan can handle to avoid driver crash
			err := database.DB.QueryRow("SELECT email, CAST(created_at AS VARCHAR) FROM users WHERE id = $1", userID).Scan(&email, &createdAt)
			if err != nil {
				c.JSON(500, gin.H{"error": "Failed to fetch profile: " + err.Error()})
				return
			}
			
			var noteCount int
			database.DB.QueryRow("SELECT count(*) FROM notes WHERE user_id = $1", userID).Scan(&noteCount)

			c.JSON(200, gin.H{
				"email": email, 
				"created_at": createdAt,
				"total_notes": noteCount,
			})
		})
	}

	return r
}
