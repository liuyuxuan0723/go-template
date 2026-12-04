package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/otel/trace"

	_ "github.com/liuyuxuan0723/go-template/docs/api"
)

const (
	apiPrefix = "/api/v1"
	usersPath = "/users"
)

type Handler struct {
	users   *User
	tracer  trace.Tracer
	metrics http.Handler
}

func NewHandler(users *User) *Handler {
	return &Handler{users: users}
}

func NewInstrumentedHandler(users *User, tracer trace.Tracer, metrics http.Handler) *Handler {
	return &Handler{users: users, tracer: tracer, metrics: metrics}
}

func (h *Handler) Router() *gin.Engine {
	router := gin.New()
	if h.tracer != nil {
		router.Use(traceRequests(h.tracer))
	}
	router.Use(logRequests, recoverRequests())
	router.GET("/healthz", health)
	if h.metrics != nil {
		router.GET("/metrics", gin.WrapH(h.metrics))
	}
	router.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))

	users := router.Group(apiPrefix + usersPath)
	users.POST("", h.users.Create)
	users.GET("", h.users.Find)
	users.GET("/:id", h.users.Get)
	users.PUT("/:id", h.users.Update)
	users.PATCH("/:id/status", h.users.SetStatus)
	users.DELETE("/:id", h.users.Delete)
	return router
}
