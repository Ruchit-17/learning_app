package handlers

import (
	"database/sql"
	"net/http"
	"sort"

	"resume-learnin/db"

	"github.com/gin-gonic/gin"
)

func GetQuiz(c *gin.Context) {
	chapterID := c.Param("id")
	userID := c.Query("userId")

	// Get quiz progress
	var currentIndex int
	var hasStarted bool
	err := db.DB.QueryRow(`
		SELECT current_question
		FROM quiz_progress
		WHERE user_id = ? AND chapter_id = ?
	`, userID, chapterID).Scan(&currentIndex)

	if err == sql.ErrNoRows {
		currentIndex = 0
		hasStarted = false
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	} else {
		hasStarted = true
	}

	// Fetch questions + options
	rows, err := db.DB.Query(`
		SELECT q.id, q.question, o.id, o.text
		FROM questions q
		JOIN options o ON q.id = o.question_id
		WHERE q.chapter_id = ?
		ORDER BY q.id, o.id
	`, chapterID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type Option struct {
		ID   int    `json:"id"`
		Text string `json:"text"`
	}

	type Question struct {
		ID       int      `json:"id"`
		Question string   `json:"question"`
		Options  []Option `json:"options"`
	}

	questionMap := make(map[int]*Question)
	questionIDs := []int{}

	for rows.Next() {
		var qID, oID int
		var qText, oText string

		if err := rows.Scan(&qID, &qText, &oID, &oText); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		if _, exists := questionMap[qID]; !exists {
			questionMap[qID] = &Question{
				ID:       qID,
				Question: qText,
				Options:  []Option{},
			}
			questionIDs = append(questionIDs, qID)
		}

		questionMap[qID].Options = append(
			questionMap[qID].Options,
			Option{ID: oID, Text: oText},
		)
	}

	// Sort questions by ID to maintain order
	sort.Ints(questionIDs)
	var questions []Question
	for _, id := range questionIDs {
		questions = append(questions, *questionMap[id])
	}

	// Get user's previous answers
	answerRows, err := db.DB.Query(`
		SELECT question_id, option_id
		FROM user_answers
		WHERE user_id = ? AND question_id IN (
			SELECT id FROM questions WHERE chapter_id = ?
		)
	`, userID, chapterID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer answerRows.Close()

	userAnswers := make(map[int]int)
	for answerRows.Next() {
		var qID, oID int
		if err := answerRows.Scan(&qID, &oID); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		userAnswers[qID] = oID
	}

	// Check if quiz is complete
	isComplete := currentIndex >= len(questions)

	c.JSON(http.StatusOK, gin.H{
		"currentIndex":   currentIndex,
		"hasStarted":     hasStarted,
		"isComplete":     isComplete,
		"questions":      questions,
		"userAnswers":    userAnswers,
		"totalQuestions": len(questions),
	})
}
