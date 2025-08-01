package main

import (
	"log"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"erp-system/internal/config"
	"erp-system/internal/database"
	"erp-system/internal/handlers"
	"erp-system/internal/middleware"
)

func main() {
	log.Println("Starting ERP System...")

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default values")
	}

	// Initialize configuration
	cfg := config.Load()
	log.Printf("Configuration loaded: Environment=%s, Port=%s", cfg.Environment, cfg.Port)

	// Initialize database
	log.Println("Initializing database...")
	db, err := initDatabase(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Println("Database connected successfully")

	// Auto-migrate tables
	log.Println("Running database migrations...")
	if err := database.AutoMigrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Seed initial data
	log.Println("Seeding initial data...")
	if err := database.SeedInitialData(db); err != nil {
		log.Fatal("Failed to seed initial data:", err)
	}

	// Create sample module for demonstration
	log.Println("Creating sample data...")
	var adminUser uint = 1 // Admin user ID from seeding
	if err := database.CreateSampleModule(db, adminUser); err != nil {
		log.Printf("Warning: Failed to create sample module: %v", err)
	}

	// Setup router
	log.Println("Setting up router...")
	router := setupRouter(db, cfg)

	log.Printf("🚀 Server starting on http://localhost:%s", cfg.Port)
	log.Printf("📊 Access the ERP System at: http://localhost:%s", cfg.Port)
	log.Printf("🔐 Default login - Username: admin, Password: admin123")
	
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func initDatabase(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// Enable foreign keys for SQLite
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	_, err = sqlDB.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		return nil, err
	}

	return db, nil
}

func setupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Add recovery middleware first
	router.Use(middleware.RecoveryMiddleware())

	// Security middleware
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CORS())
	
	// Request logging
	router.Use(middleware.RequestLogger())

	// Session middleware - CRITICAL: Must be added before auth routes
	store := middleware.SessionStore(cfg.SessionSecret)
	router.Use(sessions.Sessions("erp_session", store))

	// Static files
	router.Static("/static", "./web/static")
	router.LoadHTMLGlob("web/templates/**/*.html")

	// Initialize handlers
	h := handlers.New(db)

	// Setup routes
	setupRoutes(router, h, cfg)

	return router
}

func setupRoutes(router *gin.Engine, h *handlers.Handlers, cfg *config.Config) {
	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "erp-system"})
	})

	// Public routes (no authentication required)
	public := router.Group("/")
	{
		public.GET("/login", h.Web.LoginPage)
		public.POST("/login", h.Web.Login)
	}

	// Protected web routes
	web := router.Group("/")
	web.Use(middleware.AuthRequired())
	{
		web.GET("/", h.Web.Home)
		web.GET("/logout", h.Web.Logout)
	}

	// Admin routes (protected + admin only)
	admin := router.Group("/admin")
	admin.Use(middleware.AuthRequired())
	admin.Use(middleware.AdminRequired())
	{
		// Module management
		admin.GET("/modules", h.Web.ModulesPage)
		admin.POST("/modules", h.Admin.CreateModule)
		admin.PUT("/modules/:id", h.Admin.UpdateModule)

		// Entity management  
		admin.GET("/entities", h.Web.EntitiesPage)
		admin.POST("/entities", h.Admin.CreateEntity)
		admin.PUT("/entities/:id", h.Admin.UpdateEntity)

		// Field management
		admin.GET("/entities/:id/fields", h.Web.EntityFieldsPage)
		admin.POST("/entities/:id/fields", h.Admin.CreateField)
		admin.PUT("/fields/:id", h.Admin.UpdateField)
		admin.DELETE("/fields/:id", h.Admin.DeleteField)

		// Form management
		admin.POST("/entities/:id/forms", h.Admin.CreateForm)
		admin.PUT("/forms/:id", h.Admin.UpdateForm)

		// User management
		admin.GET("/users", h.Web.UsersPage)
		admin.POST("/users", h.Admin.CreateUser)
		admin.PUT("/users/:id", h.Admin.UpdateUser)

		// Role management
		admin.GET("/roles", h.Web.RolesPage)
		admin.POST("/roles", h.Admin.CreateRole)
		admin.PUT("/roles/:id", h.Admin.UpdateRole)
	}

	// Data entry routes (protected)
	data := router.Group("/data")
	data.Use(middleware.AuthRequired())
	{
		data.GET("/:entity", h.Data.ListRecords)
		data.GET("/:entity/create", h.Data.CreateRecordForm)
		data.POST("/:entity", h.Data.CreateRecord)
		data.GET("/:entity/:id", h.Data.ViewRecord)
		data.GET("/:entity/:id/edit", h.Data.EditRecordForm)
		data.PUT("/:entity/:id", h.Data.UpdateRecord)
		data.DELETE("/:entity/:id", h.Data.DeleteRecord)
	}

	// API routes
	api := router.Group("/api/v1")
	api.Use(middleware.AuthRequired())
	api.Use(middleware.ContentType())
	{
		// Entity CRUD operations
		api.GET("/entities/:entity/records", h.API.GetRecords)
		api.POST("/entities/:entity/records", h.API.CreateRecord)
		api.GET("/entities/:entity/records/:id", h.API.GetRecord)
		api.PUT("/entities/:entity/records/:id", h.API.UpdateRecord)
		api.DELETE("/entities/:entity/records/:id", h.API.DeleteRecord)

		// Bulk operations
		api.POST("/entities/:entity/records/bulk", h.API.BulkCreateRecords)
		api.PUT("/entities/:entity/records/bulk", h.API.BulkUpdateRecords)

		// Lookup and reference data
		api.GET("/entities/:entity/lookup", h.API.GetLookupData)
		api.GET("/master-data/:category", h.API.GetMasterData)

		// Schema and metadata
		api.GET("/entities/:entity/schema", h.API.GetEntitySchema)
		api.GET("/entities/:entity/forms/:type", h.API.GetFormLayout)

		// Export functionality
		api.GET("/entities/:entity/export", h.API.ExportRecords)
	}

	// Rate limiting for API endpoints
	if cfg.Environment == "production" {
		api.Use(middleware.RateLimiter(60)) // 60 requests per minute
	}
}