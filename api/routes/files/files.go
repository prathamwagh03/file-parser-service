package files

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"file-parser-service/api/middleware"
	"file-parser-service/internal/model"
	utils "file-parser-service/internal/utility"

	"file-parser-service/internal/queue"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Repository interface {
	CreateFile(context.Context, string, string) (model.File, error)
	GetFile(context.Context, string) (model.File, error)
	ListFiles(context.Context) ([]model.File, error)
	ListFileData(context.Context, string, int, int) ([]model.FileData, error)
	MarkFailed(context.Context, string) error
}

type Handler struct {
	repository Repository
	queue      queue.Queue
	uploadDir  string
}

func NewHandler(repository Repository, queue queue.Queue, uploadDir string) *Handler {
	return &Handler{repository: repository, queue: queue, uploadDir: uploadDir}
}

func (h *Handler) RegisterFilesRoute(router *gin.RouterGroup) {
	router.POST("/upload", middleware.ValidateCSVUpload(), h.Upload)
	router.GET("", h.List)
	router.GET("/:fileId", middleware.ValidateUUIDv4("fileId"), h.GetByFileID)
	router.GET("/:fileId/progress", middleware.ValidateUUIDv4("fileId"), h.Progress)
	router.GET("/:fileId/data", middleware.ValidateUUIDv4("fileId"), h.Data)
}

func (h *Handler) Upload(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file form field is required"})
		return
	}
	fileID := uuid.NewString()
	if err := os.MkdirAll(h.uploadDir, 0o750); err != nil {
		slog.ErrorContext(c.Request.Context(), "create upload directory", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to store uploaded file"})
		return
	}
	storedPath := filepath.Join(h.uploadDir, fileID+".csv")
	destination, err := os.OpenFile(storedPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "create uploaded file", "file_id", fileID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to store uploaded file"})
		return
	}
	source, err := header.Open()
	if err != nil {
		_ = destination.Close()
		_ = os.Remove(storedPath)
		c.JSON(http.StatusBadRequest, gin.H{"error": "unable to read uploaded file"})
		return
	}
	written, copyErr := io.Copy(destination, io.LimitReader(source, middleware.MaxUploadSize+1))
	closeSourceErr := source.Close()
	closeDestinationErr := destination.Close()
	if copyErr != nil || closeSourceErr != nil || closeDestinationErr != nil || written > middleware.MaxUploadSize {
		_ = os.Remove(storedPath)
		slog.ErrorContext(c.Request.Context(), "persist uploaded file", "file_id", fileID, "error", errors.Join(copyErr, closeSourceErr, closeDestinationErr))
		c.JSON(http.StatusBadRequest, gin.H{"error": "unable to store uploaded file"})
		return
	}

	fileName := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	file, err := h.repository.CreateFile(c.Request.Context(), fileID, fileName)
	if err != nil {
		_ = os.Remove(storedPath)
		slog.ErrorContext(c.Request.Context(), "create uploaded file record", "file_id", fileID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create file record"})
		return
	}
	if err := h.queue.EnqueueFile(c.Request.Context(), file.ID); err != nil {
		if markErr := h.repository.MarkFailed(c.Request.Context(), file.ID); markErr != nil {
			slog.ErrorContext(c.Request.Context(), "mark unqueued file failed", "file_id", file.ID, "error", markErr)
		}
		slog.ErrorContext(c.Request.Context(), "enqueue uploaded file", "file_id", file.ID, "error", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "file was stored but could not be queued"})
		return
	}

	slog.InfoContext(c.Request.Context(), "file uploaded", "file_id", file.ID, "file_name", fileName)
	c.JSON(http.StatusAccepted, gin.H{"id": file.ID})
}

func (h *Handler) List(c *gin.Context) {
	files, err := h.repository.ListFiles(c.Request.Context())
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "list uploaded files", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to list files"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"files": files})
}

func (h *Handler) GetByFileID(c *gin.Context) {
	file, err := h.getFile(c)
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, file)
}

func (h *Handler) Progress(c *gin.Context) {
	file, err := h.getFile(c)
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":                file.ID,
		"processing_status": file.ProcessingStatus,
		"progress":          file.Progress,
	})
}

func (h *Handler) Data(c *gin.Context) {
	fileID := c.Param("fileId")
	if _, err := h.repository.GetFile(c.Request.Context(), fileID); err != nil {
		h.writeFileError(c, err)
		return
	}
	limit, offset, err := utils.Pagination(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	data, err := h.repository.ListFileData(c.Request.Context(), fileID, limit, offset)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "fetch processed file rows", "file_id", fileID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to fetch processed rows"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"file_id": fileID, "data": data, "limit": limit, "offset": offset})
}

func (h *Handler) getFile(c *gin.Context) (model.File, error) {
	file, err := h.repository.GetFile(c.Request.Context(), c.Param("fileId"))
	if err != nil {
		h.writeFileError(c, err)
		return model.File{}, err
	}
	return file, nil
}

func (h *Handler) writeFileError(c *gin.Context, err error) {
	if errors.Is(err, model.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	slog.ErrorContext(c.Request.Context(), "fetch file", "file_id", c.Param("fileId"), "error", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to fetch file"})
}
