package handlers

import (
	"net/http"
	"resume-learnin/db"

	"github.com/gin-gonic/gin"
)

func GetChapters(c *gin.Context) {
	userId := c.Query("userId")

	rows, err := db.DB.Query(`
		SELECT c.id, c.title, c.video_url,
		       p.screen, p.video_timestamp, p.quiz_index
		FROM chapters c
		LEFT JOIN progress p
		ON c.id = p.chapter_id AND p.user_id = ?
	`, userId)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
		return
	}

	var result []gin.H

	for rows.Next() {
		var id int
		var title, video string
		var screen *string
		var ts, quiz *int

		rows.Scan(&id, &title, &video, &screen, &ts, &quiz)

		result = append(result, gin.H{
			"id":    id,
			"title": title,
			"video": video,
			"resume": gin.H{
				"screen":         screen,
				"videoTimestamp": ts,
				"quizIndex":      quiz,
			},
		})
	}

	c.JSON(http.StatusOK, result)
}
