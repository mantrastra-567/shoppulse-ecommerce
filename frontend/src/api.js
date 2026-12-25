import axios from "axios";

export const API_URL = import.meta.env.VITE_API_URL || "http://localhost:5101/api";
export const MEDIA_ORIGIN = import.meta.env.VITE_MEDIA_ORIGIN || "http://localhost:5101";

const api = axios.create({
  baseURL: API_URL,
  timeout: 15000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("token");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401 && !err.config?.url?.includes("/auth/login")) {
      localStorage.removeItem("token");
      localStorage.removeItem("user");
    }
    return Promise.reject(err);
  }
);

export const resolveMediaUrl = (url) => {
  if (!url) return "";
  if (url.startsWith("http://") || url.startsWith("https://")) return url;
  return `${MEDIA_ORIGIN}${url.startsWith("/") ? "" : "/"}${url}`;
};

// Bug C01 & C02: Wrong multipart field name ('file') + short 3000ms timeout.
export const uploadImage = async (file) => {
  const formData = new FormData();
  formData.append("image", file);
  const res = await api.post("/upload", formData, { timeout: 3000 });
  return res.data.url;
};

export default api;