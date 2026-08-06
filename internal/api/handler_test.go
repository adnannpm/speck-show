package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetDataChecker(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	server := &Server{Router: router}
	router.GET("/api/speck-checker/scan", server.GetDataChecker)

	req, _ := http.NewRequest("GET", "/api/speck-checker/scan", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.Code)
	}

	var result []map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	if err != nil {
		t.Fatalf("expected JSON array response, got error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected array length 1, got %d", len(result))
	}
}
