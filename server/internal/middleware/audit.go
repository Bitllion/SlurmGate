package middleware

import (
	"bytes"
	"io"
	"time"

	"slurm-web/server/internal/model"

	dbpkg "slurm-web/server/internal/repository"

	"github.com/gin-gonic/gin"
)

// AuditResponseWriter wraps gin.ResponseWriter to capture body
type AuditResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *AuditResponseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// Audit logs user actions
func Audit(action, resource string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Capture request body
		var reqBody []byte
		if c.Request.Body != nil {
			reqBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBody))
		}

		writer := &AuditResponseWriter{body: bytes.NewBuffer(nil), ResponseWriter: c.Writer}
		c.Writer = writer
		c.Next()

		userID := GetUserID(c)
		username := GetUsername(c)
		if userID == 0 {
			return
		}

		detail := map[string]interface{}{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"request_ip": c.ClientIP(),
		}
		if len(reqBody) > 0 && len(reqBody) < 4096 {
			detail["request_body"] = string(reqBody)
		}

		log := &model.AuditLog{
			UserID:    userID,
			Username:  username,
			Action:    action,
			Resource:  resource,
			IPAddress: c.ClientIP(),
			CreatedAt: time.Now().UnixMilli(),
		}
		log.SetDetail(detail)
		dbpkg.DB.Create(log)
	}
}
