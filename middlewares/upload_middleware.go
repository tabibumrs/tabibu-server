package middlewares

import (
	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
)

// Middleware to check if the file size is exceeds config.MaxUploadSize
func CheckFileSize(cfg config.StorageConfig) pine.Middleware {
	return func(next pine.Handler) pine.Handler {
		return func(c *pine.Ctx) error {
			if cfg.MaxUploadSize == 0 {
				return next(c)
			}
			_, file, err := c.FormFile("file")
			if err != nil {
				return next(c)
			}
			// Check if the file size is exceeds config.MaxUploadSize
			if file.Size > int64(cfg.MaxUploadSize) {
				logger.Error("upload: file size exceeds the limit")
				return apierr.Error(c, apierr.CodeFileTooLarge)
			}
			return next(c)
		}
	}
}
