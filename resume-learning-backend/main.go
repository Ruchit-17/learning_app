package main

import (
	"flag"
	"resume-learnin/db"
	"resume-learnin/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Add flag to control seeding
	seedDB := flag.Bool("seed", false, "Seed the database with initial data")
	flag.Parse()

	db.Init()

	// Seed database if flag is passed
	if *seedDB {
		seedData(db.DB)
	}

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
	}))

	r.POST("/login", handlers.Login)
	r.GET("/chapters", handlers.GetChapters)
	r.POST("/progress", handlers.SaveProgress)
	r.GET("/chapters/:id/quiz", handlers.GetQuiz)
	r.POST("/quiz/answer", handlers.SubmitAnswer)

	r.Run(":8080")
}
