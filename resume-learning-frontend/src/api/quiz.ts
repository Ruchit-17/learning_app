import axios from "axios";

const API = "http://localhost:8080";

export const getQuiz = (chapterId: number, userId: string) =>
  axios.get(`${API}/chapters/${chapterId}/quiz?userId=${userId}`);

export const submitAnswer = (data: {
  userId: string;
  chapterId: string;
  questionId: number;
  optionId: number;
  questionIndex: number;
}) =>
  axios.post(`${API}/quiz/answer`, data);