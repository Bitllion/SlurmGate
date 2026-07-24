package handler

import (
	"regexp"
	"time"

	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/model"
	"slurm-web/server/internal/pkg/jwt"
	"slurm-web/server/internal/pkg/response"
	dbpkg "slurm-web/server/internal/repository"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	jwtManager *jwt.Manager
}

func NewAuthHandler(jm *jwt.Manager) *AuthHandler {
	return &AuthHandler{jwtManager: jm}
}

type RegisterReq struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginReq struct {
	Account  string `json:"account" binding:"required"` // username or email
	Password string `json:"password" binding:"required"`
	Remember bool   `json:"remember"`
}

// Register godoc
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input: "+err.Error())
		return
	}
	// Validate username
	if len(req.Username) < 3 || len(req.Username) > 32 {
		response.BadRequest(c, "username must be 3-32 characters")
		return
	}
	if ok, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, req.Username); !ok {
		response.BadRequest(c, "username can only contain letters, numbers and underscore")
		return
	}
	// Validate password
	if len(req.Password) < 8 {
		response.BadRequest(c, "password must be at least 8 characters")
		return
	}
	hasUpper, _ := regexp.MatchString(`[A-Z]`, req.Password)
	hasLower, _ := regexp.MatchString(`[a-z]`, req.Password)
	hasDigit, _ := regexp.MatchString(`[0-9]`, req.Password)
	if !hasUpper || !hasLower || !hasDigit {
		response.BadRequest(c, "password must contain uppercase, lowercase and digit")
		return
	}
	// Validate email
	emailRe := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRe.MatchString(req.Email) {
		response.BadRequest(c, "invalid email format")
		return
	}
	// Check uniqueness
	var existing model.User
	if dbpkg.DB.Where("username = ? OR email = ?", req.Username, req.Email).First(&existing).Error == nil {
		response.BadRequest(c, "username or email already exists")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.InternalError(c, "failed to hash password")
		return
	}
	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         "user",
		Status:       "pending",
	}
	if err := dbpkg.DB.Create(user).Error; err != nil {
		response.InternalError(c, "failed to create user")
		return
	}
	response.Success(c, gin.H{"message": "registration submitted, pending approval"})
}

// Login godoc
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	var user model.User
	if err := dbpkg.DB.Where("username = ? OR email = ?", req.Account, req.Account).First(&user).Error; err != nil {
		response.Unauthorized(c, "invalid credentials")
		return
	}
	// Check lockout
	if user.LockUntil != nil {
		if time.Now().UnixMilli() < *user.LockUntil {
			response.Unauthorized(c, "account locked, try again later")
			return
		}
		// Clear lock
		user.LoginFailCount = 0
		user.LockUntil = nil
		dbpkg.DB.Save(&user)
	}
	// Check status
	if user.Status == "pending" {
		response.Unauthorized(c, "account pending approval")
		return
	}
	if user.Status == "inactive" {
		response.Unauthorized(c, "account has been disabled")
		return
	}
	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		user.LoginFailCount++
		if user.LoginFailCount >= 5 {
			lockUntil := time.Now().Add(15 * time.Minute).UnixMilli()
			user.LockUntil = &lockUntil
		}
		dbpkg.DB.Save(&user)
		response.Unauthorized(c, "invalid credentials")
		return
	}
	// Reset fail count
	if user.LoginFailCount > 0 {
		user.LoginFailCount = 0
		user.LockUntil = nil
	}
	now := time.Now()
	user.LastLoginAt = &now
	dbpkg.DB.Save(&user)
	// Generate tokens
	accessToken, err := h.jwtManager.GenerateAccessToken(user.ID, user.Username, user.Role)
	if err != nil {
		response.InternalError(c, "failed to generate token")
		return
	}
	refreshToken, err := h.jwtManager.GenerateRefreshToken(user.ID, user.Username, user.Role, req.Remember)
	if err != nil {
		response.InternalError(c, "failed to generate token")
		return
	}
	response.Success(c, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role,
		},
	})
}

// Refresh token
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	newToken, claims, err := h.jwtManager.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		response.Unauthorized(c, "invalid refresh token")
		return
	}
	response.Success(c, gin.H{
		"access_token": newToken,
		"user_id":      claims.UserID,
		"username":     claims.Username,
		"role":         claims.Role,
	})
}

// Logout (client-side token removal — stateless, just return success)
func (h *AuthHandler) Logout(c *gin.Context) {
	response.Success(c, gin.H{"message": "logged out"})
}

// Profile
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var user model.User
	if err := dbpkg.DB.First(&user, userID).Error; err != nil {
		response.NotFound(c, "user not found")
		return
	}
	response.Success(c, gin.H{
		"id":            user.ID,
		"username":      user.Username,
		"email":         user.Email,
		"role":          user.Role,
		"status":        user.Status,
		"ssh_public_key": user.SSHPublicKey,
		"quota_disk_mb": user.QuotaDiskMB,
		"quota_jobs":    user.QuotaJobs,
		"last_login_at": user.LastLoginAt,
		"created_at":    user.CreatedAt,
	})
}

// UpdateProfile
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		Email *string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	var user model.User
	if err := dbpkg.DB.First(&user, userID).Error; err != nil {
		response.NotFound(c, "user not found")
		return
	}
	if req.Email != nil && *req.Email != "" {
		emailRe := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRe.MatchString(*req.Email) {
			response.BadRequest(c, "invalid email format")
			return
		}
		// Check uniqueness
		var dup model.User
		if dbpkg.DB.Where("email = ? AND id != ?", *req.Email, userID).First(&dup).Error == nil {
			response.BadRequest(c, "email already in use")
			return
		}
		user.Email = *req.Email
	}
	dbpkg.DB.Save(&user)
	response.Success(c, gin.H{"message": "profile updated"})
}

// ChangePassword
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	var user model.User
	if err := dbpkg.DB.First(&user, userID).Error; err != nil {
		response.NotFound(c, "user not found")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		response.BadRequest(c, "old password is incorrect")
		return
	}
	if len(req.NewPassword) < 8 {
		response.BadRequest(c, "password must be at least 8 characters")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.InternalError(c, "failed to hash password")
		return
	}
	user.PasswordHash = string(hash)
	dbpkg.DB.Save(&user)
	response.Success(c, gin.H{"message": "password changed"})
}

// UpdateSSHKey
func (h *AuthHandler) UpdateSSHKey(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		SSHPublicKey string `json:"ssh_public_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	var user model.User
	if err := dbpkg.DB.First(&user, userID).Error; err != nil {
		response.NotFound(c, "user not found")
		return
	}
	user.SSHPublicKey = req.SSHPublicKey
	dbpkg.DB.Save(&user)
	response.Success(c, gin.H{"message": "SSH key updated"})
}
