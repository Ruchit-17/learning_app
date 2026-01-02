import { useEffect, useRef, useState } from "react";
import { saveProgress } from "../api/api";
import type { Chapter } from "../types";
import { ArrowLeft, LogOut } from "lucide-react";
import Quiz from "./Quiz";

interface Props {
  chapter: Chapter;
  userId: string;
  quizStatus: string;
  onBack: () => void;
  onQuizExit: () => void;
  onLogout: () => void;
}

export default function Player({ chapter, userId, quizStatus, onBack, onQuizExit, onLogout }: Props) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [showQuiz, setShowQuiz] = useState(false);

  useEffect(() => {
    if (videoRef.current && chapter.resume?.videoTimestamp) {
      videoRef.current.currentTime = chapter.resume.videoTimestamp;
    }
  }, [chapter]);

  useEffect(() => {
    const interval = setInterval(() => {
      if (videoRef.current) {
        saveProgress({
          userId,
          chapterId: chapter.id,
          screen: "video",
          videoTimestamp: Math.floor(videoRef.current.currentTime),
        });
      }
    }, 5000);

    return () => clearInterval(interval);
  }, [chapter, userId]);

  let quizButtonText = "Take Quiz";
  let quizButtonStyle = "bg-indigo-600 hover:bg-indigo-700";
  
  if (quizStatus === "in_progress") {
    quizButtonText = "Continue Quiz";
    quizButtonStyle = "bg-green-600 hover:bg-green-700";
  } else if (quizStatus === "completed") {
    quizButtonText = "Retake Quiz";
    quizButtonStyle = "bg-gray-600 hover:bg-gray-700";
  }

  if (showQuiz) {
    return (
      <Quiz
        chapterId={chapter.id}
        userId={userId}
        onExit={() => {
          setShowQuiz(false);
          onQuizExit();
        }}
      />
    );
  }

  return (
    <div className="min-h-screen bg-gray-900">
      <div className="max-w-7xl mx-auto px-4 py-6">
        <div className="flex justify-between items-center mb-6">
          <button
            onClick={onBack}
            className="flex items-center gap-2 text-white hover:text-indigo-400 transition"
          >
            <ArrowLeft className="w-5 h-5" />
            <span className="font-medium">Back to Chapters</span>
          </button>

          <button
            onClick={onLogout}
            className="flex items-center gap-2 px-4 py-2 bg-red-500 text-white rounded-lg hover:bg-red-600 transition"
          >
            <LogOut className="w-4 h-4" />
            Logout
          </button>
        </div>

        <div className="bg-black rounded-xl overflow-hidden shadow-2xl">
          <video
            ref={videoRef}
            className="w-full aspect-video"
            controls
          >
            <source src={chapter.video} type="video/mp4" />
          </video>
        </div>

        <div className="mt-6 flex justify-center">
          <button
            onClick={() => setShowQuiz(true)}
            className={`px-6 py-3 text-white rounded-lg transition ${quizButtonStyle}`}
          >
            {quizButtonText}
          </button>
        </div>
      </div>
    </div>
  );
}