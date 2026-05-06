package handlers

import (
	"context"
	"net/http"

	pb "github.com/yadukrishnan2004/backend/proto/auth"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	client pb.AuthServiceClient
}

func NewAuthHandler(
	client pb.AuthServiceClient,
) *AuthHandler {
	return &AuthHandler{
		client: client,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req pb.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	res, err := h.client.Register(
		context.Background(),
		&req,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": res.Token,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req pb.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid credentials",
		})
		return
	}

	res, err := h.client.Login(
		context.Background(),
		&req,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": res.Token,
	})
}