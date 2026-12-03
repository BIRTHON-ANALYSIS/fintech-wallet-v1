import axios from "axios";
import { store } from "../store/store";
import {
  setAccessToken,
  setRefreshToken,
  logout,
} from "../features/auth/authSlice";

const BASE_URL = import.meta.env.VITE_API_BASE_URL;

const api = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: {
    "Content-Type": "application/json",
  },
});

// Separate client for refreshing tokens.
// This prevents the refresh request from triggering
// the same response interceptor.
const refreshClient = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: {
    "Content-Type": "application/json",
  },
});

api.interceptors.request.use(
  (config) => {
    const accessToken = store.getState().auth.accessToken;

    if (accessToken) {
      config.headers.Authorization = `Bearer ${accessToken}`;
    }

    return config;
  },
  (error) => Promise.reject(error)
);

let refreshPromise = null;

api.interceptors.response.use(
  (response) => response,

  async (error) => {
    const originalRequest = error.config;

    if (
      error.response?.status !== 401 ||
      !originalRequest ||
      originalRequest._retry ||
      originalRequest.url?.includes("token/refresh/")
    ) {
      return Promise.reject(error);
    }

    const { refreshToken } = store.getState().auth;

    if (!refreshToken) {
      store.dispatch(logout());
      return Promise.reject(error);
    }

    originalRequest._retry = true;

    try {
      if (!refreshPromise) {
        refreshPromise = refreshClient
          .post("/accounts/token/refresh/", {
            refresh: refreshToken,
          })
          .then((response) => response.data)
          .finally(() => {
            refreshPromise = null;
          });
      }

      const data = await refreshPromise;

      store.dispatch(setAccessToken(data.access));

      if (data.refresh) {
        store.dispatch(setRefreshToken(data.refresh));
      }

      originalRequest.headers.Authorization =
        `Bearer ${data.access}`;

      return api(originalRequest);
    } catch (refreshError) {
      store.dispatch(logout());
      return Promise.reject(refreshError);
    }
  }
);

export default api;