import { useState } from "react";
import { useNavigate } from "react-router-dom";
import api from "../api";

export default function AdminLoginPage({ onLogin }) {
  const [email, setEmail] = useState("superadmin@demo.local");
  const [password, setPassword] = useState("SuperAdmin@123");
  const [error, setError] = useState("");
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    try {
      const res = await api.post("/auth/login", { email, password });
      const u = res.data.user;
      if (u.role !== "admin" && u.role !== "super_admin") {
        setError("Administrator role required");
        return;
      }
      onLogin(u, res.data.token);
      navigate("/");
    } catch (err) {
      setError(err.response?.data?.error || "Login failed");
    }
  };

  return (
    <div className="mx-auto max-w-md px-4 py-14">
      <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-6 space-y-4">
        <h1 className="text-xl font-bold text-white">Admin Sign In</h1>
        <p className="text-xs text-zinc-400">Admin: admin@demo.local / DemoAdmin@123 · Super Admin: superadmin@demo.local / SuperAdmin@123</p>
        {error && <div className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-3">
          <input type="email" value={email} onchange={(e) => setEmail(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="password" value={password} onchange={(e) => setPassword(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <button type="submit" className="w-full rounded-sm py-2.5 text-sm font-semibold text-white" style={{ backgroundColor: "#e11d48" }}>Sign In</button>
        </form>
      </div>
    </div>
  );
}
