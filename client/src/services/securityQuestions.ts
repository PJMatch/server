import axios from 'axios';
import api from './api';

const publicApi = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

export interface SecurityQuestion {
  id: string;
  text: string;
}

export interface SecurityAnswerInput {
  question_id: string;
  answer: string;
}

export async function fetchSecurityQuestionCatalog() {
  const response = await publicApi.get<{ questions: SecurityQuestion[] }>('/auth/security-questions');
  return response.data.questions;
}

export async function fetchUserSecurityQuestions(username: string) {
  const response = await publicApi.get<{ questions: SecurityQuestion[] }>(
    '/auth/security-questions/for-user',
    { params: { username } },
  );
  return response.data.questions;
}

export async function fetchMySecurityQuestions() {
  const response = await api.get<{ questions: SecurityQuestion[] }>('/auth/me/security-questions');
  return response.data.questions;
}
