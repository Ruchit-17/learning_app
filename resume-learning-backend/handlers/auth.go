package handlers

import (
	"net/http"
	"resume-learnin/db"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req struct {
		UserID string `json:"userId"`
	}

	// First bind the JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Then check if userId is empty
	if req.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	_, err := db.DB.Exec(`INSERT OR IGNORE INTO users (id) VALUES (?)`, req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"userId": req.UserID})
}
