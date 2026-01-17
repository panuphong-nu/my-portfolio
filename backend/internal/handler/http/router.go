package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"portfolio-backend/internal/handler/http/middleware"
	"portfolio-backend/internal/infrastructure/auth"
	"portfolio-backend/internal/infrastructure/logger"
)

type Router struct {
	engine            *gin.Engine
	log               *logger.Logger
	jwtManager        *auth.JWTManager
	authHandler       *AuthHandler
	projectHandler    *ProjectHandler
	skillHandler      *SkillHandler
	experienceHandler *ExperienceHandler
	educationHandler  *EducationHandler
}

type RouterConfig struct {
	Logger            *logger.Logger
	JWTManager        *auth.JWTManager
	AuthHandler       *AuthHandler
	ProjectHandler    *ProjectHandler
	SkillHandler      *SkillHandler
	ExperienceHandler *ExperienceHandler
	EducationHandler  *EducationHandler
}

func NewRouter(cfg RouterConfig) *Router {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	return &Router{
		engine:            engine,
		log:               cfg.Logger,
		jwtManager:        cfg.JWTManager,
		authHandler:       cfg.AuthHandler,
		projectHandler:    cfg.ProjectHandler,
		skillHandler:      cfg.SkillHandler,
		experienceHandler: cfg.ExperienceHandler,
		educationHandler:  cfg.EducationHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	r.engine.Use(middleware.RecoveryMiddleware(r.log))
	r.engine.Use(middleware.LoggerMiddleware(r.log))
	r.engine.Use(corsMiddleware())

	r.engine.GET("/health", r.healthCheck)

	api := r.engine.Group("/api/v1")
	{
		r.setupAuthRoutes(api)
		r.setupPublicRoutes(api)
		r.setupProtectedRoutes(api)
	}

	return r.engine
}

func (r *Router) setupAuthRoutes(rg *gin.RouterGroup) {
	auth := rg.Group("/auth")
	{
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)
		auth.POST("/refresh", r.authHandler.RefreshToken)

		authRequired := auth.Group("")
		authRequired.Use(middleware.AuthMiddleware(r.jwtManager))
		{
			authRequired.POST("/logout", r.authHandler.Logout)
			authRequired.POST("/logout-all", r.authHandler.LogoutAll)
		}
	}
}

func (r *Router) setupPublicRoutes(rg *gin.RouterGroup) {
	rg.GET("/projects", r.projectHandler.ListPublished)
	rg.GET("/projects/featured", r.projectHandler.ListFeatured)
	rg.GET("/projects/:slug", r.projectHandler.GetBySlug)

	rg.GET("/skills", r.skillHandler.List)
	rg.GET("/skills/search", r.skillHandler.Search)

	rg.GET("/experiences", r.experienceHandler.List)
	rg.GET("/experiences/current", r.experienceHandler.GetCurrent)

	rg.GET("/educations", r.educationHandler.List)
}

func (r *Router) setupProtectedRoutes(rg *gin.RouterGroup) {
	protected := rg.Group("")
	protected.Use(middleware.AuthMiddleware(r.jwtManager))
	{
		admin := protected.Group("/admin")
		{
			projects := admin.Group("/projects")
			{
				projects.GET("", r.projectHandler.List)
				projects.POST("", r.projectHandler.Create)
				projects.GET("/:id", r.projectHandler.GetByID)
				projects.PUT("/:id", r.projectHandler.Update)
				projects.DELETE("/:id", r.projectHandler.Delete)
				projects.POST("/:id/publish", r.projectHandler.Publish)
				projects.POST("/:id/unpublish", r.projectHandler.Unpublish)
			}

			skills := admin.Group("/skills")
			{
				skills.POST("", r.skillHandler.Create)
				skills.GET("/:id", r.skillHandler.GetByID)
				skills.PUT("/:id", r.skillHandler.Update)
				skills.DELETE("/:id", r.skillHandler.Delete)
			}

			experiences := admin.Group("/experiences")
			{
				experiences.POST("", r.experienceHandler.Create)
				experiences.GET("/:id", r.experienceHandler.GetByID)
				experiences.PUT("/:id", r.experienceHandler.Update)
				experiences.DELETE("/:id", r.experienceHandler.Delete)
			}

			educations := admin.Group("/educations")
			{
				educations.POST("", r.educationHandler.Create)
				educations.GET("/:id", r.educationHandler.GetByID)
				educations.PUT("/:id", r.educationHandler.Update)
				educations.DELETE("/:id", r.educationHandler.Delete)
			}
		}
	}
}

func (r *Router) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "portfolio-api",
	})
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
