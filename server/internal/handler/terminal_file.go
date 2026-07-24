package handler

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"path"
	"strconv"
	"time"

	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/model"
	dbpkg "slurm-web/server/internal/repository"
	"slurm-web/server/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// connectSFTP loads user's terminal config, connects via SSH, and returns an SFTP client
func connectSFTP(userID uint64) (*sftp.Client, *ssh.Client, error) {
	var cfg model.TerminalConfig
	if err := dbpkg.DB.Where("user_id = ?", userID).First(&cfg).Error; err != nil {
		return nil, nil, fmt.Errorf("no terminal config found")
	}
	if cfg.Host == "" || cfg.Username == "" {
		return nil, nil, fmt.Errorf("terminal config incomplete")
	}

	authMethods := []ssh.AuthMethod{}
	if cfg.Password != "" {
		authMethods = append(authMethods, ssh.Password(cfg.Password))
	}
	authMethods = append(authMethods, ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		answers := make([]string, len(questions))
		for i := range questions {
			answers[i] = cfg.Password
		}
		return answers, nil
	}))

	sshConfig := &ssh.ClientConfig{
		User:            cfg.Username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	sshClient, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		return nil, nil, err
	}

	sftpClient, err := sftp.NewClient(sshClient)
	if err != nil {
		sshClient.Close()
		return nil, nil, err
	}

	return sftpClient, sshClient, nil
}

// TermFileInfo mirrors FileInfo for terminal file responses
type TermFileInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	IsDir   bool   `json:"is_dir"`
	ModTime string `json:"mod_time"`
	Mode    string `json:"mode"`
}

// resolveSFTPPath converts relative paths to absolute using remote cwd
func resolveSFTPPath(client *sftp.Client, p string) string {
	if p == "" || p == "." {
		wd, err := client.Getwd()
		if err != nil {
			return "/"
		}
		return wd
	}
	if !path.IsAbs(p) {
		wd, err := client.Getwd()
		if err != nil {
			return p
		}
		return path.Join(wd, p)
	}
	return p
}

// TermFileList lists files on the remote server via SFTP
func TermFileList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	dirPath := c.Query("path")

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	// Resolve relative path (e.g. "." or "subdir") to absolute
	dirPath = resolveSFTPPath(sftpClient, dirPath)

	entries, err := sftpClient.ReadDir(dirPath)
	if err != nil {
		response.InternalError(c, "failed to read directory: "+err.Error())
		return
	}

	var files []TermFileInfo
	for _, e := range entries {
		files = append(files, TermFileInfo{
			Name:    e.Name(),
			Path:    path.Join(dirPath, e.Name()),
			Size:    e.Size(),
			IsDir:   e.IsDir(),
			ModTime: e.ModTime().Format("2006-01-02 15:04:05"),
			Mode:    e.Mode().String(),
		})
	}
	response.Success(c, gin.H{
		"files": files,
		"path":  dirPath,
	})
}

// TermFileRead reads file content from remote via SFTP
func TermFileRead(c *gin.Context) {
	userID := middleware.GetUserID(c)
	filePath := c.Query("path")
	if filePath == "" {
		response.BadRequest(c, "path is required")
		return
	}

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	filePath = resolveSFTPPath(sftpClient, filePath)

	info, err := sftpClient.Stat(filePath)
	if err != nil || info.IsDir() {
		response.NotFound(c, "file not found")
		return
	}
	if info.Size() > 2*1024*1024 {
		response.BadRequest(c, "file too large to preview (max 2MB)")
		return
	}

	f, err := sftpClient.Open(filePath)
	if err != nil {
		response.InternalError(c, "failed to open file: "+err.Error())
		return
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		response.InternalError(c, "failed to read file: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"content": string(content),
		"size":    info.Size(),
	})
}

// TermFileWrite writes content to remote via SFTP
func TermFileWrite(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		Path    string `json:"path" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	reqPath := resolveSFTPPath(sftpClient, req.Path)

	f, err := sftpClient.Create(reqPath)
	if err != nil {
		response.InternalError(c, "failed to create file: "+err.Error())
		return
	}
	defer f.Close()

	if _, err := f.Write([]byte(req.Content)); err != nil {
		response.InternalError(c, "failed to write file: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "file saved"})
}

// TermFileUpload uploads a file to remote via SFTP
func TermFileUpload(c *gin.Context) {
	userID := middleware.GetUserID(c)
	destDir := c.PostForm("path")
	if destDir == "" {
		destDir = "."
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "no file uploaded")
		return
	}
	defer file.Close()

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	destDir = resolveSFTPPath(sftpClient, destDir)
	destPath := path.Join(destDir, header.Filename)

	// Ensure destination directory exists
	sftpClient.MkdirAll(destDir)

	f, err := sftpClient.Create(destPath)
	if err != nil {
		response.InternalError(c, "failed to create file: "+err.Error())
		return
	}
	defer f.Close()

	if _, err := io.Copy(f, file); err != nil {
		response.InternalError(c, "failed to write file: "+err.Error())
		return
	}

	log.Printf("Terminal file upload: %s → %s", header.Filename, destPath)
	response.Success(c, gin.H{"message": "file uploaded"})
}

// TermFileDownload streams a file from remote via SFTP
func TermFileDownload(c *gin.Context) {
	userID := middleware.GetUserID(c)
	filePath := c.Query("path")
	if filePath == "" {
		response.BadRequest(c, "path is required")
		return
	}

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	filePath = resolveSFTPPath(sftpClient, filePath)

	info, err := sftpClient.Stat(filePath)
	if err != nil || info.IsDir() {
		response.NotFound(c, "file not found")
		return
	}

	f, err := sftpClient.Open(filePath)
	if err != nil {
		response.InternalError(c, "failed to open file: "+err.Error())
		return
	}
	defer f.Close()

	fileName := path.Base(filePath)
	c.DataFromReader(http.StatusOK, info.Size(), "application/octet-stream", f, map[string]string{
		"Content-Disposition": fmt.Sprintf(`attachment; filename="%s"`, fileName),
	})
}

// TermFileDelete deletes a file or directory on remote via SFTP
func TermFileDelete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		Path string `json:"path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	reqPath := resolveSFTPPath(sftpClient, req.Path)

	info, err := sftpClient.Stat(reqPath)
	if err != nil {
		response.NotFound(c, "path not found")
		return
	}

	if info.IsDir() {
		if err := removeDirRecursive(sftpClient, reqPath); err != nil {
			response.InternalError(c, "failed to delete directory: "+err.Error())
			return
		}
	} else {
		if err := sftpClient.Remove(req.Path); err != nil {
			response.InternalError(c, "failed to delete file: "+err.Error())
			return
		}
	}

	log.Printf("Terminal file deleted: %s", req.Path)
	response.Success(c, gin.H{"message": "deleted"})
}

func removeDirRecursive(client *sftp.Client, dirPath string) error {
	entries, err := client.ReadDir(dirPath)
	if err != nil {
		return err
	}
	for _, e := range entries {
		fullPath := path.Join(dirPath, e.Name())
		if e.IsDir() {
			if err := removeDirRecursive(client, fullPath); err != nil {
				return err
			}
		} else {
			if err := client.Remove(fullPath); err != nil {
				return err
			}
		}
	}
	return client.RemoveDirectory(dirPath)
}

// TermFileRename renames a file/directory on remote via SFTP
func TermFileRename(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		OldPath string `json:"old_path" binding:"required"`
		NewPath string `json:"new_path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	oldPath := resolveSFTPPath(sftpClient, req.OldPath)
	newPath := resolveSFTPPath(sftpClient, req.NewPath)

	if err := sftpClient.Rename(oldPath, newPath); err != nil {
		response.InternalError(c, "failed to rename: "+err.Error())
		return
	}

	log.Printf("Terminal file renamed: %s → %s", req.OldPath, req.NewPath)
	response.Success(c, gin.H{"message": "renamed"})
}

// TermFileMkdir creates a directory on remote via SFTP
func TermFileMkdir(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		Path string `json:"path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input")
		return
	}

	sftpClient, sshClient, err := connectSFTP(userID)
	if err != nil {
		response.InternalError(c, "SFTP connection failed: "+err.Error())
		return
	}
	defer sftpClient.Close()
	defer sshClient.Close()

	reqPath := resolveSFTPPath(sftpClient, req.Path)

	if err := sftpClient.MkdirAll(reqPath); err != nil {
		response.InternalError(c, "failed to create directory: "+err.Error())
		return
	}

	log.Printf("Terminal directory created: %s", req.Path)
	response.Success(c, gin.H{"message": "directory created"})
}
