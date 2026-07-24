package handler

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/pkg/response"
	"slurm-web/server/internal/pkg/slurm"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	slurmClient *slurm.Client
}

func NewJobHandler(sc *slurm.Client) *JobHandler {
	return &JobHandler{slurmClient: sc}
}

// ListJobs
func (h *JobHandler) ListJobs(c *gin.Context) {
	username := middleware.GetUsername(c)
	role := middleware.GetRole(c)
	queryUser := username
	if role == "admin" {
		queryUser = c.Query("user") // admin can query any user
	}
	jobs, err := h.slurmClient.ListJobs(queryUser)
	if err != nil {
		response.InternalError(c, "failed to list jobs: "+err.Error())
		return
	}
	// Simple pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	total := int64(len(jobs))
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(jobs) {
		start = len(jobs)
	}
	if end > len(jobs) {
		end = len(jobs)
	}
	response.Page(c, jobs[start:end], total, page, pageSize)
}

// SubmitJob
func (h *JobHandler) SubmitJob(c *gin.Context) {
	username := middleware.GetUsername(c)
	// Accept JSON with script_content and options
	var req struct {
		ScriptContent string `json:"script_content" binding:"required"`
		Partition     string `json:"partition"`
		Nodes         int    `json:"nodes"`
		CPU           int    `json:"cpu"`
		Memory        string `json:"memory"`
		Walltime      string `json:"walltime"`
		GPU           int    `json:"gpu"`
		JobName       string `json:"job_name"`
		OutputPath    string `json:"output_path"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input: "+err.Error())
		return
	}
	// Write script to temp file
	tmpFile, err := os.CreateTemp("", "slurm-job-*.sh")
	if err != nil {
		response.InternalError(c, "failed to create temp file")
		return
	}
	defer os.Remove(tmpFile.Name())

	// Build script with SBATCH directives
	script := "#!/bin/bash\n"
	if req.Partition != "" {
		script += fmt.Sprintf("#SBATCH -p %s\n", req.Partition)
	}
	if req.JobName != "" {
		script += fmt.Sprintf("#SBATCH -J %s\n", req.JobName)
	}
	if req.Nodes > 0 {
		script += fmt.Sprintf("#SBATCH -N %d\n", req.Nodes)
	}
	if req.CPU > 0 {
		script += fmt.Sprintf("#SBATCH -c %d\n", req.CPU)
	}
	if req.Memory != "" {
		script += fmt.Sprintf("#SBATCH --mem=%s\n", req.Memory)
	}
	if req.Walltime != "" {
		script += fmt.Sprintf("#SBATCH -t %s\n", req.Walltime)
	}
	if req.GPU > 0 {
		script += fmt.Sprintf("#SBATCH --gres=gpu:%d\n", req.GPU)
	}
	if req.OutputPath != "" {
		script += fmt.Sprintf("#SBATCH -o %s\n", req.OutputPath)
	} else {
		script += fmt.Sprintf("#SBATCH -o /home/%s/slurm-%%j.out\n", username)
	}
	script += "\n" + req.ScriptContent
	if _, err := tmpFile.WriteString(script); err != nil {
		response.InternalError(c, "failed to write script")
		return
	}
	tmpFile.Close()

	jobID, err := h.slurmClient.SubmitJob(tmpFile.Name())
	if err != nil {
		response.InternalError(c, "failed to submit job: "+err.Error())
		return
	}
	response.Success(c, gin.H{"job_id": jobID, "message": "job submitted successfully"})
}

// GetJobDetail
func (h *JobHandler) GetJobDetail(c *gin.Context) {
	jobID := c.Param("id")
	detail, err := h.slurmClient.GetJobDetail(jobID)
	if err != nil {
		response.InternalError(c, "failed to get job detail: "+err.Error())
		return
	}
	// Get output file tail
	outputPath := detail["StdOut"]
	if outputPath == "" {
		outputPath = detail["STDOUT"]
	}
	var outputTail string
	if outputPath != "" {
		out, _ := exec.Command("tail", "-100", outputPath).Output()
		outputTail = string(out)
	}

	response.Success(c, gin.H{
		"detail":      detail,
		"output_tail": outputTail,
	})
}

// GetJobOutput
func (h *JobHandler) GetJobOutput(c *gin.Context) {
	jobID := c.Param("id")
	detail, err := h.slurmClient.GetJobDetail(jobID)
	if err != nil {
		response.InternalError(c, "failed to get job: "+err.Error())
		return
	}
	outputPath := detail["StdOut"]
	if outputPath == "" {
		outputPath = detail["STDOUT"]
	}
	if outputPath == "" {
		response.NotFound(c, "output file not found")
		return
	}
	out, err := os.ReadFile(outputPath)
	if err != nil {
		response.InternalError(c, "failed to read output: "+err.Error())
		return
	}
	response.Success(c, gin.H{"content": string(out)})
}

// CancelJob
func (h *JobHandler) CancelJob(c *gin.Context) {
	jobID := c.Param("id")
	if err := h.slurmClient.CancelJob(jobID); err != nil {
		response.InternalError(c, "failed to cancel job: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "job cancelled"})
}

// BatchOp
func (h *JobHandler) BatchOp(c *gin.Context) {
	var req struct {
		Action string   `json:"action" binding:"required"` // cancel, hold, release
		JobIDs []string `json:"job_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	var lastErr error
	for _, jid := range req.JobIDs {
		switch req.Action {
		case "cancel":
			lastErr = h.slurmClient.CancelJob(jid)
		case "hold":
			lastErr = h.slurmClient.HoldJob(jid)
		case "release":
			lastErr = h.slurmClient.ReleaseJob(jid)
		default:
			response.BadRequest(c, "unknown action: "+req.Action)
			return
		}
	}
	if lastErr != nil {
		response.InternalError(c, "some operations failed: "+lastErr.Error())
		return
	}
	response.Success(c, gin.H{"message": "batch operation completed"})
}
