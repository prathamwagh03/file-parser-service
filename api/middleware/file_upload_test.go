package middleware

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidateCSVUpload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		filename   string
		content    string
		wantStatus int
	}{
		{name: "valid csv", filename: "records.csv", content: "name,age\nAda,36\n", wantStatus: http.StatusNoContent},
		{name: "wrong extension", filename: "records.txt", content: "name,age\nAda,36\n", wantStatus: http.StatusBadRequest},
		{name: "malformed csv", filename: "records.csv", content: `"unterminated`, wantStatus: http.StatusBadRequest},
		{name: "empty header", filename: "records.csv", content: "\n", wantStatus: http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)
			part, err := writer.CreateFormFile("file", test.filename)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write([]byte(test.content)); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}

			router := gin.New()
			router.POST("/upload", ValidateCSVUpload(), func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})
			request := httptest.NewRequest(http.MethodPost, "/upload", body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", test.wantStatus, response.Code, response.Body.String())
			}
		})
	}
}
