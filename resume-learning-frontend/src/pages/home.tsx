import { useEffect, useState } from "react";
import { getChapters } from "../api/api";
import type { Chapter } from "../types";
import { Clock, Video, LogOut } from "lucide-react";

interface Props {
  userId: string;
  quizStatuses: Record<number, string>;
  onOpenChapter: (chapter: Chapter) => void;
  onOpenQuiz: (chapter: Chapter) => void;
  onLogout: () => void;
}

export default function Home({ userId, quizStatuses, onOpenChapter, onOpenQuiz, onLogout }: Props) {
  const [chapters, setChapters] = useState<Chapter[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    getChapters(userId).then(res => {
      setChapters(res.data);
      setIsLoading(false);
    });
  }, [userId]);

  const formatTime = (seconds: number | null) => {
    if (!seconds) return "0:00";
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, "0")}`;
  };

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-center">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600 mb-4" />
          <p className="text-gray-600">Loading chapters...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="max-w-6xl mx-auto px-4 py-8">
        <div className="flex justify-between items-center mb-6">
          <h1 className="text-3xl font-bold">My Learning</h1>
          <button
            onClick={onLogout}
            className="flex items-center gap-2 px-4 py-2 bg-red-500 text-white rounded-lg hover:bg-red-600 transition"
          >
            <LogOut className="w-4 h-4" />
            Logout
          </button>
        </div>

        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
          {chapters.map((chapter) => {
            const hasStarted = Boolean(chapter.resume);
            const quizStatus = quizStatuses[chapter.id] || "not_started";
            
            let quizButtonText = "Take Quiz";
            if (quizStatus === "in_progress") {
              quizButtonText = "Continue Quiz";
            } else if (quizStatus === "completed") {
              quizButtonText = "Retake Quiz";
            }

            return (
              <div
                key={chapter.id}
                className="bg-white rounded-xl shadow-md hover:shadow-xl transition"
              >
                <div className="aspect-video bg-gradient-to-br from-indigo-500 to-purple-600 relative">
                  <div className="absolute inset-0 flex items-center justify-center">
                    <Video className="w-8 h-8 text-white" />
                  </div>

                  {hasStarted && (
                    <div className="absolute top-3 right-3 bg-green-500 text-white text-xs px-2 py-1 rounded">
                      In Progress
                    </div>
                  )}
                </div>

                <div className="p-6 space-y-4">
                  <h3 className="text-lg font-semibold">{chapter.title}</h3>

                  {hasStarted && (
                    <div className="text-sm text-gray-500 flex items-center gap-2">
                      <Clock className="w-4 h-4" />
                      Resume at {formatTime(chapter.resume?.videoTimestamp)}
                    </div>
                  )}

                  <div className="flex gap-2">
                    <button
                      onClick={() => onOpenChapter(chapter)}
                      className="flex-1 bg-indigo-600 text-white py-2 rounded-lg hover:bg-indigo-700"
                    >
                      {hasStarted ? "Continue Video" : "Start Video"}
                    </button>

                    <button
                      onClick={() => onOpenQuiz(chapter)}
                      className="flex-1 bg-gray-200 text-gray-800 py-2 rounded-lg hover:bg-gray-300"
                    >
                      {quizButtonText}
                    </button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}