package main

import (
	"go-auth/config"
	"go-auth/database"
	"go-auth/handlers"
	"go-auth/middleware"
	"go-auth/services"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Load configuration
	cfg := config.Load()

	// Connect to database
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize services
	userService := services.NewUserService(db.DB)
	walletService := services.NewWalletService(db.DB)
	sessionService := services.NewSessionService(db.DB)
	jwtService := services.NewJWTService(cfg.JWTSecret)
	web3Service := services.NewWeb3Service()
	googleOAuthService := services.NewGoogleOAuthService(cfg)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userService, walletService, sessionService, jwtService, web3Service, googleOAuthService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtService, sessionService)

	// Setup Gin router
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}
	
	r := gin.Default()

	// Load HTML templates
	r.LoadHTMLGlob("templates/*")
	r.Static("/static", "./static")

	// Public routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title": "Go Auth System",
		})
	})

	r.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login.html", gin.H{
			"title": "Login",
		})
	})

	r.GET("/register", func(c *gin.Context) {
		c.HTML(200, "register.html", gin.H{
			"title": "Register",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Authentication routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login/email", authHandler.LoginEmail)
			auth.POST("/login/wallet", authHandler.LoginWallet)
			auth.GET("/google", authHandler.GoogleLogin)
			auth.GET("/google/callback", authHandler.GoogleCallback)
			auth.POST("/logout", authMiddleware.RequireAuth(), authHandler.Logout)
			auth.POST("/refresh", authMiddleware.RequireAuth(), authHandler.RefreshToken)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(authMiddleware.RequireAuth())
		{
			protected.GET("/profile", authHandler.GetProfile)
			protected.POST("/verify-email", authHandler.VerifyEmail)
			protected.POST("/bind-wallet", authHandler.BindWallet)
		}

		// Authenticated routes (requires is_authenticated = true)
		authenticated := api.Group("/")
		authenticated.Use(authMiddleware.RequireAuthenticated())
		{
			authenticated.GET("/dashboard", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"message": "Welcome to authenticated dashboard",
					"user_id": c.GetInt("user_id"),
				})
			})
		}

		// Complete profile routes (requires profile_complete = true)
		complete := api.Group("/")
		complete.Use(authMiddleware.RequireProfileComplete())
		{
			complete.GET("/premium", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"message": "Welcome to premium features",
					"user_id": c.GetInt("user_id"),
				})
			})
		}
	}

	// Start session cleanup routine
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := sessionService.CleanupExpiredSessions(); err != nil {
				log.Printf("Failed to cleanup expired sessions: %v", err)
			}
		}
	}()

	log.Printf("Server starting on port %s", cfg.ServerPort)
	log.Fatal(r.Run(":" + cfg.ServerPort))
}
