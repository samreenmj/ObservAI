package handlers

import (
	"net/http"

	"github.com/ASPCODES/ObservAI/apps/api/internal/errors"
	"github.com/ASPCODES/ObservAI/apps/api/internal/response"
	"github.com/ASPCODES/ObservAI/apps/api/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	service services.AuthService
}

func NewAuthHandler(s services.AuthService) *AuthHandler {
	return &AuthHandler{s}
}

type signupRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (h *AuthHandler) Signup(c *gin.Context) {
	var req signupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := h.service.Signup(req.Name, req.Email, req.Password); err != nil {
		response.Error(c, errors.MapToStatus(err), err.Error(), nil)
		return
	}

	response.Success(c, "User registered successfully", nil)
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	access, refresh, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		response.Error(c, errors.MapToStatus(err), err.Error(), nil)
		return
	}

	response.Success(c, "Login successful", gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	user, err := h.service.GetCurrentUser(userID)
	if err != nil {
		response.Error(c, errors.MapToStatus(err), err.Error(), nil)
		return
	}

	response.Success(c, "User profile retrieved", user)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req struct{ Token string `json:"refresh_token" binding:"required"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Refresh token required", nil)
		return
	}

	access, refresh, err := h.service.RefreshToken(req.Token)
	if err != nil {
		response.Error(c, errors.MapToStatus(err), err.Error(), nil)
		return
	}

	response.Success(c, "Token refreshed", gin.H{"access_token": access, "refresh_token": refresh})
}
