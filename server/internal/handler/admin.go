package handler

import (
	"strconv"
	"time"

	"slurm-web/server/internal/model"
	"slurm-web/server/internal/pkg/response"
	"slurm-web/server/internal/pkg/slurm"
	dbpkg "slurm-web/server/internal/repository"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	slurmClient *slurm.Client
}

func NewAdminHandler(sc *slurm.Client) *AdminHandler {
	return &AdminHandler{slurmClient: sc}
}

// ListUsers
func (h *AdminHandler) ListUsers(c *gin.Context) {
	var users []model.User
	query := dbpkg.DB.Model(&model.User{})
	if role := c.Query("role"); role != "" {
		query = query.Where("role = ?", role)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	query.Count(&total)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&users)
	// Strip password hash
	type safeUser struct {
		ID         uint64     `json:"id"`
		Username   string     `json:"username"`
		Email      string     `json:"email"`
		Role       string     `json:"role"`
		Status     string     `json:"status"`
		QuotaDiskMB int       `json:"quota_disk_mb"`
		QuotaJobs  int        `json:"quota_jobs"`
		LastLoginAt *time.Time `json:"last_login_at"`
		CreatedAt  time.Time  `json:"created_at"`
	}
	var list []safeUser
	for _, u := range users {
		list = append(list, safeUser{
			ID:          u.ID,
			Username:    u.Username,
			Email:       u.Email,
			Role:        u.Role,
			Status:      u.Status,
			QuotaDiskMB: u.QuotaDiskMB,
			QuotaJobs:  u.QuotaJobs,
			LastLoginAt: u.LastLoginAt,
			CreatedAt:   u.CreatedAt,
		})
	}
	response.Page(c, list, total, page, pageSize)
}

// UpdateUser
func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var user model.User
	if err := dbpkg.DB.First(&user, id).Error; err != nil {
		response.NotFound(c, "user not found")
		return
	}
	var req struct {
		Role        *string `json:"role"`
		QuotaDiskMB *int    `json:"quota_disk_mb"`
		QuotaJobs   *int    `json:"quota_jobs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.QuotaDiskMB != nil {
		user.QuotaDiskMB = *req.QuotaDiskMB
	}
	if req.QuotaJobs != nil {
		user.QuotaJobs = *req.QuotaJobs
	}
	dbpkg.DB.Save(&user)
	response.Success(c, gin.H{"message": "user updated"})
}

// UpdateUserStatus (approve/reject/disable)
func (h *AdminHandler) UpdateUserStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var user model.User
	if err := dbpkg.DB.First(&user, id).Error; err != nil {
		response.NotFound(c, "user not found")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required"` // active, inactive, pending, rejected
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	user.Status = req.Status
	dbpkg.DB.Save(&user)
	response.Success(c, gin.H{"message": "user status updated"})
}

// DrainNode
func (h *AdminHandler) DrainNode(c *gin.Context) {
	var req struct {
		Reason string `json:"reason"`
	}
	c.ShouldBindJSON(&req)
	if req.Reason == "" {
		req.Reason = "administrative drain"
	}
	if err := h.slurmClient.DrainNode(c.Param("name"), req.Reason); err != nil {
		response.InternalError(c, "failed to drain node: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "node drained"})
}

// ResumeNode
func (h *AdminHandler) ResumeNode(c *gin.Context) {
	if err := h.slurmClient.ResumeNode(c.Param("name")); err != nil {
		response.InternalError(c, "failed to resume node: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "node resumed"})
}

// AuditLogs
func (h *AdminHandler) AuditLogs(c *gin.Context) {
	var logs []model.AuditLog
	query := dbpkg.DB.Model(&model.AuditLog{})
	if userID := c.Query("user_id"); userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	if action := c.Query("action"); action != "" {
		query = query.Where("action = ?", action)
	}
	if start := c.Query("start_time"); start != "" {
		query = query.Where("created_at >= ?", start)
	}
	if end := c.Query("end_time"); end != "" {
		query = query.Where("created_at <= ?", end)
	}
	query = query.Order("created_at DESC")
	var total int64
	query.Count(&total)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)
	response.Page(c, logs, total, page, pageSize)
}
