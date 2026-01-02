package main

import (
	"database/sql"
	"log"
)

func seedData(database *sql.DB) {
	log.Println("🌱 Starting database seeding...")

	// Clear existing data
	log.Println("Clearing existing data...")
	database.Exec("DELETE FROM options")
	database.Exec("DELETE FROM questions")
	database.Exec("DELETE FROM chapters")

	// Seed Chapters
	seedChapters(database)

	// Seed Questions
	seedQuestions(database)

	log.Println("✅ Database seeding complete!")
}

func seedChapters(database *sql.DB) {
	log.Println("📚 Seeding chapters...")

	chapters := []struct {
		id       int
		title    string
		videoURL string
	}{
		{1, "HTML Basics", "http://commondatastorage.googleapis.com/gtv-videos-bucket/sample/BigBuckBunny.mp4"},
		{2, "CSS Fundamentals", "http://commondatastorage.googleapis.com/gtv-videos-bucket/sample/ElephantsDream.mp4"},
		{3, "JavaScript Essentials", "http://commondatastorage.googleapis.com/gtv-videos-bucket/sample/ForBiggerBlazes.mp4"},
	}

	for _, ch := range chapters {
		_, err := database.Exec(
			"INSERT INTO chapters (id, title, video_url) VALUES (?, ?, ?)",
			ch.id, ch.title, ch.videoURL,
		)
		if err != nil {
			log.Printf("❌ Error inserting chapter %s: %v", ch.title, err)
		} else {
			log.Printf("✅ Seeded chapter: %s", ch.title)
		}
	}
}

func seedQuestions(database *sql.DB) {
	log.Println("❓ Seeding questions...")

	// Chapter 1: HTML Basics
	chapter1Questions := []struct {
		question string
		options  []struct {
			text      string
			isCorrect bool
		}
	}{
		{
			question: "What does HTML stand for?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"Hyper Text Markup Language", true},
				{"High Tech Modern Language", false},
				{"Home Tool Markup Language", false},
				{"Hyperlinks and Text Markup Language", false},
			},
		},
		{
			question: "Which HTML tag is used to create a hyperlink?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"<link>", false},
				{"<a>", true},
				{"<href>", false},
				{"<url>", false},
			},
		},
		{
			question: "What is the correct HTML element for the largest heading?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"<heading>", false},
				{"<h6>", false},
				{"<h1>", true},
				{"<head>", false},
			},
		},
	}

	insertQuestionsForChapter(database, 1, chapter1Questions)

	// Chapter 2: CSS Fundamentals
	chapter2Questions := []struct {
		question string
		options  []struct {
			text      string
			isCorrect bool
		}
	}{
		{
			question: "What does CSS stand for?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"Creative Style Sheets", false},
				{"Cascading Style Sheets", true},
				{"Computer Style Sheets", false},
				{"Colorful Style Sheets", false},
			},
		},
		{
			question: "Which property is used to change the background color?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"color", false},
				{"bgcolor", false},
				{"background-color", true},
				{"bg-color", false},
			},
		},
		{
			question: "How do you select an element with id 'header'?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{".header", false},
				{"#header", true},
				{"*header", false},
				{"header", false},
			},
		},
	}

	insertQuestionsForChapter(database, 2, chapter2Questions)

	// Chapter 3: JavaScript Essentials
	chapter3Questions := []struct {
		question string
		options  []struct {
			text      string
			isCorrect bool
		}
	}{
		{
			question: "Which keyword is used to declare a variable in JavaScript?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"var", true},
				{"variable", false},
				{"v", false},
				{"dim", false},
			},
		},
		{
			question: "How do you write 'Hello World' in an alert box?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"msg('Hello World')", false},
				{"alert('Hello World')", true},
				{"alertBox('Hello World')", false},
				{"msgBox('Hello World')", false},
			},
		},
		{
			question: "Which operator is used to assign a value to a variable?",
			options: []struct {
				text      string
				isCorrect bool
			}{
				{"*", false},
				{"=", true},
				{"-", false},
				{"x", false},
			},
		},
	}

	insertQuestionsForChapter(database, 3, chapter3Questions)
}

func insertQuestionsForChapter(database *sql.DB, chapterID int, questions []struct {
	question string
	options  []struct {
		text      string
		isCorrect bool
	}
}) {
	for _, q := range questions {
		result, err := database.Exec(
			"INSERT INTO questions (chapter_id, question) VALUES (?, ?)",
			chapterID, q.question,
		)
		if err != nil {
			log.Printf("❌ Error inserting question: %v", err)
			continue
		}

		questionID, _ := result.LastInsertId()

		for _, opt := range q.options {
			_, err := database.Exec(
				"INSERT INTO options (question_id, text, is_correct) VALUES (?, ?, ?)",
				questionID, opt.text, opt.isCorrect,
			)
			if err != nil {
				log.Printf("❌ Error inserting option: %v", err)
			}
		}
	}

	log.Printf("✅ Seeded %d questions for chapter %d", len(questions), chapterID)
}
