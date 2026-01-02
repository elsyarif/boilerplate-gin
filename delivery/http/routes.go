package http

import (
	"github.com/elsyarif/boilerplate-gin/application/usecase"
	v1 "github.com/elsyarif/boilerplate-gin/delivery/http/v1"
	"github.com/elsyarif/boilerplate-gin/domain/repository"
	"github.com/elsyarif/boilerplate-gin/domain/service"
	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/elsyarif/boilerplate-gin/pkg/logger"
	"github.com/gin-gonic/gin"
)

type Routes struct {
	Cfg            *config.Config
	Log            logger.Logger
	UserRepository repository.UserRepository
	AuthService    service.AuthService
	EventPublish   service.EventPublisher
}

func NewRoutes(handler *gin.Engine, r *Routes) {
	handler.GET("/health", func(c *gin.Context) {
		c.JSONP(200, gin.H{
			"status":  "success",
			"message": "OK service running...",
		})
	})

	registerUserUC := usecase.NewRegisterUserUseCase(r.Cfg, r.Log, r.UserRepository, r.AuthService, r.EventPublish)

	h1 := handler.Group("/v1")

	v1.NewHandler(h1, &v1.Handler{
		Cfg:            r.Cfg,
		UserRegisterUC: registerUserUC,
	})
}
