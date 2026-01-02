package v1

import (
	"github.com/elsyarif/boilerplate-gin/application/usecase"
	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	Cfg            *config.Config
	UserRegisterUC *usecase.RegisterUserUseCase
}

func NewHandler(handler *gin.RouterGroup, h *Handler) {

	userHandler := NewUserHandler(h.UserRegisterUC)

	handler.POST("/user/register", userHandler.Register)
}
