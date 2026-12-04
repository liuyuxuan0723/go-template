package controller

import (
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/otel/trace"

	_ "github.com/liuyuxuan0723/go-template/docs/api"
)

type Handler struct {
	users  *User
	tracer trace.Tracer
}

func NewHandler(users *User) *Handler {
	return &Handler{users: users}
}

func NewInstrumentedHandler(users *User, tracer trace.Tracer) *Handler {
	return &Handler{users: users, tracer: tracer}
}

func (h *Handler) Router() *gin.Engine {
	router := gin.New()
	router.Use(logRequests)
	recovery := recoverRequests()
	router.GET("/healthz", recovery, health)
	router.GET("/swagger/*any", recovery, ginswagger.WrapHandler(swaggerfiles.Handler))

	api := router.Group("/api/v1")
	if h.tracer != nil {
		api.Use(traceRequests(h.tracer))
	}
	api.Use(recovery)

	users := api.Group("/users")
	users.POST("", h.users.Create)
	users.GET("", h.users.Find)
	users.GET("/:id", h.users.Get)
	users.PUT("/:id", h.users.Update)
	users.PATCH("/:id/status", h.users.SetStatus)
	users.DELETE("/:id", h.users.Delete)
	return router
}
