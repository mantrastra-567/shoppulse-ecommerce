import axios from "axios";

export const API_URL = import.meta.env.VITE_BACKEND_URL || "http://localhost:5101/api";

const api = axios.create({
  baseURL: API_URL,
  timeout: 15000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("adminToken");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401 && !err.config?.url?.includes("/auth/login")) {
      localStorage.removeItem("adminToken");
      localStorage.removeItem("adminUser");
      window.dispatchEvent(new Event("admin:logout"));
    }
    return Promise.reject(err);
  }
);

export const uploadImage = async (file) => {
  const formData = new FormData();
  formData.append("image", file);
  const res = await api.post("/upload", formData, { timeout: 30000 });
  return res.data.url;
};

export default api;
