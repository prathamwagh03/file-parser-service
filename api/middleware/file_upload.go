package middleware

import (
	"encoding/csv"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const MaxUploadSize = 10 << 20

func ValidateCSVUpload() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadSize)
		if err := c.Request.ParseMultipartForm(1 << 20); err != nil {
			status := http.StatusBadRequest
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				status = http.StatusRequestEntityTooLarge
			}
			c.AbortWithStatusJSON(status, gin.H{"error": "invalid multipart upload"})
			return
		}
		if c.Request.MultipartForm != nil {
			defer c.Request.MultipartForm.RemoveAll()
		}

		files := c.Request.MultipartForm.File["file"]
		if len(files) != 1 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "exactly one file field is required"})
			return
		}
		header := files[0]
		if header.Size > MaxUploadSize || !strings.EqualFold(filepath.Ext(header.Filename), ".csv") {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "only CSV files up to 10 MiB are accepted"})
			return
		}
		if err := validateCSVHeader(header); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.Set("uploadFileHeader", header)
		c.Next()
	}
}

func validateCSVHeader(header *multipart.FileHeader) error {
	file, err := header.Open()
	if err != nil {
		return errors.New("unable to read uploaded file")
	}
	defer file.Close()

	reader := csv.NewReader(io.LimitReader(file, MaxUploadSize))
	reader.FieldsPerRecord = -1
	headerRow, err := reader.Read()
	if err != nil || len(headerRow) == 0 {
		return errors.New("file must contain a valid CSV header")
	}
	for _, field := range headerRow {
		if !utf8.ValidString(field) || strings.TrimSpace(strings.TrimPrefix(field, "\ufeff")) == "" {
			return errors.New("CSV headers must be valid non-empty UTF-8 text")
		}
	}
	return nil
}
