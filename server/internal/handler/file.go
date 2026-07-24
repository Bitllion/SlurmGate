package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	fileRoot string
}

func NewFileHandler(root string) *FileHandler {
	return &FileHandler{fileRoot: root}
}

// getUserHome returns the user's home directory path
func (h *FileHandler) getUserHome(c *gin.Context) string {
	username := middleware.GetUsername(c)
	return filepath.Join(h.fileRoot, username)
}

// resolvePath resolves a relative path within the user's home, preventing traversal
func (h *FileHandler) resolvePath(home, subPath string) (string, error) {
	full := filepath.Clean(filepath.Join(home, subPath))
	if !strings.HasPrefix(full, home) {
		return "", fmt.Errorf("access denied")
	}
	return full, nil
}

// FileInfo reponds to a file/dir entry
type FileInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	IsDir   bool   `json:"is_dir"`
	ModTime string `json:"mod_time"`
	Mode    string `json:"mode"`
}

// ListFiles
func (h *FileHandler) ListFiles(c *gin.Context) {
	home := h.getUserHome(c)
	subPath := c.Query("path")
	targetPath, err := h.resolvePath(home, subPath)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	// Ensure home dir exists
	if _, err := os.Stat(home); os.IsNotExist(err) {
		os.MkdirAll(home, 0755)
	}
	entries, err := os.ReadDir(targetPath)
	if err != nil {
		response.InternalError(c, "failed to read directory: "+err.Error())
		return
	}
	var files []FileInfo
	for _, e := range entries {
		info, _ := e.Info()
		relPath := strings.TrimPrefix(filepath.Join(targetPath, e.Name()), home)
		files = append(files, FileInfo{
			Name:    e.Name(),
			Path:    "/" + strings.TrimPrefix(relPath, "/"),
			Size:    info.Size(),
			IsDir:   e.IsDir(),
			ModTime: info.ModTime().Format("2006-01-02 15:04:05"),
			Mode:    info.Mode().String(),
		})
	}
	response.Success(c, gin.H{
		"files": files,
		"path":  "/" + strings.TrimPrefix(strings.TrimPrefix(targetPath, home), "/"),
	})
}

// UploadFile
func (h *FileHandler) UploadFile(c *gin.Context) {
	home := h.getUserHome(c)
	subPath := c.PostForm("path")
	targetDir, err := h.resolvePath(home, subPath)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	os.MkdirAll(targetDir, 0755)
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "no file uploaded")
		return
	}
	destPath := filepath.Join(targetDir, file.Filename)
	// Check within home
	rel, _ := filepath.Rel(home, destPath)
	if strings.HasPrefix(rel, "..") {
		response.Forbidden(c, "access denied")
		return
	}
	if err := c.SaveUploadedFile(file, destPath); err != nil {
		response.InternalError(c, "failed to save file: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "file uploaded"})
}

// DownloadFile
func (h *FileHandler) DownloadFile(c *gin.Context) {
	home := h.getUserHome(c)
	subPath := c.Query("path")
	targetPath, err := h.resolvePath(home, subPath)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		response.NotFound(c, "file not found")
		return
	}
	c.File(targetPath)
}

// DeleteFile
func (h *FileHandler) DeleteFile(c *gin.Context) {
	home := h.getUserHome(c)
	var req struct {
		Path string `json:"path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	targetPath, err := h.resolvePath(home, req.Path)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	if err := os.RemoveAll(targetPath); err != nil {
		response.InternalError(c, "failed to delete: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "deleted"})
}

// RenameFile
func (h *FileHandler) RenameFile(c *gin.Context) {
	home := h.getUserHome(c)
	var req struct {
		OldPath string `json:"old_path" binding:"required"`
		NewPath string `json:"new_path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	oldPath, err := h.resolvePath(home, req.OldPath)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	newPath, err := h.resolvePath(home, req.NewPath)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		response.InternalError(c, "failed to rename: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "renamed"})
}

// Mkdir
func (h *FileHandler) Mkdir(c *gin.Context) {
	home := h.getUserHome(c)
	var req struct {
		Path string `json:"path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	targetPath, err := h.resolvePath(home, req.Path)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	if err := os.MkdirAll(targetPath, 0755); err != nil {
		response.InternalError(c, "failed to create directory: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "directory created"})
}

// ReadFile
func (h *FileHandler) ReadFile(c *gin.Context) {
	home := h.getUserHome(c)
	subPath := c.Query("path")
	targetPath, err := h.resolvePath(home, subPath)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		response.NotFound(c, "file not found")
		return
	}
	// Limit preview to 1MB
	if info.Size() > 1*1024*1024 {
		response.BadRequest(c, "file too large to preview")
		return
	}
	content, err := os.ReadFile(targetPath)
	if err != nil {
		response.InternalError(c, "failed to read file: "+err.Error())
		return
	}
	response.Success(c, gin.H{"content": string(content), "size": info.Size()})
}

// WriteFile
func (h *FileHandler) WriteFile(c *gin.Context) {
	home := h.getUserHome(c)
	var req struct {
		Path    string `json:"path" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}
	targetPath, err := h.resolvePath(home, req.Path)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	dir := filepath.Dir(targetPath)
	os.MkdirAll(dir, 0755)
	if err := os.WriteFile(targetPath, []byte(req.Content), 0644); err != nil {
		response.InternalError(c, "failed to write file: "+err.Error())
		return
	}
	response.Success(c, gin.H{"message": "file saved"})
}

// streamFile streams file content for download
func (h *FileHandler) streamFile(c *gin.Context) {
	home := h.getUserHome(c)
	subPath := c.Query("path")
	targetPath, err := h.resolvePath(home, subPath)
	if err != nil {
		response.Forbidden(c, err.Error())
		return
	}
	file, err := os.Open(targetPath)
	if err != nil {
		response.NotFound(c, "file not found")
		return
	}
	defer file.Close()
	info, _ := file.Stat()
	c.DataFromReader(http.StatusOK, info.Size(), "application/octet-stream", file, map[string]string{
		"Content-Disposition": fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(targetPath)),
	})
}

// ServeDownload is exportable download handler
func (h *FileHandler) ServeDownload(c *gin.Context) {
	h.streamFile(c)
}
