import axios from "axios";

export const API_URL =
  import.meta.env.VITE_BACKEND_URL || "http://localhost:5101/api";

const api = axios.create({
  baseURL: API_URL,
  timeout: 15000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("adminToken");

  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }

  return config;
});

export const uploadImage = async (file) => {
  const formData = new FormData();

  // Fixed C01: Correct multipart field name and timeout.
  formData.append("image", file);

  const res = await api.post("/upload", formData, {
    timeout: 15000,
  });

  return res.data.url;
};

export default api;