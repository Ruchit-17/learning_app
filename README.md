# Resume Learning App

A full-stack learning management application with video chapters and quizzes. Built with **Go (Gin)** backend and **React (Vite + TypeScript)** frontend.

## 🚀 Quick Start

```bash
# Clone and navigate to project
cd /learning_app

# Install all dependencies
./dev.sh install

# Start both services with seeded data (first time)
./dev.sh seed

# Normal development (after first run)
./dev.sh
```

**Services:**
- 🌐 **Frontend**: http://localhost:5173
- 🔧 **Backend**: http://localhost:8080

Press `Ctrl+C` to stop both services.

---

## 📁 Project Structure

```
learning_app/
├── dev.sh                           # Master script (runs both)
├── resume-learning-backend/
│   ├── run.sh                       # Backend script
│   ├── main.go                      # Entry point
│   ├── db/db.go                     # Database init & schema
│   ├── handlers/                    # API handlers
│   │   ├── auth.go                  # Login
│   │   ├── chapter.go               # Get chapters
│   │   ├── progress.go              # Save progress
│   │   ├── quiz.go                  # Get quiz
│   │   └── quiz_submit.go           # Submit answers
│   ├── seed_questions.go            # Seed data
│   └── app.db                       # SQLite database
│
└── resume-learning-frontend/
    ├── run.sh                       # Frontend script
    ├── src/
    │   ├── App.tsx                  # Main app router
    │   ├── api/                     # API calls
    │   ├── pages/                   # Page components
    │   │   ├── login.tsx
    │   │   ├── home.tsx
    │   │   ├── player.tsx
    │   │   └── Quiz.tsx
    │   └── types/                   # TypeScript types
    └── package.json
```

## 📋 Tech Stack

**Backend:**
- Go 1.21+
- Gin (HTTP framework)
- SQLite3
- go-playground/validator

**Frontend:**
- React 19
- Vite 7
- TypeScript 5.9
- TailwindCSS 4
- Axios
- Lucide Icons

---

## 📝 License

MIT
