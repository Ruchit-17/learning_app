package handlers

import (
	"net/http"
	"resume-learnin/db"
	"resume-learnin/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type ProgressRequest struct {
	UserID         string `json:"userId" validate:"required"`
	ChapterID      int    `json:"chapterId" validate:"required"`
	Screen         string `json:"screen" validate:"required,oneof=video"`
	VideoTimestamp int    `json:"videoTimestamp" validate:"gte=0"`
}

func SaveProgress(c *gin.Context) {
	var req ProgressRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "INVALID_BODY", "Invalid request body")
		return
	}

	if req.UserID == "" {
		utils.RespondError(c, http.StatusBadRequest, "MISSING_USER", "User ID is required")
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed"})
		return
	}

	_, err := db.DB.Exec(`
		INSERT INTO progress (user_id, chapter_id, screen, video_timestamp)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, chapter_id)
		DO UPDATE SET
		  video_timestamp = excluded.video_timestamp,
		  screen = excluded.screen
	`, req.UserID, req.ChapterID, req.Screen, req.VideoTimestamp)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not save progress",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}
