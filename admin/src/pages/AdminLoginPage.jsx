import { useState } from "react";
import { useNavigate } from "react-router-dom";
import api from "../api";

export default function AdminLoginPage({ onLogin }) {
  const [email, setEmail] = useState("superadmin@demo.local");
  const [password, setPassword] = useState("SuperAdmin@123");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (loading) return;
    setError("");
    setLoading(true);
    try {
      const res = await api.post("/auth/login", { email: email.trim(), password });
      const u = res.data.user;
      if (u.role !== "admin" && u.role !== "super_admin") {
        setError("Administrator role required");
        return;
      }
      onLogin(u, res.data.token);
      navigate("/");
    } catch (err) {
      setError(err.response?.data?.error || "Login failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="mx-auto max-w-md px-4 py-14">
      <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-6 space-y-4">
        <h1 className="text-xl font-bold text-white">Admin Sign In</h1>
        <p className="text-xs text-zinc-400">Admin: admin@demo.local / DemoAdmin@123 · Super Admin: superadmin@demo.local / SuperAdmin@123</p>
        {error && <div role="alert" className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-3">
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <button type="submit" disabled={loading} className="w-full rounded-sm py-2.5 text-sm font-semibold text-white disabled:opacity-50" style={{ backgroundColor: "#e11d48" }}>
            {loading ? "Signing in..." : "Sign In"}
          </button>
        </form>
      </div>
    </div>
  );
}
