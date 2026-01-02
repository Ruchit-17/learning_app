package handlers

import (
	"resume-learnin/db"

	"github.com/gin-gonic/gin"
)

func SubmitAnswer(c *gin.Context) {
	var req struct {
		UserID        string `json:"userId"`
		ChapterID     string `json:"chapterId"`
		QuestionID    int    `json:"questionId"`
		OptionID      int    `json:"optionId"`
		QuestionIndex int    `json:"questionIndex"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		c.JSON(500, gin.H{"error": "Transaction error"})
		return
	}
	defer tx.Rollback()

	// Save or update answer
	_, err = tx.Exec(`
		INSERT OR REPLACE INTO user_answers (user_id, question_id, option_id, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`, req.UserID, req.QuestionID, req.OptionID)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to save answer: " + err.Error()})
		return
	}

	// Update quiz progress
	_, err = tx.Exec(`
		INSERT OR REPLACE INTO quiz_progress (user_id, chapter_id, current_question, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`, req.UserID, req.ChapterID, req.QuestionIndex+1)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to update progress: " + err.Error()})
		return
	}

	// Update resume table to show "Continue Quiz"
	_, err = tx.Exec(`
		INSERT OR REPLACE INTO resume (user_id, chapter_id, screen, video_timestamp, last_updated)
		VALUES (?, ?, 'quiz', 0, CURRENT_TIMESTAMP)
	`, req.UserID, req.ChapterID)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to update resume: " + err.Error()})
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		c.JSON(500, gin.H{"error": "Failed to commit"})
		return
	}

	c.JSON(200, gin.H{"status": "saved"})
}
