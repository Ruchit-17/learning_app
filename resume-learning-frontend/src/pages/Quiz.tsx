import { useEffect, useState } from "react";
import { getQuiz, submitAnswer } from "../api/quiz";

interface Option {
  id: number;
  text: string;
}

interface Question {
  id: number;
  question: string;
  options: Option[];
}

interface Props {
  chapterId: number;
  userId: string;
  onExit: () => void;
}

export default function Quiz({ chapterId, userId, onExit }: Props) {
  const [questions, setQuestions] = useState<Question[]>([]);
  const [current, setCurrent] = useState<number>(0);
  const [selected, setSelected] = useState<number | null>(null);
  const [userAnswers, setUserAnswers] = useState<Record<number, number>>({});
  const [loading, setLoading] = useState(true);
  const [isComplete, setIsComplete] = useState(false);

  useEffect(() => {
    loadQuiz();
  }, [chapterId, userId]);

  const loadQuiz = () => {
    setLoading(true);
    getQuiz(chapterId, userId)
      .then((res) => {
        const questionsData = res.data.questions || [];
        const currentIndex = res.data.currentIndex ?? 0;
        const answers = res.data.userAnswers || {};
        const complete = res.data.isComplete || false;

        setQuestions(questionsData);
        setCurrent(currentIndex >= questionsData.length ? 0 : currentIndex);
        setUserAnswers(answers);
        setIsComplete(complete);
        setLoading(false);
      })
      .catch((err) => {
        console.error("Error loading quiz:", err);
        setLoading(false);
      });
  };

  // Pre-fill selected answer when changing questions
  useEffect(() => {
    if (questions.length > 0 && current < questions.length) {
      const questionId = questions[current]?.id;
      if (questionId) {
        setSelected(userAnswers[questionId] || null);
      }
    }
  }, [current, questions, userAnswers]);

  if (loading) {
    return <div className="text-center mt-20">Loading quiz...</div>;
  }

  if (questions.length === 0) {
    return (
      <div className="text-center mt-20">
        <p className="text-gray-600 mb-4">No questions available for this quiz.</p>
        <button
          onClick={onExit}
          className="px-6 py-2 bg-indigo-600 text-white rounded-lg hover:bg-indigo-700"
        >
          Go Back
        </button>
      </div>
    );
  }

  // Show completion screen
  if (isComplete || current >= questions.length) {
    return (
      <div className="max-w-3xl mx-auto mt-10 bg-white shadow-lg rounded-xl p-8 text-center">
        <h2 className="text-2xl font-semibold mb-4">Quiz Complete! 🎉</h2>
        <p className="text-gray-600 mb-6">You've answered all the questions.</p>
        <div className="flex gap-4 justify-center">
          <button
            onClick={onExit}
            className="px-6 py-2 bg-gray-200 text-gray-800 rounded-lg hover:bg-gray-300"
          >
            Back to Home
          </button>
          <button
            onClick={() => {
              setCurrent(0);
              setIsComplete(false);
              loadQuiz();
            }}
            className="px-6 py-2 bg-indigo-600 text-white rounded-lg hover:bg-indigo-700"
          >
            Retake Quiz
          </button>
        </div>
      </div>
    );
  }

  const question = questions[current];

  if (!question) {
    return <div className="text-center mt-20">Error loading question...</div>;
  }

  const submit = async () => {
    if (selected === null) return;

    try {
      await submitAnswer({
        userId,
        chapterId: chapterId.toString(),
        questionId: question.id,
        optionId: selected,
        questionIndex: current,
      });

      // Update local state
      setUserAnswers(prev => ({
        ...prev,
        [question.id]: selected
      }));

      setSelected(null);

      if (current + 1 < questions.length) {
        setCurrent((prev) => prev + 1);
      } else {
        setIsComplete(true);
      }
    } catch (error) {
      console.error("Submit error:", error);
      alert("Failed to save answer. Please try again.");
    }
  };

  const goBack = () => {
    if (current > 0) {
      setCurrent(prev => prev - 1);
    } else {
      onExit();
    }
  };

  return (
    <div className="max-w-3xl mx-auto mt-10 bg-white shadow-lg rounded-xl p-8">
      <div className="text-sm text-gray-500 mb-3">
        Question {current + 1} of {questions.length}
      </div>

      <h2 className="text-2xl font-semibold mb-6">
        {question.question}
      </h2>

      <div className="space-y-3">
        {question.options?.map((opt) => (
          <button
            key={opt.id}
            onClick={() => setSelected(opt.id)}
            className={`w-full text-left px-4 py-3 rounded-lg border transition
              ${
                selected === opt.id
                  ? "bg-indigo-100 border-indigo-500"
                  : "border-gray-300 hover:bg-gray-50"
              }`}
          >
            {opt.text}
          </button>
        ))}
      </div>

      <div className="mt-6 flex justify-between items-center">
        <button
          onClick={goBack}
          className="text-sm text-gray-500 hover:underline"
        >
          ← Back
        </button>

        <button
          onClick={submit}
          disabled={selected === null}
          className="px-6 py-2 bg-indigo-600 text-white rounded-lg hover:bg-indigo-700 disabled:opacity-50"
        >
          {current + 1 < questions.length ? "Next" : "Finish"}
        </button>
      </div>
    </div>
  );
}