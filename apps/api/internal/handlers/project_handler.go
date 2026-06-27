package handlers

import (
	"net/http"

	"github.com/ASPCODES/ObservAI/apps/api/internal/errors"
	"github.com/ASPCODES/ObservAI/apps/api/internal/response"
	"github.com/ASPCODES/ObservAI/apps/api/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProjectHandler struct {
	service services.ProjectService
}

func NewProjectHandler(s services.ProjectService) *ProjectHandler {
	return &ProjectHandler{s}
}

func (h *ProjectHandler) List(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	projects, err := h.service.List(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to list projects", nil)
		return
	}
	response.Success(c, "Projects retrieved", projects)
}

type projectRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func (h *ProjectHandler) Create(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	var req projectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	project, err := h.service.Create(userID, req.Name, req.Description)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create project", nil)
		return
	}
	response.Success(c, "Project created", project)
}

func (h *ProjectHandler) Get(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid project ID", nil)
		return
	}

	project, err := h.service.Get(id, userID)
	if err != nil {
		response.Error(c, errors.MapToStatus(err), err.Error(), nil)
		return
	}
	response.Success(c, "Project detail", project)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	id, _ := uuid.Parse(c.Param("id"))
	var req projectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid body", nil)
		return
	}

	project, err := h.service.Update(id, userID, req.Name, req.Description)
	if err != nil {
		response.Error(c, errors.MapToStatus(err), err.Error(), nil)
		return
	}
	response.Success(c, "Project updated", project)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	id, _ := uuid.Parse(c.Param("id"))

	if err := h.service.Delete(id, userID); err != nil {
		response.Error(c, errors.MapToStatus(err), err.Error(), nil)
		return
	}
	response.Success(c, "Project deleted", nil)
}
