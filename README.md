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

---

## 🛠️ Commands Reference

### Master Script (`./dev.sh`)

| Command | Description |
|---------|-------------|
| `./dev.sh` | Start both backend and frontend |
| `./dev.sh seed` | Start with fresh seeded database |
| `./dev.sh backend` | Start only backend |
| `./dev.sh frontend` | Start only frontend |
| `./dev.sh build` | Build both projects |
| `./dev.sh install` | Install all dependencies |
| `./dev.sh status` | Check running services |
| `./dev.sh stop` | Stop all services |
| `./dev.sh reset` | Delete database |

### Backend Script (`resume-learning-backend/run.sh`)

| Command | Description |
|---------|-------------|
| `./run.sh` | Start server |
| `./run.sh seed` | Start with database seeding |
| `./run.sh build` | Build binary |
| `./run.sh db-info` | Show database stats |
| `./run.sh reset` | Delete database |

### Frontend Script (`resume-learning-frontend/run.sh`)

| Command | Description |
|---------|-------------|
| `./run.sh` | Start dev server |
| `./run.sh build` | Production build |
| `./run.sh preview` | Preview prod build |
| `./run.sh lint` | Run ESLint |

---

## 📡 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/login` | Create/login user |
| GET | `/chapters?userId=` | Get all chapters with progress |
| POST | `/progress` | Save video progress |
| GET | `/chapters/:id/quiz?userId=` | Get quiz questions |
| POST | `/quiz/answer` | Submit quiz answer |

---

## 🗃️ Database Schema

```sql
users          (id TEXT PRIMARY KEY)
chapters       (id, title, video_url)
progress       (user_id, chapter_id, screen, video_timestamp, quiz_index)
questions      (id, chapter_id, question)
options        (id, question_id, text, is_correct)
quiz_progress  (user_id, chapter_id, current_question)
user_answers   (user_id, question_id, option_id)
resume         (user_id, chapter_id, screen, video_timestamp)
```

---

## ⚠️ Known Issues

### Backend

| Severity | Issue | Location |
|----------|-------|----------|
| 🟠 Medium | No validation when `userId` is empty in `GetChapters` | `handlers/chapter.go:11` |
| 🟠 Medium | Missing `rows.Close()` and error checks | `handlers/chapter.go` |
| 🟠 Medium | No validation on `chapterId` or `userId` in quiz endpoints | `handlers/quiz.go` |
| 🟠 Medium | `SubmitAnswer` doesn't validate if question/option exist | `handlers/quiz_submit.go` |
| 🟡 Low | Inconsistent error response format across handlers | Multiple files |
| 🟡 Low | Raw `err.Error()` exposed to clients (security risk) | `handlers/quiz.go` |
| 🟡 Low | No authentication - any userId works | All handlers |
| 🟡 Low | CORS hardcoded to `localhost:5173` | `main.go:27` |
| 🟡 Low | Hardcoded port `8080` | `main.go:39` |

### Frontend

| Severity | Issue | Location |
|----------|-------|----------|
| 🟠 Medium | Hardcoded chapter IDs `[1, 2, 3]` | `App.tsx:27` |
| 🟠 Medium | No error handling for login failure | `login.tsx:16` |
| 🟠 Medium | API baseURL hardcoded to `localhost:8080` | `api/api.ts:4` |
| 🟡 Low | Console.log statements left in production code | `api/api.ts` |
| 🟡 Low | `onKeyPress` is deprecated (use `onKeyDown`) | `login.tsx:46` |

### Database

| Severity | Issue | Location |
|----------|-------|----------|
| 🟡 Low | No foreign key constraints defined | `db/db.go` |
| 🟡 Low | `is_correct` field never used for scoring | `options` table |

---

## 🔧 Development Notes

### First Time Setup
```bash
./dev.sh install    # Install dependencies
./dev.sh seed       # Create DB and seed data
```

### Reset Everything
```bash
./dev.sh stop       # Stop any running services
./dev.sh reset      # Delete database
./dev.sh seed       # Recreate with fresh data
```

### Check Database
```bash
cd resume-learning-backend
./run.sh db-info    # Shows table counts
sqlite3 app.db ".schema"  # View full schema
```

---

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
