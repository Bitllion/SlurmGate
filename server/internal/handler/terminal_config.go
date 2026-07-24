package handler

import (
	dbpkg "slurm-web/server/internal/repository"
	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/model"
	"slurm-web/server/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetTerminalConfig returns current user's terminal config
func GetTerminalConfig(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var cfg model.TerminalConfig
	err := dbpkg.DB.Where("user_id = ?", userID).First(&cfg).Error
	if err != nil {
		// Return empty defaults
		response.Success(c, model.TerminalConfig{
			UserID:   userID,
			Host:     "",
			Port:     22,
			Username: "",
			Password: "",
		})
		return
	}
	// Never return password in response
	cfg.Password = ""
	response.Success(c, cfg)
}

// SaveTerminalConfig saves or updates user's terminal config
func SaveTerminalConfig(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var input struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	if input.Host == "" {
		response.BadRequest(c, "host is required")
		return
	}
	if input.Port <= 0 || input.Port > 65535 {
		response.BadRequest(c, "invalid port")
		return
	}

	var cfg model.TerminalConfig
	result := dbpkg.DB.Where("user_id = ?", userID).First(&cfg)

	if result.Error != nil {
		// Create
		cfg = model.TerminalConfig{
			UserID:   userID,
			Host:     input.Host,
			Port:     input.Port,
			Username: input.Username,
			Password: input.Password,
		}
		if err := dbpkg.DB.Create(&cfg).Error; err != nil {
			response.InternalError(c, "failed to save config")
			return
		}
	} else {
		// Update
		updates := map[string]interface{}{
			"host":     input.Host,
			"port":     input.Port,
			"username": input.Username,
		}
		if input.Password != "" {
			updates["password"] = input.Password
		}
		if err := dbpkg.DB.Model(&cfg).Updates(updates).Error; err != nil {
			response.InternalError(c, "failed to save config")
			return
		}
	}

	response.Success(c, gin.H{"message": "terminal config saved"})
}
