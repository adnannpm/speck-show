package api

import (
	"net/http"
	"spek/internal/checker"

	"github.com/gin-gonic/gin"
)

func (s *Server) GetDataChecker(c *gin.Context) {
	spec, err := checker.Spek()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	data := []*checker.SpecData{spec}
	c.JSON(http.StatusOK, data)
}