package v1

import (
	"net/http"

	"github.com/elsyarif/boilerplate-gin/application/usecase"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userRegisterUC *usecase.RegisterUserUseCase
}

func NewUserHandler(userRegisterUC *usecase.RegisterUserUseCase) *UserHandler {
	return &UserHandler{
		userRegisterUC: userRegisterUC,
	}
}

func (uh *UserHandler) Register(c *gin.Context) {
	request := &usecase.RegisterUserRequest{}
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := uh.userRegisterUC.Execute(c, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "User registered successfully",
		"data":    response,
	})
}
