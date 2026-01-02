import axios from "axios";

const api = axios.create({
  baseURL: "http://localhost:8080",
});

export const login = (userId: string) => {
  console.log("Sending login request with:", { userId });
  return api.post("/login", { userId })
    .then(res => {
      console.log("Login response:", res);
      return res;
    })
    .catch(err => {
      console.error("Login error:", err.response?.data);
      throw err;
    });
};

export const getChapters = (userId: string) =>
  api.get(`/chapters?userId=${userId}`);

export const saveProgress = (data: {
  userId: string;
  chapterId: number;
  screen: string;
  videoTimestamp?: number;
}) => api.post("/progress", data);