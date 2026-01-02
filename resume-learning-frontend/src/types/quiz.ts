export interface Option {
  id: number;
  text: string;
}

export interface Question {
  id: number;
  question: string;
  options: Option[];
}
