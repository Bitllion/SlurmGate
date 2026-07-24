package router

import (
	"time"

	"slurm-web/server/internal/config"
	"slurm-web/server/internal/handler"
	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/pkg/jwt"
	"slurm-web/server/internal/pkg/slurm"

	"github.com/gin-gonic/gin"
)

func Setup(cfg *config.Config) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// Init components
	jwtManager := jwt.NewManager(cfg.JWT.Secret,
		parseDuration(cfg.JWT.AccessExpire, 2*3600),
		parseDuration(cfg.JWT.RefreshExpire, 7*24*3600),
	)
	slurmClient := slurm.NewClient(cfg.Slurm.BinPath)

	loginLimiter := middleware.NewRateLimiter(cfg.RateLimit.Login)
	normalLimiter := middleware.NewRateLimiter(cfg.RateLimit.Normal)

	// Handlers
	authH := handler.NewAuthHandler(jwtManager)
	dashH := handler.NewDashboardHandler(slurmClient)
	jobH := handler.NewJobHandler(slurmClient)
	tmplH := handler.NewTemplateHandler()
	fileH := handler.NewFileHandler(cfg.File.Root)
	termH := handler.NewTerminalHandler()
	adminH := handler.NewAdminHandler(slurmClient)

	// API v1
	v1 := r.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/login", middleware.LoginLimit(loginLimiter), authH.Login)
			auth.POST("/register", middleware.LoginLimit(loginLimiter), authH.Register)
			auth.POST("/refresh", authH.Refresh)
		}

		// Authenticated routes
		protected := v1.Group("")
		protected.Use(middleware.Auth(jwtManager), middleware.NormalLimit(normalLimiter))
		{
			// Auth / User
			protected.POST("/auth/logout", authH.Logout)
			protected.GET("/user/profile", authH.GetProfile)
			protected.PUT("/user/profile", middleware.Audit("update_profile", "user"), authH.UpdateProfile)
			protected.PUT("/user/password", middleware.Audit("change_password", "user"), authH.ChangePassword)
			protected.PUT("/user/ssh-key", middleware.Audit("update_ssh_key", "user"), authH.UpdateSSHKey)

			// Dashboard
			protected.GET("/dashboard/overview", dashH.GetOverview)
			protected.GET("/dashboard/nodes", dashH.GetNodes)
			protected.GET("/dashboard/nodes/:name", dashH.GetNodeDetail)
			protected.GET("/dashboard/partitions", dashH.GetPartitions)
			protected.GET("/dashboard/trends", dashH.GetTrends)

			// Jobs
			protected.GET("/jobs", jobH.ListJobs)
			protected.POST("/jobs", middleware.Audit("submit_job", "job"), jobH.SubmitJob)
			protected.GET("/jobs/:id", jobH.GetJobDetail)
			protected.DELETE("/jobs/:id", middleware.Audit("cancel_job", "job"), jobH.CancelJob)
			protected.POST("/jobs/batch", middleware.Audit("batch_job", "job"), jobH.BatchOp)
			protected.GET("/jobs/:id/output", jobH.GetJobOutput)

			// Job Templates
			protected.GET("/job-templates", tmplH.List)
			protected.POST("/job-templates", tmplH.Create)
			protected.PUT("/job-templates/:id", tmplH.Update)
			protected.DELETE("/job-templates/:id", tmplH.Delete)

			// Files
			protected.GET("/files/list", fileH.ListFiles)
			protected.POST("/files/upload", middleware.Audit("upload_file", "file"), fileH.UploadFile)
			protected.GET("/files/download", middleware.Audit("download_file", "file"), fileH.ServeDownload)
			protected.DELETE("/files/delete", middleware.Audit("delete_file", "file"), fileH.DeleteFile)
			protected.PUT("/files/rename", middleware.Audit("rename_file", "file"), fileH.RenameFile)
			protected.POST("/files/mkdir", middleware.Audit("mkdir", "file"), fileH.Mkdir)
			protected.GET("/files/read", fileH.ReadFile)
			protected.PUT("/files/write", middleware.Audit("write_file", "file"), fileH.WriteFile)

			// Terminal WebSocket
			protected.GET("/terminal/ws", termH.HandleWS)
			// Terminal config
			protected.GET("/user/terminal-config", handler.GetTerminalConfig)
			protected.PUT("/user/terminal-config", handler.SaveTerminalConfig)
			// Terminal file operations (SFTP to remote host)
			protected.GET("/terminal-files/list", handler.TermFileList)
			protected.GET("/terminal-files/read", handler.TermFileRead)
			protected.PUT("/terminal-files/write", handler.TermFileWrite)
			protected.POST("/terminal-files/upload", handler.TermFileUpload)
			protected.GET("/terminal-files/download", handler.TermFileDownload)
			protected.DELETE("/terminal-files/delete", handler.TermFileDelete)
			protected.PUT("/terminal-files/rename", handler.TermFileRename)
			protected.POST("/terminal-files/mkdir", handler.TermFileMkdir)

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminOnly())
			{
				admin.GET("/users", adminH.ListUsers)
				admin.PUT("/users/:id", middleware.Audit("update_user", "admin"), adminH.UpdateUser)
				admin.PUT("/users/:id/status", middleware.Audit("update_user_status", "admin"), adminH.UpdateUserStatus)
				admin.POST("/nodes/:name/drain", middleware.Audit("drain_node", "admin"), adminH.DrainNode)
				admin.POST("/nodes/:name/resume", middleware.Audit("resume_node", "admin"), adminH.ResumeNode)
				admin.GET("/audit-logs", adminH.AuditLogs)
			}
		}
	}
	// Serve frontend static files
	r.Static("/assets", "../web/dist/assets")
	r.StaticFile("/vite.svg", "../web/dist/vite.svg")
	r.NoRoute(func(c *gin.Context) {
		c.File("../web/dist/index.html")
	})

	return r
}

func parseDuration(s string, defaultSec int64) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return time.Duration(defaultSec) * time.Second
	}
	return d
}
