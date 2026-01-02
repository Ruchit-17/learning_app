import { useState, useEffect } from "react";

import Quiz from "./pages/Quiz";
import type { Chapter } from "./types";
import Login from "./pages/login";
import Player from "./pages/player";
import Home from "./pages/home";
import { getQuiz } from "./api/quiz";

export default function App() {
  const [userId, setUserId] = useState<string | null>(
    localStorage.getItem("userId")
  );

  const [activeChapter, setActiveChapter] = useState<Chapter | null>(null);
  const [showQuiz, setShowQuiz] = useState(false);
  const [quizStatuses, setQuizStatuses] = useState<Record<number, string>>({});

  // Load quiz statuses for all chapters when user logs in
  useEffect(() => {
    if (userId) {
      loadAllQuizStatuses();
    }
  }, [userId]);

  const loadAllQuizStatuses = async () => {
    const chapterIds = [1, 2, 3];
    const statuses: Record<number, string> = {};

    for (const chapterId of chapterIds) {
      try {
        const res = await getQuiz(chapterId, userId!);
        const { currentIndex, totalQuestions, isComplete } = res.data;

        if (isComplete || currentIndex >= totalQuestions) {
          statuses[chapterId] = "completed";
        } else if (currentIndex > 0) {
          statuses[chapterId] = "in_progress";
        } else {
          statuses[chapterId] = "not_started";
        }
      } catch (error) {
        statuses[chapterId] = "not_started";
      }
    }

    setQuizStatuses(statuses);
  };

  const handleLogout = () => {
    localStorage.removeItem("userId");
    setUserId(null);
    setActiveChapter(null);
    setShowQuiz(false);
    setQuizStatuses({});
  };

  if (!userId) {
    return <Login onLogin={setUserId} />;
  }

  // SHOW QUIZ
  if (showQuiz && activeChapter) {
    return (
      <Quiz
        chapterId={activeChapter.id}
        userId={userId}
        onExit={() => {
          setShowQuiz(false);
          loadAllQuizStatuses();
        }}
      />
    );
  }

  // SHOW VIDEO PLAYER
  if (activeChapter) {
    return (
      <Player
        chapter={activeChapter}
        userId={userId}
        quizStatus={quizStatuses[activeChapter.id] || "not_started"}
        onBack={() => setActiveChapter(null)}
        onQuizExit={loadAllQuizStatuses}
        onLogout={handleLogout}
      />
    );
  }

  // HOME
  return (
    <Home
      userId={userId}
      quizStatuses={quizStatuses}
      onOpenChapter={(chapter) => {
        setActiveChapter(chapter);
      }}
      onOpenQuiz={(chapter) => {
        setActiveChapter(chapter);
        setShowQuiz(true);
      }}
      onLogout={handleLogout}
    />
  );
}