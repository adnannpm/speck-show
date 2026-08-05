package api

import (
	"net/http"
	"spek/internal/checker"

	"github.com/gin-gonic/gin"
)

func (s *Server) GetDataChecker(c *gin.Context) {
	data, err := checker.Spek()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}