import { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { Eye, EyeOff } from "lucide-react";
import api from "../api";

export default function LoginPage({ onLogin }) {
  const [email, setEmail] = useState("user@demo.local");
  const [password, setPassword] = useState("DemoUser@123");
  const [showPw, setShowPw] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const notice = location.state?.notice || "";

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (loading) return;
    setError("");
    setLoading(true);
    try {
      const simulate = new URLSearchParams(window.location.search).get("simulate");
      const url = simulate ? `/auth/login?simulate=${encodeURIComponent(simulate)}` : "/auth/login";
      const res = await api.post(url, { email: email.trim(), password });
      onLogin(res.data.user, res.data.token);
      navigate("/dashboard");
    } catch (err) {
      const status = err.response?.status;
      if (status === 401) {
        setError("Invalid email or password");
      } else if (err.response?.data?.error) {
        setError(err.response.data.error);
      } else {
        setError("Authentication service is temporarily unavailable. Please try again.");
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="mx-auto max-w-md px-4 py-14">
      <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-6 space-y-5">
        <div>
          <h1 className="text-2xl font-bold text-white">Sign In</h1>
          <p className="text-xs text-zinc-400 mt-1">Demo: user@demo.local / DemoUser@123</p>
        </div>
        {notice && !error && <div role="status" className="rounded-sm border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-300">{notice}</div>}
        {error && <div role="alert" className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-xs text-zinc-400 mb-1">Email</label>
            <input
              type="email"
              value={email}
              onChange={(e) => { setEmail(e.target.value); if (error) setError(""); }}
              required
              className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white"
            />
          </div>
          <div>
            <label className="block text-xs text-zinc-400 mb-1">Password</label>
            <div className="relative">
              <input
                type={showPw ? "text" : "password"}
                value={password}
                onChange={(e) => { setPassword(e.target.value); if (error) setError(""); }}
                required
                className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 pr-10 text-sm text-white"
              />
              <button
                type="button"
                onClick={() => setShowPw((prev) => !prev)}
                aria-label={showPw ? "Hide password" : "Show password"}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-white"
              >
                {showPw ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            </div>
          </div>
          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-sm py-2.5 text-sm font-semibold text-white disabled:opacity-50"
            style={{ backgroundColor: "#e11d48" }}
          >
            {loading ? "Signing in..." : "Sign In"}
          </button>
        </form>
        <p className="text-center text-xs text-zinc-400">New here? <Link to="/register" className="underline text-white">Create account</Link></p>
      </div>
    </div>
  );
}
