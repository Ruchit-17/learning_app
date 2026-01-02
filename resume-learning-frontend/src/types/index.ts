export interface ResumeState {
  screen: string | null;
  videoTimestamp: number | null;
  quizIndex: number | null;
}

export interface Chapter {
  id: number;
  title: string;
  video: string;
  resume: ResumeState;
}