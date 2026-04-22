import axios, { InternalAxiosRequestConfig, AxiosResponse, AxiosError } from 'axios';
import Note from '@app-types/Note';
import NoteChange from '@app-types/NoteChange';
import { authApiClient } from './auth';
import { loginPage } from './paths';

interface RetryConfig extends InternalAxiosRequestConfig {
  _retry?: boolean;
}

interface BackendErrorResponse {
  error: string;
  message?: string;
}

const logError = (desc: string, error: unknown) => {
  if (axios.isAxiosError(error)) {
    const serverError = error as AxiosError<BackendErrorResponse>;
    if (serverError.response) {
      console.error(`${desc}: ${serverError.response.data.error} (${serverError.response.data.message})`);
    } else if (serverError.request) {
      console.error(`${desc}: ${serverError.code}`);
    } else {
      console.error(`${desc}:`, serverError.message);
    }
  } else {
    console.error(`${desc}:`, error);
  }
}

const notesClient = axios.create({
  baseURL: `${process.env.REACT_APP_NOTES_SERVER_BASE_URL}/api`,
  headers: {
    "Content-type": "application/json",
  },
});

notesClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig): InternalAxiosRequestConfig => {
    const token = authApiClient.getAccessToken();
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error: AxiosError): Promise<AxiosError> => {
    return Promise.reject(error);
  }
);

notesClient.interceptors.response.use(
  (response: AxiosResponse): AxiosResponse => response,
  async (error: AxiosError): Promise<any> => {
    const originalRequest = error.config as RetryConfig;

    if (error.response?.status === 401 && originalRequest && !originalRequest._retry) {
      originalRequest._retry = true;

      try {
        const newAccessToken = await authApiClient.refreshToken();
        setAccessToken(newAccessToken);
        originalRequest.headers['Authorization'] = `Bearer ${newAccessToken}`;
        return notesClient(originalRequest);
      } catch (refreshError: unknown) {
        logError("Error refresh token", refreshError);
        authApiClient.logout();
        window.location.href = loginPage;
        return Promise.reject(refreshError);
      }
    }

    return Promise.reject(error);
  }
);

const getNotes = async () => {
  try {
    const response = await notesClient.get<Note[]>("/notes");
    return response.data;
  } catch (error: unknown) {
    logError("Error getting notes", error);
    return Promise.reject(new Error("Error getting notes"));
  }
}

const getNote = async (id: string) => {
  try {
    const response = await notesClient.get<Note>(`/notes/${id}`);
    return response.data;
  } catch (error: unknown) {
    logError("Error getting note", error);
    return Promise.reject(new Error("Error getting note"));
  }
}

const updateNote = async (id: string, body: NoteChange) => {
  try {
    await notesClient.put(`/notes/${id}`, body);
  } catch (error: unknown) {
    logError("Error updating note", error);
    return Promise.reject(new Error("Error updating note"));
  }
}

const createNote = async (body: Note) => {
  try {
    await notesClient.post(`/notes`, body);
  } catch (error: unknown) {
    logError("Error creating note", error);
    return Promise.reject(new Error("Error creating note"));
  }
}

const setAccessToken = (access: string) => {
  notesClient.defaults.headers.common['Authorization'] = `Bearer ${access}`
}

const clearAccessToken = () => {
  delete notesClient.defaults.headers.common['Authorization'];
}

export const notesApiClient = {
  getNotes,
  getNote,
  updateNote,
  createNote,

  setAccessToken,
  clearAccessToken,
}

