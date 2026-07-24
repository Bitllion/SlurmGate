package handler

import (
	"strconv"

	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/model"
	"slurm-web/server/internal/pkg/response"
	dbpkg "slurm-web/server/internal/repository"

	"github.com/gin-gonic/gin"
)

type TemplateHandler struct{}

func NewTemplateHandler() *TemplateHandler {
	return &TemplateHandler{}
}

func (h *TemplateHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var templates []model.JobTemplate
	if err := dbpkg.DB.Where("user_id = ?", userID).Find(&templates).Error; err != nil {
		response.InternalError(c, "failed to list templates")
		return
	}
	response.Success(c, templates)
}

func (h *TemplateHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var tmpl model.JobTemplate
	if err := c.ShouldBindJSON(&tmpl); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	tmpl.UserID = userID
	if err := dbpkg.DB.Create(&tmpl).Error; err != nil {
		response.InternalError(c, "failed to create template")
		return
	}
	response.Success(c, tmpl)
}

func (h *TemplateHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var tmpl model.JobTemplate
	if err := dbpkg.DB.Where("id = ? AND user_id = ?", id, userID).First(&tmpl).Error; err != nil {
		response.NotFound(c, "template not found")
		return
	}
	var req model.JobTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	tmpl.Name = req.Name
	tmpl.Description = req.Description
	tmpl.PartitionName = req.PartitionName
	tmpl.Nodes = req.Nodes
	tmpl.CPU = req.CPU
	tmpl.MemoryMB = req.MemoryMB
	tmpl.GPU = req.GPU
	tmpl.Walltime = req.Walltime
	tmpl.ScriptContent = req.ScriptContent
	dbpkg.DB.Save(&tmpl)
	response.Success(c, tmpl)
}

func (h *TemplateHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := dbpkg.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&model.JobTemplate{}).Error; err != nil {
		response.InternalError(c, "failed to delete template")
		return
	}
	response.Success(c, gin.H{"message": "template deleted"})
}
