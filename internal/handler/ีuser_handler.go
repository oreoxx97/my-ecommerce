package handler

import (
	"net/http"
	"my-ecommerce/internal/model"
	"my-ecommerce/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(s service.UserService) *UserHandler {
	return &UserHandler{service: s}
}

// GET /users
func (h *UserHandler) GetAll(c *gin.Context) {
	users := h.service.GetAll()
	c.JSON(http.StatusOK, users)
}

// POST /users
func (h *UserHandler) Create(c *gin.Context) {
	var req model.User
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	created, err := h.service.Create(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}
