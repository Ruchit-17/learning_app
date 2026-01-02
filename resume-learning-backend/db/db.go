package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init() {
	var err error
	DB, err = sql.Open("sqlite3", "./app.db")
	if err != nil {
		panic(err)
	}

	createTables()
}

func createTables() {
	queries := []string{
		// Users
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY
		);`,

		// Chapters
		`CREATE TABLE IF NOT EXISTS chapters (
			id INTEGER PRIMARY KEY,
			title TEXT,
			video_url TEXT
		);`,

		// Progress (with unique constraint for ON CONFLICT to work)
		`CREATE TABLE IF NOT EXISTS progress (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT,
			chapter_id INTEGER,
			screen TEXT,
			video_timestamp INTEGER,
			quiz_index INTEGER,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, chapter_id)
		);`,

		// Questions
		`CREATE TABLE IF NOT EXISTS questions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			chapter_id INTEGER,
			question TEXT
		);`,

		// Options
		`CREATE TABLE IF NOT EXISTS options (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			question_id INTEGER,
			text TEXT,
			is_correct BOOLEAN DEFAULT 0
		);`,

		// Quiz Progress (tracks current question index per user per chapter)
		`CREATE TABLE IF NOT EXISTS quiz_progress (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT,
			chapter_id INTEGER,
			current_question INTEGER DEFAULT 0,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, chapter_id)
		);`,

		// User Answers (stores user's selected answers)
		`CREATE TABLE IF NOT EXISTS user_answers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT,
			question_id INTEGER,
			option_id INTEGER,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, question_id)
		);`,

		// Resume (tracks where user should resume in each chapter)
		`CREATE TABLE IF NOT EXISTS resume (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT,
			chapter_id INTEGER,
			screen TEXT,
			video_timestamp INTEGER DEFAULT 0,
			last_updated DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, chapter_id)
		);`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			panic(err)
		}
	}
}
